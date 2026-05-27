package git

import (
	"regexp"
	"strings"
)

// RepoRoot devuelve el path absoluto del working directory del repo actual.
func RepoRoot() (string, error) {
	return run("rev-parse", "--show-toplevel")
}

var jiraKeyRe = regexp.MustCompile(`[A-Z][A-Z0-9_]+-\d+`)

// ExtractJiraKey intenta extraer una clave Jira (PROY-123) del nombre de
// rama. Primero aplica el regex configurado, y si éste captura grupos coge
// el primero con forma PROY-123. Como fallback busca cualquier match en la
// rama. Devuelve "" si no encuentra nada.
func ExtractJiraKey(branch, pattern string) string {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return ""
	}
	if pattern != "" {
		if re, err := regexp.Compile(pattern); err == nil {
			if m := re.FindStringSubmatch(branch); len(m) > 1 {
				for _, g := range m[1:] {
					if jiraKeyRe.MatchString(g) {
						return jiraKeyRe.FindString(g)
					}
				}
			}
		}
	}
	return jiraKeyRe.FindString(branch)
}
