package jira

import (
	"fmt"
	"strings"
)

type Issue struct {
	Key         string
	Summary     string
	Description string
	Status      string
	URL         string
}

type rawIssue struct {
	Fields struct {
		Summary     string `json:"summary"`
		Description any    `json:"description"`
		Status      struct {
			Name string `json:"name"`
		} `json:"status"`
	} `json:"fields"`
}

func (c *Client) GetIssue(key string) (*Issue, error) {
	path := fmt.Sprintf("/rest/api/3/issue/%s", key)
	var r rawIssue
	if err := c.doJSON("GET", path, nil, &r); err != nil {
		return nil, err
	}
	return &Issue{
		Key:         key,
		Summary:     r.Fields.Summary,
		Description: ADFToText(r.Fields.Description),
		Status:      r.Fields.Status.Name,
		URL:         fmt.Sprintf("%s/browse/%s", c.BaseURL, key),
	}, nil
}

// CreateIssueInput son los parámetros para crear un issue.
type CreateIssueInput struct {
	Project          string // clave del proyecto, p. ej. "PEOIT"
	IssueType        string // "Story", "Task", "Bug"…
	Summary          string
	Description      string // texto plano; se convierte a ADF
	StoryPoints      int    // 0 = no establecer
	StoryPointsField string // nombre del customfield, p. ej. "customfield_10016"
	TeamID           string // ARI del equipo: /people/team/UUID
	TeamField        string // customfield del campo equipo, p. ej. "customfield_10001"
}

// CreateIssue crea un nuevo issue y devuelve su key (p. ej. "PEOIT-567").
func (c *Client) CreateIssue(in CreateIssueInput) (string, error) {
	fields := map[string]any{
		"project":   map[string]string{"key": in.Project},
		"issuetype": map[string]string{"name": in.IssueType},
		"summary":   in.Summary,
	}
	if in.Description != "" {
		fields["description"] = TextToADF(in.Description)
	}
	if in.StoryPoints > 0 && in.StoryPointsField != "" {
		fields[in.StoryPointsField] = in.StoryPoints
	}
	if in.TeamID != "" && in.TeamField != "" {
		// El campo Team de Jira Cloud espera el UUID directamente como string
		teamID := strings.TrimPrefix(in.TeamID, "/people/team/")
		fields[in.TeamField] = teamID
	}

	body := map[string]any{"fields": fields}
	var resp struct {
		Key string `json:"key"`
	}
	if err := c.doJSON("POST", "/rest/api/3/issue", body, &resp); err != nil {
		return "", err
	}
	return resp.Key, nil
}

// DetectTeamField devuelve el customfield del campo "Team" en el proyecto.
func (c *Client) DetectTeamField(project string) string {
	var meta struct {
		Projects []struct {
			IssueTypes []struct {
				Fields map[string]struct {
					Name   string `json:"name"`
					Schema struct {
						Custom string `json:"custom"`
					} `json:"schema"`
				} `json:"fields"`
			} `json:"issuetypes"`
		} `json:"projects"`
	}
	path := fmt.Sprintf("/rest/api/3/issue/createmeta?projectKeys=%s&expand=projects.issuetypes.fields", project)
	if err := c.doJSON("GET", path, nil, &meta); err != nil {
		return ""
	}
	for _, p := range meta.Projects {
		for _, it := range p.IssueTypes {
			for key, f := range it.Fields {
				name := strings.ToLower(f.Name)
				if name == "team" || name == "equipo" || strings.Contains(f.Schema.Custom, "team") {
					return key
				}
			}
		}
	}
	return ""
}
// buscando entre los fields de creación del proyecto. Devuelve "" si no
// lo encuentra.
func (c *Client) DetectStoryPointsField(project string) string {
	var meta struct {
		Projects []struct {
			IssueTypes []struct {
				Fields map[string]struct {
					Name string `json:"name"`
				} `json:"fields"`
			} `json:"issuetypes"`
		} `json:"projects"`
	}
	path := fmt.Sprintf("/rest/api/3/issue/createmeta?projectKeys=%s&expand=projects.issuetypes.fields", project)
	if err := c.doJSON("GET", path, nil, &meta); err != nil {
		return ""
	}
	for _, p := range meta.Projects {
		for _, it := range p.IssueTypes {
			for key, f := range it.Fields {
				if f.Name == "Story Points" || f.Name == "Story points" {
					return key
				}
			}
		}
	}
	return ""
}

