package cli

import (
	"devflow/internal/config"
	"devflow/internal/gitlab"
)

func gitlabClient(cfg *config.Config) *gitlab.Client {
	return gitlab.New(cfg.Gitlab.Host, cfg.Gitlab.Token)
}
