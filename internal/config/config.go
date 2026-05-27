package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Gitlab struct {
		Host  string `yaml:"host"`
		Token string `yaml:"token"`
	} `yaml:"gitlab"`

	Jira JiraConfig `yaml:"jira"`

	Defaults struct {
		Remote        string `yaml:"remote"`
		TargetBranch  string `yaml:"target_branch"`
		BranchPattern string `yaml:"branch_pattern"`
	} `yaml:"defaults"`

	Tracker TrackerConfig `yaml:"tracker"`
	Stale   StaleConfig   `yaml:"stale"`
}

type JiraConfig struct {
	URL      string            `yaml:"url"`
	User     string            `yaml:"user"`
	Token    string            `yaml:"token"`
	Statuses JiraStatusesConfig `yaml:"statuses"`
}

type JiraStatusesConfig struct {
	InProgress    string `yaml:"in_progress"`
	InReview      string `yaml:"in_review"`
	InReviewDraft string `yaml:"in_review_draft"`
	Done          string `yaml:"done"`
}

type TrackerConfig struct {
	MinTrackMinutes      int `yaml:"min_track_minutes"`
	IdleThresholdMinutes int `yaml:"idle_threshold_minutes"`
}

type StaleConfig struct {
	Hours         float64 `yaml:"hours"`
	NotifyChannel string  `yaml:"notify_channel"`
}

// Enabled indica si hay credenciales mínimas de Jira configuradas.
func (j JiraConfig) Enabled() bool {
	return j.URL != "" && j.User != "" && j.Token != ""
}

// DefaultBranchPattern es el regex por defecto para extraer la key de Jira
// del nombre de una rama (ej: feature/QMS-123-foo → QMS-123).
const DefaultBranchPattern = `^(feature|fix|chore)/([A-Z]+-[0-9]+)-.*$`

const (
	defaultMinTrackMinutes      = 2
	defaultIdleThresholdMinutes = 60
	defaultStaleHours           = 48.0
	defaultTargetBranch         = "develop"
)

const example = `gitlab:
  host: https://gitlab.miempresa.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx

# Opcional — sólo necesario para los comandos que integran con Jira
# (status/log/stop/restart/pending/sync, mr ready, push --jira…).
# jira:
#   url: https://miempresa.atlassian.net
#   user: yo@empresa.com
#   token: ATATT...
#   statuses:
#     in_progress: "En progreso"
#     in_review: "En revisión"
#     in_review_draft: ""
#     done: "Hecho"

defaults:
  remote: origin
  target_branch: develop
  branch_pattern: '^(feature|fix|chore)/([A-Z]+-[0-9]+)-.*$'

# tracker:
#   min_track_minutes: 2
#   idle_threshold_minutes: 60

# stale:
#   hours: 48
#   notify_channel: ""  # https://hooks.slack.com/... | https://*.webhook.office.com/... | smtp:host:port:user:pwd:to
`

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ragit", "config.yaml"), nil
}

// DataDir devuelve el directorio donde se guarda el estado persistente del
// tracker (state.json, pending.json, time_log.json, stack.json). En macOS:
// ~/Library/Application Support/ragit/data
func DataDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ragit", "data"), nil
}

func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no se encontró la configuración en %s\n\nCrea el archivo con este contenido y reemplaza host/token:\n\n%s", p, example)
		}
		return nil, fmt.Errorf("leyendo %s: %w", p, err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parseando %s: %w", p, err)
	}
	c.Gitlab.Host = strings.TrimRight(strings.TrimSpace(c.Gitlab.Host), "/")
	c.Gitlab.Token = strings.TrimSpace(c.Gitlab.Token)
	c.Jira.URL = strings.TrimRight(strings.TrimSpace(c.Jira.URL), "/")
	c.Jira.User = strings.TrimSpace(c.Jira.User)
	c.Jira.Token = strings.TrimSpace(c.Jira.Token)
	if c.Defaults.Remote == "" {
		c.Defaults.Remote = "origin"
	}
	if c.Defaults.TargetBranch == "" {
		c.Defaults.TargetBranch = defaultTargetBranch
	}
	if c.Defaults.BranchPattern == "" {
		c.Defaults.BranchPattern = DefaultBranchPattern
	}
	if c.Tracker.MinTrackMinutes == 0 {
		c.Tracker.MinTrackMinutes = defaultMinTrackMinutes
	}
	if c.Tracker.IdleThresholdMinutes == 0 {
		c.Tracker.IdleThresholdMinutes = defaultIdleThresholdMinutes
	}
	if c.Stale.Hours == 0 {
		c.Stale.Hours = defaultStaleHours
	}
	if c.Gitlab.Host == "" {
		return nil, fmt.Errorf("falta gitlab.host en %s", p)
	}
	if c.Gitlab.Token == "" {
		return nil, fmt.Errorf("falta gitlab.token en %s", p)
	}
	return &c, nil
}
