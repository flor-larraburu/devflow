package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/gitlab"
	"devflow/internal/jira"
	"devflow/internal/notify"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Configura GitLab, Jira y notificaciones de forma interactiva",
		Long: `Wizard interactivo para configurar DevFlow.

Configura paso a paso:
  1. GitLab (obligatorio) - Para crear Merge Requests
  2. Jira (opcional) - Para tracking de tiempo y transiciones
  3. Notificaciones (opcional) - Para alertas de MRs obsoletas

Las credenciales se guardan en tu config global personal.
No necesitas estar dentro de ningún repo.`,
		Example: `  devflow init`,
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(os.Stdin)
			cfgPath, _ := config.Path()

			fmt.Println()
			fmt.Println("===================================================")
			fmt.Println("         DevFlow - Configuración inicial          ")
			fmt.Println("===================================================")

			// ── GitLab (obligatorio) ─────────────────────────────────────
			fmt.Println()
			fmt.Println("--- GitLab (obligatorio) --------------------------")
			fmt.Println()

			globalCfg := config.LoadOrEmpty()
			if globalCfg.Gitlab.Host != "" && globalCfg.Gitlab.Token != "" {
				fmt.Printf("  GitLab ya configurado: %s\n", globalCfg.Gitlab.Host)
				fmt.Print("  ¿Reconfigurar? (s/N): ")
				if !promptYesDefault(reader, false) {
					// Verificar conexión
					fmt.Print("  Verificando conexión... ")
					gl := gitlab.New(globalCfg.Gitlab.Host, globalCfg.Gitlab.Token)
					if u, err := gl.CurrentUser(); err != nil {
						fmt.Printf("error: %v\n", err)
					} else {
						fmt.Printf("conectado como %s\n", u.Username)
					}
				} else {
					if err := promptGitlabWithValidation(reader); err != nil {
						return err
					}
				}
			} else {
				if err := promptGitlabWithValidation(reader); err != nil {
					return err
				}
			}

			// ── Jira (opcional) ──────────────────────────────────────────
			fmt.Println()
			fmt.Println("--- Jira (opcional) -------------------------------")
			fmt.Println()
			fmt.Println("  Jira permite tracking automático de tiempo y")
			fmt.Println("  transiciones de estado al crear/publicar MRs.")
			fmt.Println()

			globalCfg = config.LoadOrEmpty()
			if globalCfg.Jira.Enabled() {
				fmt.Printf("  Jira ya configurado: %s\n", globalCfg.Jira.URL)
				fmt.Print("  ¿Reconfigurar? (s/N): ")
				if !promptYesDefault(reader, false) {
					// Verificar conexión
					fmt.Print("  Verificando conexión... ")
					jc := jira.New(globalCfg.Jira.URL, globalCfg.Jira.User, globalCfg.Jira.Token)
					if me, err := jc.Myself(); err != nil {
						fmt.Printf("error: %v\n", err)
					} else {
						name := me.DisplayName
						if name == "" {
							name = me.Email
						}
						fmt.Printf("conectado como %s\n", name)
					}
				} else {
					if err := promptJiraWithValidation(reader); err != nil {
						return err
					}
				}
			} else {
				fmt.Print("  ¿Configurar Jira? (s/N): ")
				if promptYesDefault(reader, false) {
					if err := promptJiraWithValidation(reader); err != nil {
						return err
					}
				} else {
					fmt.Println("  Omitido. Puedes configurarlo luego con: devflow init")
				}
			}

			// ── Notificaciones (opcional) ────────────────────────────────
			fmt.Println()
			fmt.Println("--- Notificaciones (opcional) ---------------------")
			fmt.Println()
			fmt.Println("  Recibe alertas de MRs obsoletas en Slack, Teams")
			fmt.Println("  o por correo con: devflow stale --notify")
			fmt.Println()

			globalCfg = config.LoadOrEmpty()
			if globalCfg.Stale.NotifyChannel != "" {
				backend := notify.Channel(globalCfg.Stale.NotifyChannel)
				fmt.Printf("  Canal ya configurado: %s\n", backend)
				fmt.Print("  ¿Reconfigurar? (s/N): ")
				if promptYesDefault(reader, false) {
					promptNotify(reader)
				}
			} else {
				fmt.Print("  ¿Configurar notificaciones? (s/N): ")
				if promptYesDefault(reader, false) {
					promptNotify(reader)
				} else {
					fmt.Println("  Omitido. Puedes configurarlo luego con: devflow config notify <url>")
				}
			}

			// ── Resumen ──────────────────────────────────────────────────
			fmt.Println()
			fmt.Println("===================================================")
			fmt.Println("          Configuración completada                ")
			fmt.Println("===================================================")
			fmt.Println()
			fmt.Printf("  Config guardada en: %s\n", cfgPath)
			fmt.Println()
			fmt.Println("  Próximos pasos:")
			fmt.Println("    1. cd tu-repositorio")
			fmt.Println("    2. devflow hooks install")
			fmt.Println("    3. devflow push")
			fmt.Println()
			fmt.Println("  Verifica la configuración con: devflow doctor")
			fmt.Println()
			return nil
		},
	}
}

// promptGitlabWithValidation pide y valida las credenciales de GitLab.
func promptGitlabWithValidation(r *bufio.Reader) error {
	fmt.Print("  URL de GitLab: ")
	host, _ := r.ReadString('\n')
	host = strings.TrimSpace(host)
	if host == "" {
		fmt.Println("  ✗ URL vacía, omitido.")
		return nil
	}

	fmt.Print("  Personal Access Token (scope: api): ")
	token := readPassword()
	if token == "" {
		fmt.Println("  ✗ Token vacío, omitido.")
		return nil
	}

	// Validar
	fmt.Print("  Verificando... ")
	gl := gitlab.New(host, token)
	u, err := gl.CurrentUser()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return fmt.Errorf("no se pudo conectar a GitLab")
	}
	fmt.Printf("conectado como %s (%s)\n", u.Username, u.Name)

	// Guardar
	if err := config.SetGitlab(host, token); err != nil {
		return fmt.Errorf("guardando GitLab: %w", err)
	}
	fmt.Println("  ✔ GitLab guardado.")
	return nil
}

// promptJiraWithValidation pide y valida las credenciales de Jira.
func promptJiraWithValidation(r *bufio.Reader) error {
	fmt.Print("  URL de Jira (ej. https://your-company.atlassian.net): ")
	url, _ := r.ReadString('\n')
	url = strings.TrimSpace(url)
	if url == "" {
		fmt.Println("  ✗ URL vacía, omitido.")
		return nil
	}

	fmt.Print("  Email de tu cuenta Jira: ")
	user, _ := r.ReadString('\n')
	user = strings.TrimSpace(user)
	if user == "" {
		fmt.Println("  ✗ Email vacío, omitido.")
		return nil
	}

	fmt.Print("  API Token: ")
	token := readPassword()
	if token == "" {
		fmt.Println("  ✗ Token vacío, omitido.")
		return nil
	}

	// Validar
	fmt.Print("  Verificando... ")
	jc := jira.New(url, user, token)
	me, err := jc.Myself()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return fmt.Errorf("no se pudo conectar a Jira")
	}
	name := me.DisplayName
	if name == "" {
		name = me.Email
	}
	fmt.Printf("conectado como %s\n", name)

	// Guardar
	if err := config.SetJira(url, user, token); err != nil {
		return fmt.Errorf("guardando Jira: %w", err)
	}
	fmt.Println("  ✔ Jira guardado.")
	return nil
}

// promptNotify pide y guarda el canal de notificaciones.
func promptNotify(r *bufio.Reader) {
	fmt.Println()
	fmt.Println("  Formatos válidos:")
	fmt.Println("    - https://hooks.slack.com/services/...  (Slack)")
	fmt.Println("    - https://example.webhook.office.com/...  (Teams)")
	fmt.Println("    - smtp:host:port:user:pass:to@example.com  (Email)")
	fmt.Println()
	fmt.Print("  URL del canal: ")
	channel, _ := r.ReadString('\n')
	channel = strings.TrimSpace(channel)
	if channel == "" {
		fmt.Println("  ✗ URL vacía, omitido.")
		return
	}

	backend := notify.Channel(channel)
	if backend == "unknown" {
		fmt.Println("  ✗ Formato no reconocido.")
		return
	}

	if err := config.SetNotify(channel); err != nil {
		fmt.Printf("  ✗ Error guardando: %v\n", err)
		return
	}
	fmt.Printf("  ✔ Canal guardado (%s).\n", backend)
	fmt.Println("  Pruébalo con: devflow config notify --test")
}
