package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"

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
			idleThreshold := 3600
			if cfg, err2 := config.Load(); err2 == nil {
				idleThreshold = cfg.Tracker.IdleThresholdMinutes * 60
			}
			partial, err := store.SavePartial(repo, idleThreshold)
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
	cmd.AddCommand(newHooksUninstallCmd())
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

			// ── Verificar credenciales y pedir las que falten ─────────────
			fmt.Println()
			reader := bufio.NewReader(os.Stdin)
			globalCfg := config.LoadOrEmpty()

			if globalCfg.Gitlab.Host == "" || globalCfg.Gitlab.Token == "" {
				fmt.Println("⚠ GitLab no está configurado.")
				fmt.Print("  ¿Configurarlo ahora? (S/n): ")
				if promptYes(reader) {
					_ = promptGitlab(reader)
				} else {
					fmt.Println("  ⚠ Sin GitLab ragit no puede crear MRs.")
				}
				fmt.Println()
			} else {
				fmt.Printf("✓ GitLab: %s\n", globalCfg.Gitlab.Host)
			}

			globalCfg = config.LoadOrEmpty()
			if !globalCfg.Jira.Enabled() {
				fmt.Println("ℹ Jira no está configurado (opcional — activa tracking automático).")
				fmt.Print("  ¿Configurarlo ahora? (s/N): ")
				if promptYesDefault(reader, false) {
					_ = promptJira(reader)
				}
				fmt.Println()
			} else {
				fmt.Printf("✓ Jira: %s\n", globalCfg.Jira.URL)
			}

			return nil
		},
	}
	cmd.Flags().StringVar(&repo, "repo", "", "ruta del repo (por defecto, el repo actual)")
	return cmd
}

func newHooksUninstallCmd() *cobra.Command {
	var repo string
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Elimina los hooks de ragit del repo",
		RunE: func(_ *cobra.Command, _ []string) error {
			if repo == "" {
				r, err := git.RepoRoot()
				if err != nil {
					return fmt.Errorf("--repo no especificado y no estamos dentro de un repo")
				}
				repo = r
			}
			return removeRagitHooks(repo)
		},
	}
	cmd.Flags().StringVar(&repo, "repo", "", "ruta del repo (por defecto, el repo actual)")
	return cmd
}

// removeRagitHooks elimina el bloque ragit de los hooks del repo.
// Si el hook sólo contenía ragit, borra el archivo.
// Si había contenido previo, elimina sólo el bloque ragit.
func removeRagitHooks(repo string) error {
	hooksDir := filepath.Join(repo, ".git", "hooks")
	removed := false
	for _, name := range []string{"post-checkout", "post-commit"} {
		p := filepath.Join(hooksDir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue // no existe, nada que hacer
		}
		if !strings.Contains(string(data), ragitMarker) {
			continue // no es nuestro
		}
		// Separar el bloque ragit del contenido previo
		parts := strings.SplitN(string(data), ragitMarker, 2)
		before := strings.TrimRight(parts[0], "\n")
		// Eliminar también el script ragit que precede al marker
		// (empieza en la línea "#!/bin/sh\n# ragit —")
		for _, prefix := range []string{postCheckoutScript, postCommitScript} {
			before = strings.TrimSuffix(strings.TrimRight(before, "\n"), strings.TrimRight(prefix, "\n"))
			before = strings.TrimRight(before, "\n")
		}
		if before == "" {
			if err := os.Remove(p); err != nil {
				return fmt.Errorf("eliminando %s: %w", p, err)
			}
			fmt.Printf("✔ %s — eliminado\n", name)
		} else {
			if err := os.WriteFile(p, []byte(before+"\n"), 0o755); err != nil {
				return fmt.Errorf("actualizando %s: %w", p, err)
			}
			fmt.Printf("✔ %s — bloque ragit eliminado (hook previo preservado)\n", name)
		}
		removed = true
	}
	if !removed {
		fmt.Println("ℹ No se encontraron hooks de ragit en este repo.")
	}
	return nil
}

// newUninstallCmd desinstala ragit completamente de un proyecto (solo hooks).
func newUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "Elimina los hooks de ragit del proyecto actual",
		Long: `Elimina los bloques ragit de post-checkout y post-commit.

La configuración personal (~/.config/ragit/config.yaml o
~/Library/Application Support/ragit/config.yaml) NO se toca.`,
		Example: `  cd ~/projects/mi-proyecto
  ragit uninstall`,
		RunE: func(_ *cobra.Command, _ []string) error {
			repo, err := git.RepoRoot()
			if err != nil {
				return fmt.Errorf("no estás dentro de un repositorio git")
			}
			if err := removeRagitHooks(repo); err != nil {
				return err
			}
			fmt.Println("\nragit desinstalado de este proyecto.")
			fmt.Println("Tu config personal no se ha tocado.")
			return nil
		},
	}
}

// ── prompt helpers ────────────────────────────────────────────────────────

func promptYes(r *bufio.Reader) bool        { return promptYesDefault(r, true) }
func promptYesDefault(r *bufio.Reader, def bool) bool {
	resp, _ := r.ReadString('\n')
	v := strings.ToLower(strings.TrimSpace(resp))
	if v == "" {
		return def
	}
	return v == "s" || v == "si" || v == "sí" || v == "y" || v == "yes"
}

func readPassword() string {
	if fd := int(syscall.Stdin); term.IsTerminal(fd) {
		b, err := term.ReadPassword(fd)
		fmt.Println()
		if err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	r := bufio.NewReader(os.Stdin)
	v, _ := r.ReadString('\n')
	return strings.TrimSpace(v)
}

func promptGitlab(r *bufio.Reader) error {
	fmt.Println()
	fmt.Print("  URL de GitLab (ej. https://gitlab.miempresa.com): ")
	host, _ := r.ReadString('\n')
	host = strings.TrimSpace(host)

	fmt.Print("  Personal Access Token (scope: api, read_user)\n  → GitLab → Preferencias → Access Tokens\n  Token: ")
	token := readPassword()

	if host == "" || token == "" {
		fmt.Println("  ⚠ No se guardó (campos vacíos).")
		return nil
	}
	if err := config.SetGitlab(host, token); err != nil {
		return fmt.Errorf("guardando GitLab: %w", err)
	}
	fmt.Println("  ✔ GitLab guardado en config global.")
	return nil
}

func promptJira(r *bufio.Reader) error {
	fmt.Println()
	fmt.Print("  URL de Jira (ej. https://miempresa.atlassian.net): ")
	url, _ := r.ReadString('\n')
	url = strings.TrimSpace(url)

	fmt.Print("  Email de Jira: ")
	user, _ := r.ReadString('\n')
	user = strings.TrimSpace(user)

	fmt.Print("  API Token (https://id.atlassian.com/manage-profile/security/api-tokens)\n  Token: ")
	token := readPassword()

	if url == "" || user == "" || token == "" {
		fmt.Println("  ⚠ No se guardó (campos vacíos).")
		return nil
	}
	if err := config.SetJira(url, user, token); err != nil {
		return fmt.Errorf("guardando Jira: %w", err)
	}
	fmt.Println("  ✔ Jira guardado en config global.")
	return nil
}
