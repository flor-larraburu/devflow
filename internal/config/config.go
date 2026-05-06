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
	Defaults struct {
		Remote string `yaml:"remote"`
	} `yaml:"defaults"`
}

const example = `gitlab:
  host: https://gitlab.miempresa.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx
defaults:
  remote: origin
`

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ragit", "config.yaml"), nil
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
	if c.Defaults.Remote == "" {
		c.Defaults.Remote = "origin"
	}
	if c.Gitlab.Host == "" {
		return nil, fmt.Errorf("falta gitlab.host en %s", p)
	}
	if c.Gitlab.Token == "" {
		return nil, fmt.Errorf("falta gitlab.token en %s", p)
	}
	return &c, nil
}
