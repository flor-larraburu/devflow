package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"ragit/internal/config"
	"ragit/internal/git"
	"ragit/internal/gitlab"
)

func newPushCmd() *cobra.Command {
	var target, remote, newBranch, description, descriptionFile string

	cmd := &cobra.Command{
		Use:   "push",
		Short: "git push + crear MR hacia la rama destino",
		RunE: func(cmd *cobra.Command, args []string) error {
			if description != "" && descriptionFile != "" {
				return fmt.Errorf("--description y --description-file son mutuamente excluyentes")
			}
			if descriptionFile != "" {
				data, err := os.ReadFile(descriptionFile)
				if err != nil {
					return fmt.Errorf("leyendo --description-file: %w", err)
				}
				description = string(data)
			}

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if remote == "" {
				remote = cfg.Defaults.Remote
			}

			currentBranch, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			if currentBranch == "HEAD" || currentBranch == "" {
				return fmt.Errorf("no se pudo determinar la rama actual (HEAD detached?)")
			}

			branch := currentBranch
			if newBranch != "" {
				if newBranch == target {
					return fmt.Errorf("--branch (%s) no puede ser igual a --target", newBranch)
				}
				if newBranch == currentBranch {
					return fmt.Errorf("--branch (%s) es igual a la rama actual; omite --branch", newBranch)
				}
				exists, err := git.LocalBranchExists(newBranch)
				if err != nil {
					return err
				}
				if exists {
					return fmt.Errorf("la rama local %s ya existe", newBranch)
				}
				remoteExists, err := git.RemoteBranchExists(remote, newBranch)
				if err != nil {
					return fmt.Errorf("comprobando %s/%s: %w", remote, newBranch, err)
				}
				if remoteExists {
					return fmt.Errorf("la rama remota %s/%s ya existe", remote, newBranch)
				}
				fmt.Printf("→ Creando rama %s desde %s\n", newBranch, currentBranch)
				if err := git.CheckoutNewBranch(newBranch); err != nil {
					return fmt.Errorf("git checkout -b %s falló: %w", newBranch, err)
				}
				branch = newBranch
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

			mr, err := client.CreateMR(projectPath, branch, target, title, description)
			if err != nil {
				return err
			}
			fmt.Printf("✔ MR creada: %s\n", mr.WebURL)
			return nil
		},
	}

	cmd.Flags().StringVarP(&target, "target", "t", "", "rama destino de la MR (requerido)")
	cmd.Flags().StringVarP(&remote, "remote", "r", "", "remote de git (default: el de la config, normalmente origin)")
	cmd.Flags().StringVarP(&newBranch, "branch", "b", "", "crea esta rama nueva desde HEAD, hace checkout y la usa como source de la MR")
	cmd.Flags().StringVarP(&description, "description", "d", "", "descripción de la MR")
	cmd.Flags().StringVarP(&descriptionFile, "description-file", "F", "", "lee la descripción de la MR desde un archivo (útil para descripciones largas/multilínea)")
	_ = cmd.MarkFlagRequired("target")
	return cmd
}
