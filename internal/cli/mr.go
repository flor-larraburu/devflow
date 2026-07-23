package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/git"
)

func newMRCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mr",
		Short: "Operaciones sobre Merge Requests (ready, etc.)",
	}
	cmd.AddCommand(newMRReadyCmd())
	return cmd
}

func newMRReadyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ready",
		Short: "Quita el prefijo Draft de la MR de la rama actual y la pasa a in_review en Jira",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			branch, err := git.CurrentBranch()
			if err != nil || branch == "" {
				return fmt.Errorf("no se pudo determinar la rama actual")
			}
			project, err := projectPath(cfg)
			if err != nil {
				return err
			}
			client := gitlabClient(cfg)
			existing, err := client.FindOpenMR(project, branch, cfg.Defaults.TargetBranch)
			if err != nil {
				return err
			}
			if existing == nil {
				openMRs, err := client.ListOpenMRs(project)
				if err != nil {
					return err
				}
				for i := range openMRs {
					if openMRs[i].SourceBranch == branch {
						mr, err := client.GetMR(project, openMRs[i].IID)
						if err != nil {
							return err
						}
						existing = mr
						break
					}
				}
			}
			if existing == nil {
				return fmt.Errorf("no se encontró MR abierta para %s", branch)
			}
			updated, err := client.SetReady(project, existing.IID)
			if err != nil {
				return err
			}
			fmt.Printf("✔ MR lista para review: %s\n", updated.WebURL)
			jiraKey := git.ExtractJiraKey(branch, cfg.Defaults.BranchPattern)
			if jiraKey != "" {
				transitionIfConfigured(cfg, jiraKey, cfg.Jira.Statuses.InReview)
			}
			return nil
		},
	}
}

func newMRsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mrs",
		Short: "Lista todas las MRs abiertas del proyecto con reviewer e inactividad",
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
			fmt.Println("Obteniendo MRs abiertas…")
			mrs, err := client.ListOpenMRs(project)
			if err != nil {
				return err
			}
			if len(mrs) == 0 {
				fmt.Println("No hay MRs abiertas.")
				return nil
			}
			fmt.Printf("\n── MRs abiertas (%d) ──────────────────────────\n", len(mrs))
			now := time.Now().UTC()
			for _, mr := range mrs {
				reviewer := mr.PrimaryReviewer()
				if reviewer == "" {
					reviewer = "⚠ Sin asignar"
				}
				lastActivity := mr.UpdatedAt
				if la, err := client.LastActivity(project, mr.IID); err == nil && la.After(lastActivity) {
					lastActivity = la
				}
				inactivity := "?"
				if !lastActivity.IsZero() {
					d := now.Sub(lastActivity)
					inactivity = humanInactivity(d)
				}
				draftTag := ""
				if mr.Draft {
					draftTag = " [DRAFT]"
				}
				title := mr.Title
				if len(title) > 60 {
					title = title[:60] + "…"
				}
				fmt.Printf("\n  !%d%s %s\n", mr.IID, draftTag, title)
				fmt.Printf("    Estado:      %s\n", mr.State)
				fmt.Printf("    Reviewer:    %s\n", reviewer)
				fmt.Printf("    Inactividad: %s\n", inactivity)
				fmt.Printf("    URL:         %s\n", mr.WebURL)
			}
			fmt.Println()
			return nil
		},
	}
}

func humanInactivity(d time.Duration) string {
	h := int(d.Hours())
	if h < 1 {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if h < 24 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dd", h/24)
}
