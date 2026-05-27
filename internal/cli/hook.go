package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"ragit/internal/config"
	"ragit/internal/git"
)

// newHookCmd agrupa los handlers internos que invocan los git hooks.
// Son resistentes a fallos: nunca devuelven error que bloquee la operación de git.
func newHookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "hook",
		Short:  "Comandos internos invocados por los git hooks",
		Hidden: true,
	}
	cmd.AddCommand(newHookCheckoutCmd(), newHookCommitCmd())
	return cmd
}

func newHookCheckoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "checkout <prev> <new> <repo_root>",
		Args:  cobra.ExactArgs(3),
		Short: "Invocado por post-checkout",
		RunE: func(_ *cobra.Command, args []string) error {
			defer recover()
			if os.Getenv("RAGIT_DISABLED") != "" {
				return nil
			}
			prevBranch, newBranch, repo := args[0], args[1], args[2]
			_ = prevBranch
			cfg, err := config.Load()
			if err != nil {
				return nil
			}
			store, err := trackerStore()
			if err != nil {
				return nil
			}
			minSecs := cfg.Tracker.MinTrackMinutes * 60
			idleSecs := cfg.Tracker.IdleThresholdMinutes * 60
			session, err := store.Stop(minSecs, idleSecs)
			if err == nil && session != nil && !session.Skipped {
				ok, reason := tryWorklog(cfg, store, session.JiraKey, session.Seconds, session.Started.Format("2006-01-02T15:04:05Z"),
					fmt.Sprintf("[ragit] Branch: %s", session.Branch))
				if ok {
					fmt.Printf("[ragit] %s: %s imputados ✓\n", session.JiraKey, fmtDuration(session.Seconds))
				} else {
					fmt.Printf("[ragit] %s: %s → guardado en pending\n", session.JiraKey, fmtDuration(session.Seconds))
					if reason != "" {
						fmt.Printf("[ragit] Razón: %s\n", reason)
					}
				}
			}
			newKey := git.ExtractJiraKey(newBranch, cfg.Defaults.BranchPattern)
			if newKey != "" {
				_ = store.Start(newBranch, newKey, repo)
				fmt.Printf("[ragit] Iniciando tracking → %s en '%s'\n", newKey, newBranch)
				transitionIfConfigured(cfg, newKey, cfg.Jira.Statuses.InProgress)
			}
			return nil
		},
	}
}

func newHookCommitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "commit <repo_root>",
		Args:  cobra.ExactArgs(1),
		Short: "Invocado por post-commit",
		RunE: func(_ *cobra.Command, args []string) error {
			defer recover()
			if os.Getenv("RAGIT_DISABLED") != "" {
				return nil
			}
			repo := args[0]
			store, err := trackerStore()
			if err != nil {
				return nil
			}
			partial, err := store.SavePartial(repo)
			if err == nil && partial != nil {
				fmt.Printf("[ragit] Parcial guardado: %s → %s\n", partial.JiraKey, fmtDuration(partial.PartialSeconds))
			}
			return nil
		},
	}
}

// newHooksCmd agrupa la instalación de hooks.
func newHooksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hooks",
		Short: "Gestión de git hooks (instalación)",
	}
	cmd.AddCommand(newHooksInstallCmd())
	return cmd
}

const postCheckoutScript = `#!/bin/sh
# ragit — post-checkout hook. No bloquea git si falla.
[ -n "$RAGIT_DISABLED" ] && exit 0
[ "$3" = "1" ] || exit 0
REPO_ROOT="$(git rev-parse --show-toplevel 2>/dev/null)"
PREV_BRANCH="$(git name-rev --name-only "$1" 2>/dev/null | sed 's/~[0-9]*$//' | sed 's|remotes/[^/]*/||')"
NEW_BRANCH="$(git branch --show-current 2>/dev/null)"
command -v ragit >/dev/null 2>&1 || exit 0
ragit hook checkout "$PREV_BRANCH" "$NEW_BRANCH" "$REPO_ROOT" 2>/dev/null || true
exit 0
`

const postCommitScript = `#!/bin/sh
# ragit — post-commit hook. No bloquea git si falla.
[ -n "$RAGIT_DISABLED" ] && exit 0
REPO_ROOT="$(git rev-parse --show-toplevel 2>/dev/null)"
command -v ragit >/dev/null 2>&1 || exit 0
ragit hook commit "$REPO_ROOT" 2>/dev/null || true
exit 0
`

const ragitMarker = "# ragit-hooks-managed"

func newHooksInstallCmd() *cobra.Command {
	var repo string
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Instala los hooks de ragit (post-checkout, post-commit) en un repo",
		RunE: func(_ *cobra.Command, _ []string) error {
			if repo == "" {
				r, err := git.RepoRoot()
				if err != nil {
					return fmt.Errorf("--repo no especificado y no estamos dentro de un repo")
				}
				repo = r
			}
			hooksDir := filepath.Join(repo, ".git", "hooks")
			if _, err := os.Stat(hooksDir); err != nil {
				return fmt.Errorf("no existe %s (¿es un repo git?)", hooksDir)
			}
			for _, h := range []struct {
				name    string
				content string
			}{
				{"post-checkout", postCheckoutScript},
				{"post-commit", postCommitScript},
			} {
				p := filepath.Join(hooksDir, h.name)
				existing, _ := os.ReadFile(p)
				body := h.content + "\n" + ragitMarker + "\n"
				if len(existing) > 0 && !strings.Contains(string(existing), ragitMarker) {
					// concat preservando el hook previo
					merged := strings.TrimRight(string(existing), "\n") + "\n\n" + body
					if err := os.WriteFile(p, []byte(merged), 0o755); err != nil {
						return err
					}
					fmt.Printf("✔ %s — añadido al hook existente\n", h.name)
				} else {
					if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
						return err
					}
					fmt.Printf("✔ %s — instalado\n", h.name)
				}
			}
			fmt.Println("\nHooks instalados. Para desactivarlos temporalmente: export RAGIT_DISABLED=1")
			return nil
		},
	}
	cmd.Flags().StringVar(&repo, "repo", "", "ruta del repo (por defecto, el repo actual)")
	return cmd
}
