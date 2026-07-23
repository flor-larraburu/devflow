package cli

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"devflow/internal/config"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Tiempo de hoy y sesión activa",
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := trackerStore()
			if err != nil {
				return err
			}
			today, _ := store.TodaySummary()
			cur, _ := store.CurrentState()

			fmt.Println("\n── Tiempo acumulado hoy ──────────────────────")
			if len(today) == 0 {
				fmt.Println("  Sin actividad registrada hoy.")
			} else {
				type kv struct {
					K string
					V int
				}
				items := make([]kv, 0, len(today))
				for k, v := range today {
					items = append(items, kv{k, v})
				}
				sort.Slice(items, func(i, j int) bool { return items[i].V > items[j].V })
				for _, it := range items {
					fmt.Printf("  %-20s  %s\n", it.K, fmtDuration(it.V))
				}
			}

			fmt.Println("\n── Sesión activa ─────────────────────────────")
			if cur == nil {
				fmt.Println("  No hay tracking activo.")
			} else {
				pausedTag := ""
				if cur.Paused {
					pausedTag = "  ⏸ PAUSADO"
				}
				repoName := "?"
				if cur.Repo != "" {
					repoName = filepath.Base(cur.Repo)
				}
				fmt.Printf("  Tarea:   %s%s\n", cur.JiraKey, pausedTag)
				fmt.Printf("  Rama:    %s\n", cur.Branch)
				fmt.Printf("  Repo:    %s\n", repoName)
				fmt.Printf("  Tiempo:  %s\n", fmtDuration(cur.ElapsedSeconds))
				if cur.Paused {
					fmt.Println("  → 'devflow restart' para reanudar")
				}
			}
			fmt.Println()
			return nil
		},
	}
}

func newLogCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "log",
		Short: "Resumen de horas de la semana actual",
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := trackerStore()
			if err != nil {
				return err
			}
			weekly, _ := store.WeeklySummary()
			fmt.Println("\n── Resumen semana actual ─────────────────────")
			if len(weekly) == 0 {
				fmt.Println("  Sin actividad esta semana.")
				fmt.Println()
				return nil
			}
			type kv struct {
				K string
				V int
			}
			items := make([]kv, 0, len(weekly))
			total := 0
			for k, v := range weekly {
				items = append(items, kv{k, v})
				total += v
			}
			sort.Slice(items, func(i, j int) bool { return items[i].V > items[j].V })
			for _, it := range items {
				fmt.Printf("  %-20s  %s\n", it.K, fmtDuration(it.V))
			}
			fmt.Printf("\n  %-20s  %s\n\n", "TOTAL", fmtDuration(total))
			return nil
		},
	}
}

func newStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Pausa el timer e imputa el acumulado a Jira",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			store, err := trackerStore()
			if err != nil {
				return err
			}
			res, err := store.Pause()
			if err != nil {
				return err
			}
			if res == nil {
				cur, _ := store.CurrentState()
				if cur != nil && cur.Paused {
					fmt.Printf("[devflow] Ya está pausado: %s — %s acumulados.\n", cur.JiraKey, fmtDuration(cur.ElapsedSeconds))
				} else {
					fmt.Println("[devflow] No hay ninguna sesión activa.")
				}
				return nil
			}
			if res.AccumulatedSeconds < 60 {
				fmt.Printf("[devflow] Timer pausado — %s — %s acumulados (< 1m, no se imputa)\n", res.JiraKey, fmtDuration(res.AccumulatedSeconds))
				fmt.Println("        Usa 'devflow restart' para reanudar.")
				return nil
			}
			ok, reason := tryWorklog(cfg, store, res.JiraKey, res.AccumulatedSeconds, res.StartTime,
				fmt.Sprintf("[devflow] Timer pausado — %s", res.Branch))
			if ok {
				fmt.Printf("[devflow] Timer pausado — %s — %s imputados ✓\n", res.JiraKey, fmtDuration(res.AccumulatedSeconds))
			} else {
				fmt.Printf("[devflow] Timer pausado — %s — %s → guardado en pending\n", res.JiraKey, fmtDuration(res.AccumulatedSeconds))
				if reason != "" {
					fmt.Printf("[devflow] Razón: %s\n", reason)
				}
			}
			fmt.Println("        Usa 'devflow restart' para reanudar.")
			return nil
		},
	}
}

func newRestartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restart",
		Short: "Reanuda el timer pausado",
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := trackerStore()
			if err != nil {
				return err
			}
			res, err := store.Resume()
			if err != nil {
				return err
			}
			if res == nil {
				cur, _ := store.CurrentState()
				if cur != nil && !cur.Paused {
					fmt.Printf("[devflow] Ya está corriendo: %s — %s\n", cur.JiraKey, fmtDuration(cur.ElapsedSeconds))
				} else {
					fmt.Println("[devflow] No hay ninguna sesión pausada.")
					fmt.Println("        Haz checkout a una rama con tarea Jira para empezar.")
				}
				return nil
			}
			fmt.Printf("[devflow] Timer reanudado — %s (%s ya acumulados)\n", res.JiraKey, fmtDuration(res.PartialSeconds))
			return nil
		},
	}
}

func newPendingCmd() *cobra.Command {
	var retry bool
	cmd := &cobra.Command{
		Use:   "pending",
		Short: "Worklogs pendientes de imputar a Jira",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			store, err := trackerStore()
			if err != nil {
				return err
			}
			pending := store.LoadPending()
			if len(pending) == 0 {
				fmt.Println("No hay tiempos pendientes de imputar.")
				return nil
			}
			fmt.Printf("\n── Tiempos pendientes (%d) ──────────────────\n", len(pending))
			for _, p := range pending {
				saved := p.SavedAt
				if len(saved) > 19 {
					saved = saved[:19]
				}
				fmt.Printf("  %-15s  %-8s  (guardado: %s)\n", p.Task, fmtDuration(p.Seconds), saved)
			}
			if !retry {
				fmt.Println("\nUsa 'devflow pending --retry' para intentar imputarlos.")
				return nil
			}
			fmt.Println("\nReintentando imputación…")
			ok, remaining, errs := retryPending(cfg, store)
			if ok > 0 {
				fmt.Printf("✓ Imputados exitosamente: %d\n", ok)
			}
			if len(errs) > 0 {
				fmt.Printf("\n✗ Fallaron %d imputaciones:\n", len(errs))
				for _, e := range errs {
					fmt.Printf("  • %-15s → %s\n", e.Task, e.Err)
				}
			}
			if remaining > 0 {
				fmt.Printf("\n⏳ Quedan %d pendientes.\n", remaining)
			} else {
				fmt.Println("\n✓ ¡Todas las imputaciones completadas!")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&retry, "retry", false, "reintentar la imputación ahora")
	return cmd
}

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Fuerza la sincronización de los worklogs pendientes con Jira",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			store, err := trackerStore()
			if err != nil {
				return err
			}
			fmt.Println("Sincronizando tiempos pendientes con Jira…")
			ok, remaining, errs := retryPending(cfg, store)
			if ok > 0 {
				fmt.Printf("✓ Imputados: %d\n", ok)
			}
			if len(errs) > 0 {
				fmt.Printf("\n✗ Fallaron %d imputaciones:\n", len(errs))
				max := 5
				if len(errs) < max {
					max = len(errs)
				}
				for i := 0; i < max; i++ {
					fmt.Printf("  • %-15s → %s\n", errs[i].Task, errs[i].Err)
				}
				if len(errs) > 5 {
					fmt.Printf("  … y %d más\n", len(errs)-5)
				}
			}
			if remaining > 0 {
				fmt.Printf("\n⏳ Siguen pendientes: %d\n", remaining)
				fmt.Println("   Se reintentarán automáticamente en próximos commits/checkouts.")
			} else if len(errs) == 0 {
				fmt.Println("\n✓ Todos los tiempos sincronizados correctamente.")
			}
			return nil
		},
	}
}
