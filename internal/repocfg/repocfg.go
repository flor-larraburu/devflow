// Package repocfg gestiona .devflow.yaml — config por repositorio.
// Solo contiene settings del proyecto (sin credenciales): proyecto Jira,
// tipo de issue, branch prefix, etc.
package repocfg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const Filename = ".devflow.yaml"

// Config es la configuración de un repositorio concreto.
type Config struct {
	TargetBranch string     `yaml:"target_branch"` // rama destino por defecto para MRs de este repo
	Jira         JiraConfig `yaml:"jira"`
}

type JiraConfig struct {
	Project          string `yaml:"project"`           // clave del proyecto, p. ej. PEOIT
	IssueType        string `yaml:"issue_type"`         // Story, Task, Bug…
	StoryPointsField string `yaml:"story_points_field"` // customfield_10016 (autodetectado si vacío)
	BranchPrefix     string `yaml:"branch_prefix"`      // feature, fix, chore… (default: feature)
	TeamID           string `yaml:"team_id"`            // ARI del equipo: /people/team/UUID
	TeamField        string `yaml:"team_field"`         // customfield del campo equipo, p. ej. customfield_10001
}

// Path devuelve la ruta al .devflow.yaml del repo actual, o "" si no estamos
// dentro de un repo git.
func Path() string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	root := strings.TrimSpace(string(out))
	if root == "" {
		return ""
	}
	return filepath.Join(root, Filename)
}

// Load lee el .devflow.yaml del repo actual. Devuelve error si no existe o
// está malformado. Usa ErrNotExist si simplemente no existe.
func Load() (*Config, error) {
	p := Path()
	if p == "" {
		return nil, fmt.Errorf("no estás dentro de un repositorio git")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, os.ErrNotExist
		}
		return nil, fmt.Errorf("leyendo %s: %w", p, err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parseando %s: %w", p, err)
	}
	if c.Jira.BranchPrefix == "" {
		c.Jira.BranchPrefix = "feature"
	}
	if c.Jira.IssueType == "" {
		c.Jira.IssueType = "Story"
	}
	return &c, nil
}

// Write guarda la config en el .devflow.yaml del repo actual.
func Write(c *Config) (string, error) {
	p := Path()
	if p == "" {
		return "", fmt.Errorf("no estás dentro de un repositorio git")
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return "", err
	}
	header := "# devflow — configuración del proyecto (sin credenciales, se puede commitear)\n"
	if err := os.WriteFile(p, append([]byte(header), data...), 0o644); err != nil {
		return "", err
	}
	return p, nil
}
