package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"ragit/internal/config"
	"ragit/internal/git"
	"ragit/internal/gitlab"
)

func newPushCmd() *cobra.Command {
	var target, remote, newBranch, description, descriptionFile string
	var autoMerge bool
	var noDelete bool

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

			if autoMerge {
				return autoMergeMR(client, projectPath, mr, noDelete)
			}
			if noDelete {
				return fmt.Errorf("--no-delete sólo tiene sentido junto con --merge")
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&target, "target", "t", "", "rama destino de la MR (requerido)")
	cmd.Flags().StringVarP(&remote, "remote", "r", "", "remote de git (default: el de la config, normalmente origin)")
	cmd.Flags().StringVarP(&newBranch, "branch", "b", "", "crea esta rama nueva desde HEAD, hace checkout y la usa como source de la MR")
	cmd.Flags().StringVarP(&description, "description", "d", "", "descripción de la MR")
	cmd.Flags().StringVarP(&descriptionFile, "description-file", "F", "", "lee la descripción de la MR desde un archivo (útil para descripciones largas/multilínea)")
	cmd.Flags().BoolVar(&autoMerge, "merge", false, "mergea la MR automáticamente si no hay conflictos")
	cmd.Flags().BoolVar(&noDelete, "no-delete", false, "al mergear, no marcar el check de 'borrar rama origen' en GitLab (sólo con --merge)")
	_ = cmd.MarkFlagRequired("target")
	return cmd
}

func autoMergeMR(client *gitlab.Client, projectPath string, mr *gitlab.MR, noDelete bool) error {
	fmt.Println("→ Esperando a que GitLab calcule la mergeabilidad…")
	ready, err := client.WaitForMergeable(projectPath, mr.IID, 30, 2*time.Second)
	if err != nil {
		if errors.Is(err, gitlab.ErrMRConflicts) {
			return fmt.Errorf("no se puede mergear automáticamente: hay conflictos en %s", mr.WebURL)
		}
		var blocked *gitlab.ErrMRNotMergeable
		if errors.As(err, &blocked) {
			return fmt.Errorf("no se puede mergear automáticamente (%s): %s", blocked.Status, mr.WebURL)
		}
		return err
	}
	opts := gitlab.MergeOptions{}
	if noDelete {
		f := false
		opts.RemoveSourceBranch = &f
	}
	merged, err := client.MergeMR(projectPath, ready.IID, opts)
	if err != nil {
		if errors.Is(err, gitlab.ErrMRConflicts) {
			return fmt.Errorf("no se puede mergear automáticamente: hay conflictos en %s", mr.WebURL)
		}
		return fmt.Errorf("merge falló: %w", err)
	}
	fmt.Printf("✔ MR mergeada: %s\n", merged.WebURL)
	return nil
}
