package cli

import (
	"ragit/internal/config"
	"ragit/internal/gitlab"
)

func gitlabClient(cfg *config.Config) *gitlab.Client {
	return gitlab.New(cfg.Gitlab.Host, cfg.Gitlab.Token)
}
