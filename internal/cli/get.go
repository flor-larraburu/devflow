package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"devflow/internal/git"
)

func newGetCmd() *cobra.Command {
	var target string

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Trae los cambios de --target y los mergea en la rama actual",
		RunE: func(cmd *cobra.Command, args []string) error {
			currentBranch, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			if currentBranch == "HEAD" || currentBranch == "" {
				return fmt.Errorf("no se pudo determinar la rama actual (HEAD detached?)")
			}
			if target == currentBranch {
				return fmt.Errorf("--target (%s) es la rama actual", target)
			}

			dirty, err := git.HasLocalChanges()
			if err != nil {
				return err
			}

			stashed := false
			if dirty {
				fmt.Println("→ Stashing cambios locales…")
				if err := git.Stash("devflow-get"); err != nil {
					return fmt.Errorf("git stash falló: %w", err)
				}
				stashed = true
			}

			popStash := func() {
				if !stashed {
					return
				}
				fmt.Println("→ Restaurando stash…")
				if err := git.StashPop(); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "⚠ git stash pop falló: %v\n", err)
				}
			}

			fmt.Printf("→ Cambiando a %s…\n", target)
			if err := git.Checkout(target); err != nil {
				popStash()
				return fmt.Errorf("git checkout %s falló: %w", target, err)
			}

			if err := git.Pull(); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "⚠ git pull falló: %v\n", err)
				if cerr := git.Checkout(currentBranch); cerr != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "⚠ no se pudo volver a %s: %v\n", currentBranch, cerr)
				}
				popStash()
				return err
			}

			fmt.Printf("→ Volviendo a %s…\n", currentBranch)
			if err := git.Checkout(currentBranch); err != nil {
				popStash()
				return fmt.Errorf("git checkout %s falló: %w", currentBranch, err)
			}

			fmt.Printf("→ Mergeando %s en %s…\n", target, currentBranch)
			mergeErr := git.Merge(target)

			popStash()

			if mergeErr != nil {
				return fmt.Errorf("git merge %s falló: %w", target, mergeErr)
			}
			fmt.Printf("✔ %s mergeada en %s\n", target, currentBranch)
			return nil
		},
	}

	cmd.Flags().StringVarP(&target, "target", "t", "", "rama a traer y mergear en la actual (requerido)")
	_ = cmd.MarkFlagRequired("target")
	return cmd
}
