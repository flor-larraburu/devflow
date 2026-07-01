package cli

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"ragit/internal/config"
	"ragit/internal/git"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Inicializa .ragit.yaml en el repo actual y lo sube al repo",
		Long: `Crea .ragit.yaml en la raíz del repositorio con la config del proyecto
(rama destino, remote, etc.) y lo commitea + pushea automáticamente.

Si aún no tienes configurado GitLab o Jira, te los pregunta aquí mismo
y los guarda en tu config global personal (sin credenciales en el repo).

Este archivo NO contiene credenciales — es seguro commitearlo y así
todo el equipo que clone el repo tiene la config lista sin configurar nada.`,
		Example: `  cd ~/projects/mi-proyecto
  ragit init`,
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(os.Stdin)

			fmt.Println()
			fmt.Println("── ragit init ──────────────────────────────────")

			// ── 1. Credenciales globales ──────────────────────────────────
			globalCfg := config.LoadOrEmpty()

			// GitLab
			if globalCfg.Gitlab.Host == "" || globalCfg.Gitlab.Token == "" {
				fmt.Println()
				fmt.Println("⚠ GitLab no está configurado.")
				fmt.Print("  ¿Configurarlo ahora? (S/n): ")
				if promptYes(reader) {
					if err := promptGitlab(reader); err != nil {
						return err
					}
				} else {
					fmt.Println("  ⚠ Sin GitLab ragit no puede crear MRs.")
				}
			} else {
				fmt.Printf("\n✓ GitLab: %s\n", globalCfg.Gitlab.Host)
			}

			// Jira
			globalCfg = config.LoadOrEmpty() // recargar por si se guardó GitLab
			if !globalCfg.Jira.Enabled() {
				fmt.Println()
				fmt.Println("ℹ Jira no está configurado (opcional — activa tracking e integración).")
				fmt.Print("  ¿Configurarlo ahora? (s/N): ")
				if promptYesDefault(reader, false) {
					if err := promptJira(reader); err != nil {
						return err
					}
				}
			} else {
				fmt.Printf("✓ Jira: %s\n", globalCfg.Jira.URL)
			}

			// ── 2. Config local del repo (.ragit.yaml) ────────────────────
			lp := config.LocalPath()
			if lp == "" {
				return fmt.Errorf("no estás dentro de un repositorio git")
			}
			if _, err := os.Stat(lp); err == nil {
				fmt.Printf("\nℹ Ya existe %s — no se sobreescribe.\n", lp)
				return nil
			}

			fmt.Println()
			fmt.Println("── Config del proyecto ─────────────────────────")
			fmt.Println()

			// Remote
			detectedRemote := "origin"
			if remotes, _ := git.ListRemotes(); len(remotes) == 1 {
				detectedRemote = remotes[0]
			}
			fmt.Printf("  Remote [%s]: ", detectedRemote)
			remoteInput := readLine(reader, detectedRemote)

			// Target branch
			detectedTarget := "develop"
			if branches, err := git.RemoteBranches(remoteInput); err == nil {
				for _, b := range []string{"develop", "main", "master"} {
					for _, rb := range branches {
						if rb == b {
							detectedTarget = b
							goto foundTarget
						}
					}
				}
			}
		foundTarget:
			fmt.Printf("  Rama destino por defecto [%s]: ", detectedTarget)
			targetInput := readLine(reader, detectedTarget)

			// Notify channel (opcional)
			fmt.Print("  Canal Slack/Teams para notificaciones (vacío para omitir): ")
			notifyInput, _ := reader.ReadString('\n')
			notifyInput = strings.TrimSpace(notifyInput)

			// Crear archivo
			p, err := config.WriteLocal(remoteInput, targetInput, notifyInput)
			if err != nil {
				return err
			}
			fmt.Printf("\n✔ Creado %s\n", p)

			// ── 3. Commit + push ──────────────────────────────────────────
			fmt.Println()
			fmt.Print("  ¿Commitear y pushear ahora? (S/n): ")
			if promptYes(reader) {
				fmt.Println()
				if err := gitAdd(p); err != nil {
					return fmt.Errorf("git add: %w", err)
				}
				if err := gitCommit("chore: añadir config de ragit (.ragit.yaml)"); err != nil {
					return fmt.Errorf("git commit: %w", err)
				}
				currentBranch, _ := git.CurrentBranch()
				if err := git.Push(remoteInput, currentBranch); err != nil {
					return fmt.Errorf("git push: %w", err)
				}
				fmt.Println("\n✔ .ragit.yaml commiteado y pusheado.")
				fmt.Println("  El equipo tendrá la config lista al hacer pull.")
			} else {
				fmt.Println()
				fmt.Println("  Cuando quieras subirlo:")
				fmt.Println("    git add .ragit.yaml && git commit -m \"chore: añadir config de ragit\" && git push")
			}
			return nil
		},
	}
}

// ── helpers ───────────────────────────────────────────────────────────────

func promptYes(r *bufio.Reader) bool {
	return promptYesDefault(r, true)
}

func promptYesDefault(r *bufio.Reader, defaultYes bool) bool {
	resp, _ := r.ReadString('\n')
	v := strings.ToLower(strings.TrimSpace(resp))
	if v == "" {
		return defaultYes
	}
	return v == "s" || v == "si" || v == "sí" || v == "y" || v == "yes"
}

func readLine(r *bufio.Reader, defaultVal string) string {
	v, _ := r.ReadString('\n')
	v = strings.TrimSpace(v)
	if v == "" {
		return defaultVal
	}
	return v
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
	host := readLine(r, "")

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
	url := readLine(r, "")

	fmt.Print("  Email de Jira: ")
	user := readLine(r, "")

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

func gitAdd(path string) error {
	cmd := exec.Command("git", "add", path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func gitCommit(msg string) error {
	cmd := exec.Command("git", "commit", "-m", msg)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

