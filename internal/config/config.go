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
  host: https://gitlab.example.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx

# Opcional — sólo necesario para los comandos que integran con Jira
# (status/log/stop/restart/pending/sync, mr ready, push --jira…).
# jira:
#   url: https://your-company.atlassian.net
#   user: user@example.com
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

// LocalPath devuelve "" siempre (soporte .devflow.yaml eliminado).
// Se mantiene para no romper referencias en doctor/hook.
func LocalPath() string { return "" }

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "devflow", "config.yaml"), nil
}

// DataDir devuelve el directorio donde se guarda el estado persistente del
// tracker (state.json, pending.json, time_log.json, stack.json). En macOS:
// ~/Library/Application Support/devflow/data
func DataDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "devflow", "data"), nil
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

// writeGlobal persiste la config global en disco escribiendo sólo los campos
// que tienen valor (no serializa ceros ni cadenas vacías).
func writeGlobal(c *Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}

	// Construimos un mapa con sólo los campos no vacíos para evitar que
	// yaml.Marshal vuelque ceros que luego sobreescriben los defaults.
	type minJira struct {
		URL   string `yaml:"url,omitempty"`
		User  string `yaml:"user,omitempty"`
		Token string `yaml:"token,omitempty"`
	}
	type minGitlab struct {
		Host  string `yaml:"host,omitempty"`
		Token string `yaml:"token,omitempty"`
	}
	type minDefaults struct {
		Remote        string `yaml:"remote,omitempty"`
		TargetBranch  string `yaml:"target_branch,omitempty"`
		BranchPattern string `yaml:"branch_pattern,omitempty"`
	}
	type minTracker struct {
		MinTrackMinutes      int `yaml:"min_track_minutes,omitempty"`
		IdleThresholdMinutes int `yaml:"idle_threshold_minutes,omitempty"`
	}
	type minStale struct {
		Hours         float64 `yaml:"hours,omitempty"`
		NotifyChannel string  `yaml:"notify_channel,omitempty"`
	}
	type minConfig struct {
		Gitlab   minGitlab   `yaml:"gitlab"`
		Jira     *minJira    `yaml:"jira,omitempty"`
		Defaults *minDefaults `yaml:"defaults,omitempty"`
		Tracker  *minTracker  `yaml:"tracker,omitempty"`
		Stale    *minStale    `yaml:"stale,omitempty"`
	}

	m := minConfig{
		Gitlab: minGitlab{Host: c.Gitlab.Host, Token: c.Gitlab.Token},
	}
	if c.Jira.URL != "" || c.Jira.User != "" || c.Jira.Token != "" {
		m.Jira = &minJira{URL: c.Jira.URL, User: c.Jira.User, Token: c.Jira.Token}
	}
	if c.Defaults.Remote != "" || c.Defaults.TargetBranch != "" || c.Defaults.BranchPattern != "" {
		m.Defaults = &minDefaults{
			Remote:        c.Defaults.Remote,
			TargetBranch:  c.Defaults.TargetBranch,
			BranchPattern: c.Defaults.BranchPattern,
		}
	}
	if c.Tracker.MinTrackMinutes != 0 || c.Tracker.IdleThresholdMinutes != 0 {
		m.Tracker = &minTracker{
			MinTrackMinutes:      c.Tracker.MinTrackMinutes,
			IdleThresholdMinutes: c.Tracker.IdleThresholdMinutes,
		}
	}
	if c.Stale.Hours != 0 || c.Stale.NotifyChannel != "" {
		m.Stale = &minStale{Hours: c.Stale.Hours, NotifyChannel: c.Stale.NotifyChannel}
	}

	data, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

// LoadOrEmpty carga la config global sin validar host/token.
// Si el archivo no existe devuelve una config vacía.
func LoadOrEmpty() *Config {
	return loadOrEmpty()
}

// loadOrEmpty es la implementación interna.
func loadOrEmpty() *Config {
	p, err := Path()
	if err != nil {
		return &Config{}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return &Config{}
	}
	var c Config
	_ = yaml.Unmarshal(data, &c)
	return &c
}

// SetGitlab persiste el host y token de GitLab sin tocar el resto de la config.
func SetGitlab(host, token string) error {
	c := loadOrEmpty()
	c.Gitlab.Host = strings.TrimRight(strings.TrimSpace(host), "/")
	c.Gitlab.Token = strings.TrimSpace(token)
	return writeGlobal(c)
}

// SetNotify persiste el canal de notificaciones sin tocar el resto de la config.
func SetNotify(channel string) error {
	c := loadOrEmpty()
	c.Stale.NotifyChannel = strings.TrimSpace(channel)
	// Preservar el default de horas para que writeGlobal no pierda el bloque stale.
	if c.Stale.Hours == 0 {
		c.Stale.Hours = defaultStaleHours
	}
	return writeGlobal(c)
}

// SetJira persiste las credenciales de Jira sin tocar el resto de la config.
func SetJira(url, user, token string) error {
	c := loadOrEmpty()
	c.Jira.URL = strings.TrimRight(strings.TrimSpace(url), "/")
	c.Jira.User = strings.TrimSpace(user)
	c.Jira.Token = strings.TrimSpace(token)
	return writeGlobal(c)
}

