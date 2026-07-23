package gitlab

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"time"
)

// MRSummary es una MR tal como la devuelve /merge_requests (lista). Incluye
// más campos que MR para soportar `devflow mrs` y `devflow stale`.
type MRSummary struct {
	IID            int       `json:"iid"`
	Title          string    `json:"title"`
	State          string    `json:"state"`
	WebURL         string    `json:"web_url"`
	SourceBranch   string    `json:"source_branch"`
	TargetBranch   string    `json:"target_branch"`
	Draft          bool      `json:"draft"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Author         *Author   `json:"author"`
	Assignee       *Author   `json:"assignee"`
	Reviewers      []Author  `json:"reviewers"`
	UserNotesCount int       `json:"user_notes_count"`
}

type Author struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}

// ListOpenMRs devuelve todas las MRs abiertas del proyecto, paginando hasta agotar.
func (c *Client) ListOpenMRs(projectPath string) ([]MRSummary, error) {
	var all []MRSummary
	page := 1
	for {
		q := url.Values{}
		q.Set("state", "opened")
		q.Set("per_page", "100")
		q.Set("page", fmt.Sprintf("%d", page))
		path := fmt.Sprintf("/api/v4/projects/%s/merge_requests?%s", projectSegment(projectPath), q.Encode())
		var batch []MRSummary
		if err := c.doJSON("GET", path, nil, &batch); err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			break
		}
		all = append(all, batch...)
		if len(batch) < 100 {
			break
		}
		page++
	}
	return all, nil
}

// PrimaryReviewer devuelve el username del primer reviewer asignado, o el
// assignee si no hay reviewers. "" si nadie está asignado.
func (m *MRSummary) PrimaryReviewer() string {
	if len(m.Reviewers) > 0 {
		return m.Reviewers[0].Username
	}
	if m.Assignee != nil {
		return m.Assignee.Username
	}
	return ""
}

// MRNote es un comentario / system note en una MR. Usamos sólo el campo de
// fecha y autor.
type MRNote struct {
	CreatedAt time.Time `json:"created_at"`
	Author    Author    `json:"author"`
	System    bool      `json:"system"`
}

// LastActivity devuelve la fecha del último evento sobre la MR. Combina el
// UpdatedAt del MR con la nota más reciente. Devuelve time.Time{} si no hay
// info.
func (c *Client) LastActivity(projectPath string, iid int) (time.Time, error) {
	q := url.Values{}
	q.Set("per_page", "100")
	q.Set("sort", "desc")
	q.Set("order_by", "updated_at")
	path := fmt.Sprintf("/api/v4/projects/%s/merge_requests/%d/notes?%s", projectSegment(projectPath), iid, q.Encode())
	var notes []MRNote
	if err := c.doJSON("GET", path, nil, &notes); err != nil {
		return time.Time{}, err
	}
	var latest time.Time
	for _, n := range notes {
		if n.CreatedAt.After(latest) {
			latest = n.CreatedAt
		}
	}
	return latest, nil
}

// UpdateMROptions agrupa los campos opcionales para PUT /merge_requests/:iid.
type UpdateMROptions struct {
	Title        *string
	TargetBranch *string
}

// UpdateMR aplica cambios a la MR. Cualquier campo nil se omite.
func (c *Client) UpdateMR(projectPath string, iid int, opts UpdateMROptions) (*MR, error) {
	path := fmt.Sprintf("/api/v4/projects/%s/merge_requests/%d", projectSegment(projectPath), iid)
	body := map[string]any{}
	if opts.Title != nil {
		body["title"] = *opts.Title
	}
	if opts.TargetBranch != nil {
		body["target_branch"] = *opts.TargetBranch
	}
	var mr MR
	if err := c.doJSON("PUT", path, body, &mr); err != nil {
		return nil, err
	}
	return &mr, nil
}

// SetReady quita el prefijo "Draft:"/"WIP:" del título de la MR. Devuelve el
// MR actualizado.
func (c *Client) SetReady(projectPath string, iid int) (*MR, error) {
	cur, err := c.GetMR(projectPath, iid)
	if err != nil {
		return nil, err
	}
	newTitle := stripDraftPrefix(cur.Title)
	if newTitle == cur.Title {
		return cur, nil
	}
	return c.UpdateMR(projectPath, iid, UpdateMROptions{Title: &newTitle})
}

// stripDraftPrefix elimina los prefijos draft/wip case-insensitive.
func stripDraftPrefix(title string) string {
	for _, p := range []string{"Draft: ", "draft: ", "DRAFT: ", "WIP: ", "wip: "} {
		if len(title) >= len(p) && title[:len(p)] == p {
			return title[len(p):]
		}
	}
	return title
}

// SortByOldestActivity ordena (mutando) por fecha de UpdatedAt ascendente,
// útil para presentar primero las más obsoletas.
func SortByOldestActivity(mrs []MRSummary) {
	sort.Slice(mrs, func(i, j int) bool {
		return mrs[i].UpdatedAt.Before(mrs[j].UpdatedAt)
	})
}

// MarshalIndentMRSummaries es un helper de debug.
func MarshalIndentMRSummaries(m []MRSummary) string {
	b, _ := json.MarshalIndent(m, "", "  ")
	return string(b)
}
