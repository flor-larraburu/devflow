package jira

import (
	"strconv"
	"strings"
)

// TextToADF convierte texto plano en un documento ADF mínimo (párrafos
// separados por líneas en blanco) para enviarlo a la API de Jira.
func TextToADF(text string) map[string]any {
	paragraphs := strings.Split(strings.TrimSpace(text), "\n\n")
	content := make([]any, 0, len(paragraphs))
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		content = append(content, map[string]any{
			"type": "paragraph",
			"content": []any{
				map[string]any{"type": "text", "text": p},
			},
		})
	}
	return map[string]any{
		"type":    "doc",
		"version": 1,
		"content": content,
	}
}

// ADFToText convierte el campo "description" de Jira (Atlassian Document
// Format) en texto plano. Soporta paragraph, bulletList, orderedList,
// heading y codeBlock. Si el valor es ya un string, se devuelve tal cual.
// Cualquier otro input devuelve "".
func ADFToText(desc any) string {
	if desc == nil {
		return ""
	}
	if s, ok := desc.(string); ok {
		return s
	}
	doc, ok := desc.(map[string]any)
	if !ok {
		return ""
	}
	content, _ := doc["content"].([]any)
	var lines []string
	for _, raw := range content {
		block, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		switch block["type"] {
		case "paragraph":
			if t := inlineText(block); t != "" {
				lines = append(lines, t)
			}
		case "heading":
			if t := inlineText(block); t != "" {
				lines = append(lines, "\n### "+t)
			}
		case "bulletList", "orderedList":
			ordered := block["type"] == "orderedList"
			items, _ := block["content"].([]any)
			for i, ri := range items {
				item, ok := ri.(map[string]any)
				if !ok {
					continue
				}
				paras, _ := item["content"].([]any)
				for _, rp := range paras {
					p, ok := rp.(map[string]any)
					if !ok {
						continue
					}
					t := inlineText(p)
					if t == "" {
						continue
					}
					if ordered {
						lines = append(lines, strconv.Itoa(i+1)+". "+t)
					} else {
						lines = append(lines, "- "+t)
					}
				}
			}
		case "codeBlock":
			if t := inlineText(block); t != "" {
				lines = append(lines, t)
			}
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func inlineText(block map[string]any) string {
	content, _ := block["content"].([]any)
	var b strings.Builder
	for _, raw := range content {
		node, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		switch node["type"] {
		case "text":
			if t, ok := node["text"].(string); ok {
				b.WriteString(t)
			}
		case "hardBreak":
			b.WriteString("\n")
		}
	}
	return b.String()
}
