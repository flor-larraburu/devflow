package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/git"
	"devflow/internal/notify"
)

func newStaleCmd() *cobra.Command {
	var doNotify bool
	cmd := &cobra.Command{
		Use:   "stale",
		Short: "Lista MRs sin actividad por más del umbral configurado",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			project, err := projectPath(cfg)
			if err != nil {
				return err
			}
			client := gitlabClient(cfg)
			thresholdHours := cfg.Stale.Hours
			fmt.Printf("Buscando MRs sin actividad hace más de %.0fh…\n", thresholdHours)
			mrs, err := client.ListOpenMRs(project)
			if err != nil {
				return err
			}
			now := time.Now().UTC()
			type stale struct {
				IID         int
				Title       string
				URL         string
				JiraKey     string
				Reviewer    string
				InactiveFor time.Duration
			}
			var staleList []stale
			for _, mr := range mrs {
				last := mr.UpdatedAt
				if la, err := client.LastActivity(project, mr.IID); err == nil && la.After(last) {
					last = la
				}
				if last.IsZero() {
					continue
				}
				inactive := now.Sub(last)
				if inactive.Hours() < thresholdHours {
					continue
				}
				reviewer := mr.PrimaryReviewer()
				staleList = append(staleList, stale{
					IID:         mr.IID,
					Title:       mr.Title,
					URL:         mr.WebURL,
					JiraKey:     git.ExtractJiraKey(mr.SourceBranch, cfg.Defaults.BranchPattern),
					Reviewer:    reviewer,
					InactiveFor: inactive,
				})
			}
			if len(staleList) == 0 {
				fmt.Println("No hay MRs obsoletas.")
				return nil
			}
			fmt.Printf("\n── MRs obsoletas (%d) ──────────────────────────\n", len(staleList))
			for _, s := range staleList {
				reviewer := s.Reviewer
				if reviewer == "" {
					reviewer = "⚠ Sin asignar"
				}
				fmt.Printf("\n  !%d %s\n", s.IID, s.Title)
				if s.JiraKey != "" {
					fmt.Printf("    Tarea:       %s\n", s.JiraKey)
				}
				fmt.Printf("    Reviewer:    %s\n", reviewer)
				fmt.Printf("    Inactividad: %s\n", humanInactivity(s.InactiveFor))
				fmt.Printf("    URL:         %s\n", s.URL)
			}
			fmt.Println()
			if doNotify {
				if cfg.Stale.NotifyChannel == "" {
					return fmt.Errorf("--notify pero stale.notify_channel no está configurado")
				}
				notifyMRs := make([]notify.MR, 0, len(staleList))
				for _, s := range staleList {
					notifyMRs = append(notifyMRs, notify.MR{
						IID: s.IID, Title: s.Title, JiraKey: s.JiraKey,
						WebURL: s.URL, Reviewer: s.Reviewer, InactiveFor: s.InactiveFor,
					})
				}
				subject := fmt.Sprintf("[devflow] %d MRs sin actividad > %.0fh", len(staleList), thresholdHours)
				text := subject + "\nRevisar y solicitar review o cerrar."
				if err := notify.Send(cfg.Stale.NotifyChannel, subject, text, notifyMRs); err != nil {
					return fmt.Errorf("notificación: %w", err)
				}
				fmt.Printf("✔ Notificación enviada por %s\n", notify.Channel(cfg.Stale.NotifyChannel))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&doNotify, "notify", false, "envía notificación al canal stale.notify_channel")
	return cmd
}
