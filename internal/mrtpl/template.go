// Package mrtpl genera título y descripción estándar de una MR a partir
// de los datos de la issue de Jira.
package mrtpl

import (
	"fmt"
	"strings"
)

// FormatDuration convierte segundos a "1h 30m" / "45m" / "< 1m" / "No registrado".
func FormatDuration(seconds int) string {
	if seconds <= 0 {
		return "No registrado"
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	var parts []string
	if h > 0 {
		parts = append(parts, fmt.Sprintf("%dh", h))
	}
	if m > 0 {
		parts = append(parts, fmt.Sprintf("%dm", m))
	}
	if len(parts) == 0 {
		return "< 1m"
	}
	return strings.Join(parts, " ")
}

// Title genera "Draft: [KEY] resumen" o "[KEY] resumen".
func Title(issueKey, summary string, draft bool) string {
	base := fmt.Sprintf("[%s] %s", issueKey, summary)
	if draft {
		return "Draft: " + base
	}
	return base
}

type DescriptionInput struct {
	JiraSummary     string
	JiraDescription string
	JiraURL         string
	TimeSpentSecs   int
	ParentMRURL     string
	ParentMRTitle   string
}

// Description genera la plantilla estándar de MR. Mantiene el formato del
// git-jira-tracker original para preservar la convención del equipo.
func Description(in DescriptionInput) string {
	what := strings.TrimSpace(in.JiraDescription)
	if what == "" {
		what = "_Sin descripción en Jira_"
	}
	related := "_No vinculada_"
	if in.JiraURL != "" {
		related = fmt.Sprintf("[%s](%s)", in.JiraURL, in.JiraURL)
	}
	parent := "_No aplica — rama sale de la rama principal_"
	if in.ParentMRURL != "" {
		if in.ParentMRTitle != "" {
			parent = fmt.Sprintf("[%s](%s)", in.ParentMRTitle, in.ParentMRURL)
		} else {
			parent = fmt.Sprintf("[Ver MR padre](%s)", in.ParentMRURL)
		}
	}
	return strings.TrimSpace(fmt.Sprintf(`## ¿Qué hace esta MR?
%s

## Tarea relacionada
%s

## Tiempo invertido
%s

## MR padre (si es rama encadenada)
%s

## Checklist
- [ ] Tests añadidos o actualizados
- [ ] Documentación actualizada en Confluence si aplica
- [ ] La MR está vinculada a su tarea de Jira
- [ ] El código ha sido revisado por el autor antes de pedir review
- [ ] No hay console.log ni código de debug

## Notas para el reviewer
<!-- Dejar vacío o añadir contexto adicional -->`,
		what, related, FormatDuration(in.TimeSpentSecs), parent))
}
