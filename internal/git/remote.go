package git

import (
	"fmt"
	"net/url"
	"strings"
)

// ParseRemote acepta URLs de remote en formato SSH o HTTPS y devuelve el host
// y el path del proyecto (sin sufijo .git), por ejemplo "grupo/subgrupo/repo".
func ParseRemote(remote string) (host, projectPath string, err error) {
	r := strings.TrimSpace(remote)
	if r == "" {
		return "", "", fmt.Errorf("remote vacío")
	}

	// SSH estilo scp: git@host:grupo/repo(.git)
	if !strings.Contains(r, "://") && strings.Contains(r, "@") && strings.Contains(r, ":") {
		at := strings.Index(r, "@")
		colon := strings.Index(r, ":")
		if at < colon {
			host = r[at+1 : colon]
			projectPath = strings.TrimPrefix(r[colon+1:], "/")
			projectPath = strings.TrimSuffix(projectPath, ".git")
			if host == "" || projectPath == "" {
				return "", "", fmt.Errorf("remote SSH inválido: %q", remote)
			}
			return host, projectPath, nil
		}
	}

	// URL con esquema (https, ssh, git, http)
	u, perr := url.Parse(r)
	if perr != nil || u.Host == "" {
		return "", "", fmt.Errorf("remote no soportado: %q", remote)
	}
	host = u.Host
	projectPath = strings.TrimPrefix(u.Path, "/")
	projectPath = strings.TrimSuffix(projectPath, ".git")
	if projectPath == "" {
		return "", "", fmt.Errorf("remote sin path de proyecto: %q", remote)
	}
	return host, projectPath, nil
}
