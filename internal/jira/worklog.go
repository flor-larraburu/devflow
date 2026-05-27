package jira

import (
	"fmt"
	"time"
)

// AddWorklog imputa segundos a una issue. `started` debe ser hora UTC.
// Devuelve nil en éxito. Si seconds < 60 no hace nada.
func (c *Client) AddWorklog(issueKey string, seconds int, started time.Time, comment string) error {
	if seconds < 60 {
		return nil
	}
	path := fmt.Sprintf("/rest/api/3/issue/%s/worklog", issueKey)
	startedStr := started.UTC().Format("2006-01-02T15:04:05.000+0000")
	payload := map[string]any{
		"timeSpentSeconds": seconds,
		"started":          startedStr,
	}
	if comment != "" {
		payload["comment"] = textToADF(comment)
	}
	return c.doJSON("POST", path, payload, nil)
}

// textToADF empaqueta un texto plano en un documento ADF de un solo párrafo.
func textToADF(text string) map[string]any {
	return map[string]any{
		"type":    "doc",
		"version": 1,
		"content": []any{
			map[string]any{
				"type": "paragraph",
				"content": []any{
					map[string]any{"type": "text", "text": text},
				},
			},
		},
	}
}
