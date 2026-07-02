package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"ragit/internal/config"
	"ragit/internal/notify"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Gestiona la configuración de ragit",
	}
	cmd.AddCommand(newConfigNotifyCmd())
	return cmd
}

func newConfigNotifyCmd() *cobra.Command {
	var test bool

	cmd := &cobra.Command{
		Use:   "notify <url>",
		Short: "Configura el canal de notificaciones para ragit stale --notify",
		Long: `Guarda la URL del canal en stale.notify_channel de config.yaml.

Formatos aceptados:
  https://hooks.slack.com/...                     → Slack
  https://*.webhook.office.com/...                → Teams (webhook)
  smtp:host:port:user:password:destinatario       → SMTP / Teams por correo

Ejemplo Teams por correo del canal:
  ragit config notify "smtp:smtp.office365.com:587:yo@empresa.com:PASS:canal@emea.teams.ms"

Usa --test para enviar un mensaje de prueba al canal configurado.`,
		Example: `  ragit config notify "smtp:smtp.office365.com:587:yo@empresa.com:PASS:c613dfac@emea.teams.ms"
  ragit config notify --test`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// -- modo --test: usa el canal ya guardado
			if test && len(args) == 0 {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				if cfg.Stale.NotifyChannel == "" {
					return fmt.Errorf("stale.notify_channel no está configurado. Pásalo como argumento:\n  ragit config notify \"smtp:...\"")
				}
				return sendTest(cfg.Stale.NotifyChannel)
			}

			if len(args) == 0 {
				return fmt.Errorf("falta la URL del canal. Uso: ragit config notify <url>")
			}

			channel := strings.TrimSpace(args[0])
			backend := notify.Channel(channel)
			if backend == "unknown" {
				return fmt.Errorf("formato de canal no reconocido: %s\n\nFormatos válidos: https://hooks.slack.com/... | https://*.webhook.office.com/... | smtp:host:port:user:pwd:to", channel)
			}

			// Guardar
			c := config.LoadOrEmpty()
			c.Stale.NotifyChannel = channel
			if err := config.SetNotify(channel); err != nil {
				return fmt.Errorf("guardando config: %w", err)
			}
			_ = c
			fmt.Printf("✔ Canal configurado (%s): %s\n", backend, channel)

			if test {
				return sendTest(channel)
			}

			fmt.Println()
			fmt.Println("  Pruébalo con:  ragit config notify --test")
			fmt.Println("  O directamente: ragit stale --notify")
			return nil
		},
	}

	cmd.Flags().BoolVar(&test, "test", false, "Envía un mensaje de prueba al canal configurado")
	return cmd
}

func sendTest(channel string) error {
	fmt.Printf("\nEnviando mensaje de prueba a %s (%s)…\n", channel, notify.Channel(channel))
	err := notify.Send(
		channel,
		"ragit — prueba de notificación",
		fmt.Sprintf("✅ Canal configurado correctamente en ragit.\n\n%s", time.Now().Format("02/01/2006 15:04")),
		nil,
	)
	if err != nil {
		return fmt.Errorf("error enviando prueba: %w", err)
	}
	fmt.Println("✔ Mensaje enviado. Revisa el canal.")
	return nil
}
