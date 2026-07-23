package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"devflow/internal/git"
)

func newPublishCmd() *cobra.Command {
	var remote string

	cmd := &cobra.Command{
		Use:   "publish",
		Short: "git push --set-upstream <remote> <rama-actual>",
		RunE: func(cmd *cobra.Command, args []string) error {
			branch, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			if branch == "HEAD" || branch == "" {
				return fmt.Errorf("no se pudo determinar la rama actual (HEAD detached?)")
			}

			fmt.Printf("→ Publicando %s en %s (set-upstream)\n", branch, remote)
			return git.PushSetUpstream(remote, branch)
		},
	}

	cmd.Flags().StringVarP(&remote, "remote", "r", "origin", "remote de git al que publicar la rama")
	return cmd
}
