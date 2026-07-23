package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/git"
	"devflow/internal/gitlab"
	"devflow/internal/stack"
)

func newStackCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stack",
		Short: "Ramas encadenadas (stacked MRs)",
	}
	cmd.AddCommand(newStackNewCmd(), newStackListCmd(), newStackUpdateCmd())
	return cmd
}

func newStackNewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new <rama>",
		Short: "Crea una rama nueva apilada sobre la actual y la registra",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			newBranch := args[0]
			parent, err := git.CurrentBranch()
			if err != nil || parent == "" {
				return fmt.Errorf("no se pudo determinar la rama actual")
			}
			repo, err := git.RepoRoot()
			if err != nil {
				return err
			}
			if err := git.CheckoutNewBranch(newBranch); err != nil {
				return err
			}
			d, err := config.DataDir()
			if err != nil {
				return err
			}
			st := stack.NewStore(d)
			if err := st.Register(repo, newBranch, parent, 0, ""); err != nil {
				return err
			}
			fmt.Printf("✔ Rama %s creada y apilada sobre %s\n", newBranch, parent)
			return nil
		},
	}
}

func newStackListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Muestra el árbol de ramas encadenadas del repo actual",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			repo, err := git.RepoRoot()
			if err != nil {
				return err
			}
			d, err := config.DataDir()
			if err != nil {
				return err
			}
			st := stack.NewStore(d)
			branches := st.All(repo)
			project, _ := projectPath(cfg)
			client := gitlabClient(cfg)
			liveLabel := func(iid int) string {
				if project == "" {
					return ""
				}
				mr, err := client.GetMR(project, iid)
				if err != nil || mr == nil {
					return ""
				}
				return mr.State
			}
			stack.Tree(os.Stdout, repo, branches, liveLabel)
			return nil
		},
	}
}

func newStackUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update <rama-mergeada>",
		Short: "Tras mergear <rama>, actualiza las hijas (target + merge) hacia la rama destino",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			merged := args[0]
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			target := cfg.Defaults.TargetBranch
			repo, err := git.RepoRoot()
			if err != nil {
				return err
			}
			d, err := config.DataDir()
			if err != nil {
				return err
			}
			st := stack.NewStore(d)
			children := st.Children(repo, merged)
			if len(children) == 0 {
				fmt.Printf("No hay ramas hijas registradas para '%s'.\n", merged)
				return nil
			}
			project, _ := projectPath(cfg)
			client := gitlabClient(cfg)
			original, _ := git.CurrentBranch()
			for _, child := range children {
				fmt.Printf("\n→ Actualizando hija: %s\n", child)
				entry, _ := st.Get(repo, child)
				if entry.MRIID > 0 && project != "" {
					tb := target
					if _, err := client.UpdateMR(project, entry.MRIID, gitlab.UpdateMROptions{TargetBranch: &tb}); err != nil {
						fmt.Printf("  ✗ no se pudo cambiar target de !%d: %v\n", entry.MRIID, err)
					} else {
						fmt.Printf("  ✔ MR !%d target → %s\n", entry.MRIID, target)
					}
				}
				_ = st.SetParent(repo, child, target)
				if err := git.Checkout(child); err != nil {
					fmt.Printf("  ✗ checkout %s: %v\n", child, err)
					continue
				}
				if err := git.Merge(target); err != nil {
					fmt.Printf("  ✗ merge %s en %s (resolución manual): %v\n", target, child, err)
				} else {
					fmt.Printf("  ✔ %s mergeado en %s\n", target, child)
				}
			}
			if original != "" {
				_ = git.Checkout(original)
			}
			return nil
		},
	}
}
