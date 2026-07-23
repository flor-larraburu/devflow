package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/git"
	"devflow/internal/jira"
	"devflow/internal/notify"
)

// requiredScopes son los scopes mínimos del token de GitLab para que
// `devflow push` pueda crear MRs. `api` ya incluye todo lo necesario.
var requiredScopes = []string{"api"}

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

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Comprueba configuración, conectividad y estado del tracker",
		RunE: func(_ *cobra.Command, _ []string) error {
			d := &doctor{}
			defer d.summary()
			fmt.Print("\n── devflow doctor ────────────────────────────────\n\n")

			cfg, err := config.Load()
			if err != nil {
				d.fail("config.yaml", err.Error())
				return nil
			}
			cfgPath, _ := config.Path()
			d.ok("config.yaml", cfgPath)

			// GitLab
			if cfg.Gitlab.Host == "" || cfg.Gitlab.Token == "" {
				d.fail("GitLab", "host/token vacíos")
			} else {
				gl := gitlabClient(cfg)
				if u, err := gl.CurrentUser(); err != nil {
					d.fail("GitLab API", err.Error())
				} else {
					d.ok("GitLab API", fmt.Sprintf("conectado como %s (%s)", u.Username, u.Name))
					if tok, err := gl.CurrentToken(); err != nil {
						if strings.Contains(err.Error(), "404") {
							d.warn("GitLab token", "scopes no verificables", "GitLab < 16.0; asegúrate de tener scope api")
						} else {
							d.warn("GitLab token", err.Error(), "")
						}
					} else {
						switch {
						case tok.Revoked:
							d.fail("GitLab token", "revocado")
						case !tok.Active:
							d.fail("GitLab token", "inactivo")
						default:
							missing := missingScopes(tok.Scopes, requiredScopes)
							if len(missing) > 0 {
								d.fail("GitLab token", "faltan scopes: "+strings.Join(missing, ", "),
									"necesarios: "+strings.Join(requiredScopes, ", "))
							} else {
								note := ""
								if tok.ExpiresAt != "" {
									note = "expira " + tok.ExpiresAt
								}
								d.ok("GitLab token", strings.Join(tok.Scopes, ", "))
								if note != "" {
									d.line(" ", "", "", note)
								}
							}
						}
					}
				}
			}

			// Jira
			if !cfg.Jira.Enabled() {
				d.warn("Jira", "no configurado", "opcional; necesario para tracker / mr ready / push --jira")
			} else {
				jc := jira.New(cfg.Jira.URL, cfg.Jira.User, cfg.Jira.Token)
				if me, err := jc.Myself(); err != nil {
					d.fail("Jira API", err.Error())
				} else {
					name := me.DisplayName
					if name == "" {
						name = me.Email
					}
					d.ok("Jira API", "conectado como "+name)
				}
			}

			// Repo + hooks + local config
			repo, err := git.RepoRoot()
			if err == nil && repo != "" {
				d.ok("Repo actual", repo)
				hooksDir := filepath.Join(repo, ".git", "hooks")
				for _, h := range []string{"post-checkout", "post-commit"} {
					p := filepath.Join(hooksDir, h)
					b, err := os.ReadFile(p)
					if err != nil {
						d.warn("hook/"+h, "no instalado", "devflow hooks install")
						continue
					}
					if strings.Contains(string(b), devflowMarker) {
						d.ok("hook/"+h, "instalado")
					} else {
						d.warn("hook/"+h, "existe sin devflow", "devflow hooks install (se concatenará)")
					}
				}
			} else {
				d.warn("Repo actual", "no detectado", "ejecuta desde dentro de un repo git")
			}

			// Data dir
			dataDir, _ := config.DataDir()
			if _, err := os.Stat(dataDir); err == nil {
				d.ok("Directorio datos", dataDir)
			} else {
				d.warn("Directorio datos", dataDir, "se creará en el primer uso")
			}

			// Tracker state
			store, _ := trackerStore()
			if store != nil {
				if cur, _ := store.CurrentState(); cur != nil {
					tag := ""
					if cur.Paused {
						tag = " (pausada)"
					}
					d.ok("Sesión activa", fmt.Sprintf("%s — %s%s", cur.JiraKey, fmtDuration(cur.ElapsedSeconds), tag))
				} else {
					d.ok("Sesión activa", "ninguna")
				}
				pending := store.LoadPending()
				if len(pending) == 0 {
					d.ok("Worklogs pendientes", "ninguno")
				} else {
					d.warn("Worklogs pendientes", fmt.Sprintf("%d", len(pending)), "devflow pending --retry")
				}
			}

			// Notify channel
			if cfg.Stale.NotifyChannel == "" {
				d.warn("notify_channel", "no configurado", "opcional, para 'devflow stale --notify'")
			} else {
				d.ok("notify_channel", notify.Channel(cfg.Stale.NotifyChannel))
			}

			// Config summary
			d.ok("config", fmt.Sprintf("min_track=%dm idle=%dm stale=%.0fh target=%s",
				cfg.Tracker.MinTrackMinutes, cfg.Tracker.IdleThresholdMinutes,
				cfg.Stale.Hours, cfg.Defaults.TargetBranch))
			return nil
		},
	}
}

type doctor struct {
	fails int
	warns int
}

func (d *doctor) line(sym, label, val, note string) {
	n := ""
	if note != "" {
		n = "  " + note
	}
	fmt.Printf("  %s  %-22s %s%s\n", sym, label, val, n)
}
func (d *doctor) ok(label, val string)             { d.line("✓", label, val, "") }
func (d *doctor) warn(label, val, note string)     { d.warns++; d.line("⚠", label, val, note) }
func (d *doctor) fail(label, val string, note ...string) {
	d.fails++
	n := ""
	if len(note) > 0 {
		n = note[0]
	}
	d.line("✗", label, val, n)
}
func (d *doctor) summary() {
	fmt.Println("\n" + strings.Repeat("─", 50))
	switch {
	case d.fails == 0 && d.warns == 0:
		fmt.Println("  ✓ Todo OK.")
	default:
		if d.fails > 0 {
			fmt.Printf("  ✗ %d error(es) — algunas funcionalidades no estarán disponibles.\n", d.fails)
		}
		if d.warns > 0 {
			fmt.Printf("  ⚠ %d advertencia(s).\n", d.warns)
		}
	}
	fmt.Println()
}
