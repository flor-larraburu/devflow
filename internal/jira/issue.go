package jira

import "fmt"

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
