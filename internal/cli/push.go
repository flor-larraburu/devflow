package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"ragit/internal/config"
	"ragit/internal/git"
	"ragit/internal/gitlab"
)

func newPushCmd() *cobra.Command {
	var target, remote string

	cmd := &cobra.Command{
		Use:   "push",
		Short: "git push + crear MR hacia la rama destino",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if remote == "" {
				remote = cfg.Defaults.Remote
			}

			branch, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			if branch == "HEAD" || branch == "" {
				return fmt.Errorf("no se pudo determinar la rama actual (HEAD detached?)")
			}
			if branch == target {
				return fmt.Errorf("la rama actual (%s) es la misma que --target", branch)
			}

			fmt.Printf("→ Pushing %s a %s\n", branch, remote)
			if err := git.Push(remote, branch); err != nil {
				return fmt.Errorf("git push falló: %w", err)
			}

			remoteURL, err := git.GetRemoteURL(remote)
			if err != nil {
				return err
			}
			_, projectPath, err := git.ParseRemote(remoteURL)
			if err != nil {
				return err
			}

			client := gitlab.New(cfg.Gitlab.Host, cfg.Gitlab.Token)

			existing, err := client.FindOpenMR(projectPath, branch, target)
			if err != nil {
				return err
			}
			if existing != nil {
				return fmt.Errorf("ya existe una MR abierta para %s → %s:\n  %s", branch, target, existing.WebURL)
			}

			title, err := git.LastCommitSubject()
			if err != nil || title == "" {
				title = fmt.Sprintf("%s → %s", branch, target)
			}

			mr, err := client.CreateMR(projectPath, branch, target, title)
			if err != nil {
				return err
			}
			fmt.Printf("✔ MR creada: %s\n", mr.WebURL)
			return nil
		},
	}

	cmd.Flags().StringVarP(&target, "target", "t", "", "rama destino de la MR (requerido)")
	cmd.Flags().StringVarP(&remote, "remote", "r", "", "remote de git (default: el de la config, normalmente origin)")
	_ = cmd.MarkFlagRequired("target")
	return cmd
}
