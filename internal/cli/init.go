package cli

import (
	"bufio"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"ragit/internal/config"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Configura GitLab y Jira de forma interactiva",
		Long: `Guía interactiva para configurar ragit por primera vez.

Pregunta las credenciales de GitLab y Jira una a una y las guarda
en tu config global personal.

No necesitas estar dentro de ningún repo.
Para activar el tracker en un repo: ragit hooks install`,
		Example: `  ragit init`,
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(os.Stdin)

			fmt.Println()
			fmt.Println("── ragit init ──────────────────────────────────")

			// GitLab
			globalCfg := config.LoadOrEmpty()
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
				fmt.Printf("\n✓ GitLab ya configurado: %s\n", globalCfg.Gitlab.Host)
			}

			// Jira
			globalCfg = config.LoadOrEmpty()
			if !globalCfg.Jira.Enabled() {
				fmt.Println()
				fmt.Println("ℹ Jira no está configurado (opcional).")
				fmt.Print("  ¿Configurarlo ahora? (s/N): ")
				if promptYesDefault(reader, false) {
					if err := promptJira(reader); err != nil {
						return err
					}
				}
			} else {
				fmt.Printf("✓ Jira ya configurado: %s\n", globalCfg.Jira.URL)
			}

			fmt.Println()
			fmt.Println("✔ Listo. Verifica con:  ragit doctor")
			fmt.Println("  Para activar el tracker en un repo:  ragit hooks install")
			return nil
		},
	}
}
