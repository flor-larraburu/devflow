package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"devflow/internal/config"
	"devflow/internal/git"
	"devflow/internal/jira"
	"devflow/internal/repocfg"
	"devflow/internal/stack"
)

func newJiraCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "jira",
		Short: "Integración con Jira: crear issues, configurar proyecto",
	}
	cmd.AddCommand(newJiraInitCmd())
	cmd.AddCommand(newJiraCreateCmd())
	return cmd
}

// ── devflow jira init ───────────────────────────────────────────────────────

func newJiraInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Crea .devflow.yaml en el repo con la config del proyecto Jira",
		Long: `Guía interactiva para configurar el proyecto Jira de este repositorio.
Genera .devflow.yaml (sin credenciales — se puede commitear) con:
  - Clave del proyecto Jira (p. ej. PEOIT)
  - Tipo de issue por defecto (Story / Task / Bug)
  - Prefijo de rama (feature / fix / chore)`,
		Example: `  cd ~/projects/operations
  devflow jira init`,
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(os.Stdin)

			p := repocfg.Path()
			if p == "" {
				return fmt.Errorf("no estás dentro de un repositorio git")
			}

			// Cargar existente si lo hay
			existing, err := repocfg.Load()
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if existing == nil {
				existing = &repocfg.Config{}
			}

			fmt.Println()
			fmt.Println("── devflow jira init ─────────────────────────────")
			fmt.Println()

			// Rama destino
			defTarget := existing.TargetBranch
			if defTarget == "" {
				defTarget = "develop"
			}
			fmt.Printf("  Rama destino para MRs [%s]: ", defTarget)
			existing.TargetBranch = readLineDefault(reader, defTarget)

			// Proyecto
			defProject := existing.Jira.Project
			fmt.Printf("  Clave del proyecto Jira [%s]: ", orDefault(defProject, "PEOIT"))
			existing.Jira.Project = strings.ToUpper(readLineDefault(reader, orDefault(defProject, "PEOIT")))

			// Tipo de issue
			defType := existing.Jira.IssueType
			if defType == "" {
				defType = "Story"
			}
			fmt.Printf("  Tipo de issue por defecto (Story/Task/Bug) [%s]: ", defType)
			t := readLineDefault(reader, defType)
			existing.Jira.IssueType = normalizeIssueType(t)

			// Prefijo de rama
			defPrefix := existing.Jira.BranchPrefix
			if defPrefix == "" {
				defPrefix = "feature"
			}
			fmt.Printf("  Prefijo de rama (feature/fix/chore) [%s]: ", defPrefix)
			existing.Jira.BranchPrefix = readLineDefault(reader, defPrefix)

			// Equipo
			fmt.Printf("  ARI del equipo (vacío para omitir) [%s]: ", orDefault(existing.Jira.TeamID, ""))
			existing.Jira.TeamID = readLineDefault(reader, existing.Jira.TeamID)

			// Campo del equipo — autodetectar si no está configurado
			if existing.Jira.TeamID != "" {
				if existing.Jira.TeamField == "" {
					fmt.Printf("  Detectando campo de equipo en %s…", existing.Jira.Project)
					cfg2, _ := config.Load()
					if cfg2 != nil {
						jc2 := jira.New(cfg2.Jira.URL, cfg2.Jira.User, cfg2.Jira.Token)
						existing.Jira.TeamField = jc2.DetectTeamField(existing.Jira.Project)
					}
					if existing.Jira.TeamField != "" {
						fmt.Printf(" %s\n", existing.Jira.TeamField)
					} else {
						fmt.Println(" no encontrado")
					}
				}
				fmt.Printf("  Campo Jira del equipo (customfield_XXXXX) [%s]: ", orDefault(existing.Jira.TeamField, ""))
				existing.Jira.TeamField = readLineDefault(reader, existing.Jira.TeamField)
			}

			// Story points (opcional)
			fmt.Printf("  Campo de story points (vacío para autodetectar) [%s]: ", existing.Jira.StoryPointsField)
			spf := readLineDefault(reader, existing.Jira.StoryPointsField)
			existing.Jira.StoryPointsField = strings.TrimSpace(spf)

			// Guardar
			saved, err := repocfg.Write(existing)
			if err != nil {
				return fmt.Errorf("guardando %s: %w", repocfg.Filename, err)
			}
			fmt.Printf("\n✔ Guardado: %s\n", saved)
			fmt.Println()
			fmt.Println("  Puedes commitearlo para que todo el equipo lo tenga:")
			fmt.Printf("    git add %s && git commit -m \"chore: añadir config devflow jira\"\n", repocfg.Filename)
			return nil
		},
	}
}

// ── devflow jira create ─────────────────────────────────────────────────────

func newJiraCreateCmd() *cobra.Command {
	var (
		flagProject   string
		flagType      string
		flagPrefix    string
		flagNoBranch  bool
	)

	cmd := &cobra.Command{
		Use:   "create [título]",
		Short: "Crea un issue en Jira y saca la rama automáticamente",
		Long: `Crea un issue en Jira de forma interactiva y hace checkout de la rama
correspondiente (feature/PEOIT-567-titulo-del-issue).

Lee la configuración del proyecto desde .devflow.yaml del repo actual.
Si no existe, usa los flags o te lo pregunta.`,
		Example: `  devflow jira create
  devflow jira create "Nuevo botón de login"
  devflow jira create "Fix crash en iOS" --type Bug --prefix fix`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if !cfg.Jira.Enabled() {
				return fmt.Errorf("Jira no está configurado. Ejecuta: devflow init")
			}

			reader := bufio.NewReader(os.Stdin)

			// Cargar .devflow.yaml si existe
			rc, _ := repocfg.Load()
			if rc == nil {
				rc = &repocfg.Config{}
			}

			fmt.Println()
			fmt.Println("── devflow jira create ───────────────────────────")
			fmt.Println()

			// Proyecto
			project := firstNonEmpty(flagProject, rc.Jira.Project)
			if project == "" {
				fmt.Print("  Proyecto Jira (p. ej. PEOIT): ")
				project = strings.ToUpper(readLineDefault(reader, ""))
				if project == "" {
					return fmt.Errorf("el proyecto no puede estar vacío")
				}
			} else {
				fmt.Printf("  Proyecto: %s\n", project)
			}

			// Tipo
			issueType := firstNonEmpty(flagType, rc.Jira.IssueType, "Story")
			fmt.Printf("  Tipo (Story/Task/Bug) [%s]: ", issueType)
			t := readLineDefault(reader, issueType)
			issueType = normalizeIssueType(t)

			// Título
			summary := ""
			if len(args) > 0 {
				summary = strings.Join(args, " ")
				fmt.Printf("  Título: %s\n", summary)
			} else {
				fmt.Print("  Título: ")
				summary = readLineDefault(reader, "")
				if summary == "" {
					return fmt.Errorf("el título no puede estar vacío")
				}
			}

			// Descripción (opcional)
			fmt.Print("  Descripción (vacío para omitir): ")
			description := readLineDefault(reader, "")

			// Story points (opcional)
			fmt.Print("  Story points (vacío para omitir): ")
			spStr := readLineDefault(reader, "")
			storyPoints := 0
			if spStr != "" {
				storyPoints, _ = strconv.Atoi(spStr)
			}

			// Campo de story points
			spField := rc.Jira.StoryPointsField
			jc := jira.New(cfg.Jira.URL, cfg.Jira.User, cfg.Jira.Token)
			if storyPoints > 0 && spField == "" {
				fmt.Print("  Detectando campo de story points…")
				spField = jc.DetectStoryPointsField(project)
				if spField != "" {
					fmt.Printf(" %s\n", spField)
				} else {
					fmt.Println(" no encontrado, se omiten los puntos")
					storyPoints = 0
				}
			}

			// Crear issue
			fmt.Println()
			fmt.Printf("  Creando %s en %s…\n", issueType, project)
			key, err := jc.CreateIssue(jira.CreateIssueInput{
				Project:          project,
				IssueType:        issueType,
				Summary:          summary,
				Description:      description,
				StoryPoints:      storyPoints,
				StoryPointsField: spField,
				TeamID:           rc.Jira.TeamID,
				TeamField:        rc.Jira.TeamField,
			})
			if err != nil {
				if he, ok := err.(*jira.HTTPError); ok {
					return fmt.Errorf("Jira: %s", he.Message())
				}
				return fmt.Errorf("creando issue: %w", err)
			}

			issueURL := fmt.Sprintf("%s/browse/%s", strings.TrimRight(cfg.Jira.URL, "/"), key)
			fmt.Printf("  ✔ %s creado: %s\n", key, issueURL)

			// Rama
			if flagNoBranch {
				return nil
			}

			prefix := firstNonEmpty(flagPrefix, rc.Jira.BranchPrefix, "feature")
			slug := toSlug(summary)
			branchName := fmt.Sprintf("%s/%s-%s", prefix, key, slug)

			// Determinar la rama padre (para registrar en el stack)
			parentBranch := rc.TargetBranch
			if parentBranch == "" {
				if globalCfg, err := config.Load(); err == nil {
					parentBranch = globalCfg.Defaults.TargetBranch
				}
			}

			fmt.Println()
			fmt.Printf("  ¿Crear rama '%s'? (S/n): ", branchName)
			if promptYes(reader) {
				if err := git.CheckoutNewBranch(branchName); err != nil {
					return fmt.Errorf("creando rama: %w", err)
				}
				fmt.Printf("  ✔ Rama creada y activa: %s\n", branchName)

				// Registrar en el stack para que devflow push sepa el destino
				if parentBranch != "" {
					if dataDir, err := config.DataDir(); err == nil {
						if repoRoot, err := git.RepoRoot(); err == nil {
							st := stack.NewStore(dataDir)
							_ = st.Register(repoRoot, branchName, parentBranch, 0, "")
						}
					}
				}
			}
			fmt.Println()
			return nil
		},
	}

	cmd.Flags().StringVar(&flagProject, "project", "", "Clave del proyecto Jira (p. ej. PEOIT)")
	cmd.Flags().StringVar(&flagType, "type", "", "Tipo de issue: Story, Task, Bug…")
	cmd.Flags().StringVar(&flagPrefix, "prefix", "", "Prefijo de rama: feature, fix, chore…")
	cmd.Flags().BoolVar(&flagNoBranch, "no-branch", false, "No crear rama, solo el issue en Jira")
	return cmd
}

// ── helpers ───────────────────────────────────────────────────────────────

func readLineDefault(r *bufio.Reader, def string) string {
	v, _ := r.ReadString('\n')
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

func normalizeIssueType(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "task", "tarea":
		return "Task"
	case "bug", "error":
		return "Bug"
	default:
		return "Story"
	}
}

func toSlug(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	result := strings.TrimRight(b.String(), "-")
	if len(result) > 50 {
		result = result[:50]
		if i := strings.LastIndex(result, "-"); i > 0 {
			result = result[:i]
		}
	}
	return result
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func orDefault(v, def string) string {
	if v != "" {
		return v
	}
	return def
}
