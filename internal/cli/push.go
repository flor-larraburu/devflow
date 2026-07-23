package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/git"
	"devflow/internal/gitlab"
	"devflow/internal/mrtpl"
	"devflow/internal/repocfg"
	"devflow/internal/stack"
)

func newPushCmd() *cobra.Command {
	var target, remote, newBranch, description, descriptionFile string
	var autoMerge bool
	var noDelete bool
	var useJira bool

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

			if target == "" {
				// 1. Stack: si la rama tiene padre registrado, ese es el destino
				if dataDir, err := config.DataDir(); err == nil {
					st := stack.NewStore(dataDir)
					if repoRoot, err := git.RepoRoot(); err == nil && repoRoot != "" {
						if e, ok := st.Get(repoRoot, currentBranch); ok && e.Parent != "" {
							target = e.Parent
						}
					}
				}
				// 2. Config: .devflow.yaml → config global
				if target == "" {
					target = cfg.Defaults.TargetBranch
					if rc, err := repocfg.Load(); err == nil && rc.TargetBranch != "" {
						target = rc.TargetBranch
					}
				}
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
				fmt.Printf("ℹ Ya existe una MR abierta para %s → %s:\n  %s\n", branch, target, existing.WebURL)
				return nil
			}

			title, err := git.LastCommitSubject()
			if err != nil || title == "" {
				title = fmt.Sprintf("%s → %s", branch, target)
			}

			// Detección/uso de Jira para el título y la descripción.
			jiraKey := git.ExtractJiraKey(branch, cfg.Defaults.BranchPattern)
			jiraAuto := jiraKey != "" && cfg.Jira.Enabled() && description == ""
			if useJira || jiraAuto {
				if jiraKey == "" {
					return fmt.Errorf("--jira: la rama '%s' no coincide con branch_pattern", branch)
				}
				if !cfg.Jira.Enabled() {
					return fmt.Errorf("--jira: jira no está configurado en config.yaml")
				}
				jc, _ := jiraClient(cfg)
				issue, err := jc.GetIssue(jiraKey)
				if err != nil {
					return fmt.Errorf("jira GetIssue %s: %w", jiraKey, err)
				}
				title = mrtpl.Title(jiraKey, issue.Summary, true)

				// Parent MR si la rama está registrada en el stack.
				var parentURL, parentTitle string
				dataDir, _ := config.DataDir()
				st := stack.NewStore(dataDir)
				repoRoot, _ := git.RepoRoot()
				if repoRoot != "" {
					if e, ok := st.Get(repoRoot, branch); ok && e.Parent != "" {
						if pe, ok2 := st.Get(repoRoot, e.Parent); ok2 && pe.MRIID > 0 {
							parentURL = pe.MRURL
							if parentMR, err := client.GetMR(projectPath, pe.MRIID); err == nil {
								parentTitle = parentMR.Title
							}
						}
					}
				}
				total := 0
				if store, err := trackerStore(); err == nil {
					total = store.BranchTotalSeconds(jiraKey)
				}
				description = mrtpl.Description(mrtpl.DescriptionInput{
					JiraSummary:     issue.Summary,
					JiraDescription: issue.Description,
					JiraURL:         issue.URL,
					TimeSpentSecs:   total,
					ParentMRURL:     parentURL,
					ParentMRTitle:   parentTitle,
				})
			}

			mr, err := client.CreateMR(projectPath, branch, target, title, description)
			if err != nil {
				return err
			}
			fmt.Printf("✔ MR creada: %s\n", mr.WebURL)

			if jiraKey != "" && cfg.Jira.Enabled() {
				dataDir, _ := config.DataDir()
				st := stack.NewStore(dataDir)
				if repoRoot, err := git.RepoRoot(); err == nil && repoRoot != "" {
					parent := ""
					if e, ok := st.Get(repoRoot, branch); ok {
						parent = e.Parent
					}
					_ = st.Register(repoRoot, branch, parent, mr.IID, mr.WebURL)
				}
				transitionIfConfigured(cfg, jiraKey, cfg.Jira.Statuses.InReviewDraft)
			}

			if autoMerge {
				return autoMergeMR(client, projectPath, mr, noDelete)
			}
			if noDelete {
				return fmt.Errorf("--no-delete sólo tiene sentido junto con --merge")
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&target, "target", "t", "", "rama destino de la MR (por defecto: defaults.target_branch)")
	cmd.Flags().StringVarP(&remote, "remote", "r", "", "remote de git (default: el de la config, normalmente origin)")
	cmd.Flags().StringVarP(&newBranch, "branch", "b", "", "crea esta rama nueva desde HEAD, hace checkout y la usa como source de la MR")
	cmd.Flags().StringVarP(&description, "description", "d", "", "descripción de la MR")
	cmd.Flags().StringVarP(&descriptionFile, "description-file", "F", "", "lee la descripción de la MR desde un archivo (útil para descripciones largas/multilínea)")
	cmd.Flags().BoolVar(&autoMerge, "merge", false, "mergea la MR automáticamente si no hay conflictos")
	cmd.Flags().BoolVar(&noDelete, "no-delete", false, "al mergear, no marcar el check de 'borrar rama origen' en GitLab (sólo con --merge)")
	cmd.Flags().BoolVar(&useJira, "jira", false, "fuerza la generación de título/descripción a partir de la issue de Jira (draft + transición)")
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
