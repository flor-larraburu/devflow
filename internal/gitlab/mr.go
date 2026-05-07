package gitlab

import (
	"fmt"
	"net/url"
)

type MR struct {
	IID          int    `json:"iid"`
	WebURL       string `json:"web_url"`
	Title        string `json:"title"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	State        string `json:"state"`
}

func projectSegment(projectPath string) string {
	return url.PathEscape(projectPath)
}

// FindOpenMR devuelve la primera MR abierta que vaya de source a target, o nil si no hay.
func (c *Client) FindOpenMR(projectPath, source, target string) (*MR, error) {
	q := url.Values{}
	q.Set("state", "opened")
	q.Set("source_branch", source)
	q.Set("target_branch", target)
	path := fmt.Sprintf("/api/v4/projects/%s/merge_requests?%s", projectSegment(projectPath), q.Encode())
	var mrs []MR
	if err := c.doJSON("GET", path, nil, &mrs); err != nil {
		return nil, err
	}
	if len(mrs) == 0 {
		return nil, nil
	}
	return &mrs[0], nil
}

func (c *Client) CreateMR(projectPath, source, target, title, description string) (*MR, error) {
	path := fmt.Sprintf("/api/v4/projects/%s/merge_requests", projectSegment(projectPath))
	body := map[string]string{
		"source_branch": source,
		"target_branch": target,
		"title":         title,
	}
	if description != "" {
		body["description"] = description
	}
	var mr MR
	if err := c.doJSON("POST", path, body, &mr); err != nil {
		return nil, err
	}
	return &mr, nil
}
