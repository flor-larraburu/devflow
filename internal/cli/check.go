package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"ragit/internal/config"
	"ragit/internal/gitlab"
)

// requiredScopes son los scopes mínimos para que `ragit push` funcione.
// `api` ya incluye todo; `read_api`+`write_repository` no basta para crear MRs.
var requiredScopes = []string{"api"}

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Comprueba que el token de GitLab es válido y tiene los permisos suficientes",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			client := gitlab.New(cfg.Gitlab.Host, cfg.Gitlab.Token)

			fmt.Printf("→ Host:  %s\n", cfg.Gitlab.Host)

			user, err := client.CurrentUser()
			if err != nil {
				if strings.Contains(err.Error(), "401") {
					return fmt.Errorf("token inválido o revocado (401 Unauthorized)")
				}
				if strings.Contains(err.Error(), "403") {
					return fmt.Errorf("token sin permisos para /user (403 Forbidden)")
				}
				return fmt.Errorf("no se pudo contactar con GitLab: %w", err)
			}
			fmt.Printf("✔ Token válido — usuario: %s (%s)\n", user.Username, user.Name)

			tok, err := client.CurrentToken()
			if err != nil {
				if strings.Contains(err.Error(), "404") {
					fmt.Println("⚠ /personal_access_tokens/self no disponible (GitLab < 16.0): no se pueden verificar scopes automáticamente.")
					fmt.Printf("  Asegúrate de que el token tiene scope: %s\n", strings.Join(requiredScopes, ", "))
					return nil
				}
				return fmt.Errorf("consultando metadatos del token: %w", err)
			}

			if tok.Revoked {
				return fmt.Errorf("el token está revocado")
			}
			if !tok.Active {
				return fmt.Errorf("el token no está activo")
			}

			missing := missingScopes(tok.Scopes, requiredScopes)
			fmt.Printf("✔ Scopes del token: %s\n", strings.Join(tok.Scopes, ", "))
			if len(missing) > 0 {
				return fmt.Errorf("faltan scopes requeridos: %s\n  (necesarios para crear MRs: %s)",
					strings.Join(missing, ", "), strings.Join(requiredScopes, ", "))
			}
			if tok.ExpiresAt != "" {
				fmt.Printf("ℹ Expira: %s\n", tok.ExpiresAt)
			}
			fmt.Println("✔ Todo OK — el token tiene permisos suficientes para `ragit push`.")
			return nil
		},
	}
}

func missingScopes(have, need []string) []string {
	set := make(map[string]bool, len(have))
	for _, s := range have {
		set[s] = true
	}
	var missing []string
	for _, s := range need {
		if !set[s] {
			missing = append(missing, s)
		}
	}
	return missing
}
