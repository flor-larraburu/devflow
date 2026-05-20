package gitlab

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type MR struct {
	IID                 int    `json:"iid"`
	WebURL              string `json:"web_url"`
	Title               string `json:"title"`
	SourceBranch        string `json:"source_branch"`
	TargetBranch        string `json:"target_branch"`
	State               string `json:"state"`
	MergeStatus         string `json:"merge_status"`
	DetailedMergeStatus string `json:"detailed_merge_status"`
	HasConflicts        bool   `json:"has_conflicts"`
}

// ErrMRConflicts indica que la MR no se puede mergear porque tiene conflictos.
var ErrMRConflicts = errors.New("la MR tiene conflictos")

// ErrMRNotMergeable indica que la MR no es mergeable por algún motivo
// distinto a conflictos (draft, pipeline, aprobaciones, etc.).
type ErrMRNotMergeable struct {
	Status string
}

func (e *ErrMRNotMergeable) Error() string {
	return fmt.Sprintf("la MR no es mergeable: %s", e.Status)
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

// GetMR devuelve el estado actual de la MR.
func (c *Client) GetMR(projectPath string, iid int) (*MR, error) {
	path := fmt.Sprintf("/api/v4/projects/%s/merge_requests/%d", projectSegment(projectPath), iid)
	var mr MR
	if err := c.doJSON("GET", path, nil, &mr); err != nil {
		return nil, err
	}
	return &mr, nil
}

// WaitForMergeable hace polling al estado de la MR hasta que GitLab haya
// terminado de calcular la mergeabilidad. Devuelve la MR si es mergeable,
// ErrMRConflicts si hay conflictos, *ErrMRNotMergeable si está bloqueada por
// otro motivo, o un error si se agota el timeout o falla la llamada.
func (c *Client) WaitForMergeable(projectPath string, iid int, attempts int, interval time.Duration) (*MR, error) {
	if attempts < 1 {
		attempts = 1
	}
	var last *MR
	for i := 0; i < attempts; i++ {
		mr, err := c.GetMR(projectPath, iid)
		if err != nil {
			return nil, err
		}
		last = mr
		switch classifyMergeStatus(mr) {
		case mergeStatusReady:
			return mr, nil
		case mergeStatusConflicts:
			return mr, ErrMRConflicts
		case mergeStatusBlocked:
			return mr, &ErrMRNotMergeable{Status: mergeStatusLabel(mr)}
		case mergeStatusChecking:
			// seguir esperando
		}
		if i < attempts-1 {
			time.Sleep(interval)
		}
	}
	status := "desconocido"
	if last != nil {
		status = mergeStatusLabel(last)
	}
	return last, fmt.Errorf("timeout esperando a que GitLab calcule la mergeabilidad (último estado: %s)", status)
}

type mergeClassification int

const (
	mergeStatusChecking mergeClassification = iota
	mergeStatusReady
	mergeStatusConflicts
	mergeStatusBlocked
)

func mergeStatusLabel(mr *MR) string {
	if mr.DetailedMergeStatus != "" {
		return mr.DetailedMergeStatus
	}
	if mr.MergeStatus != "" {
		return mr.MergeStatus
	}
	return "desconocido"
}

func classifyMergeStatus(mr *MR) mergeClassification {
	if mr.HasConflicts {
		return mergeStatusConflicts
	}
	if s := mr.DetailedMergeStatus; s != "" {
		switch s {
		case "mergeable":
			return mergeStatusReady
		case "checking", "unchecked", "preparing":
			return mergeStatusChecking
		case "conflict", "broken_status":
			return mergeStatusConflicts
		default:
			return mergeStatusBlocked
		}
	}
	switch mr.MergeStatus {
	case "can_be_merged":
		return mergeStatusReady
	case "checking", "unchecked", "cannot_be_merged_recheck", "preparing":
		return mergeStatusChecking
	case "cannot_be_merged":
		return mergeStatusConflicts
	default:
		return mergeStatusChecking
	}
}

// MergeOptions controla parámetros opcionales del merge.
type MergeOptions struct {
	// RemoveSourceBranch controla el parámetro should_remove_source_branch.
	// nil = no enviar (usa el default del MR / GitLab); &true / &false fuerza el valor.
	RemoveSourceBranch *bool
}

// MergeMR intenta mergear la MR. Devuelve ErrMRConflicts si GitLab responde
// que no se puede mergear por conflictos (405/406/409).
func (c *Client) MergeMR(projectPath string, iid int, opts MergeOptions) (*MR, error) {
	path := fmt.Sprintf("/api/v4/projects/%s/merge_requests/%d/merge", projectSegment(projectPath), iid)
	body := map[string]any{}
	if opts.RemoveSourceBranch != nil {
		body["should_remove_source_branch"] = *opts.RemoveSourceBranch
	}
	var mr MR
	if err := c.doJSON("PUT", path, body, &mr); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "-> 405") || strings.Contains(msg, "-> 406") || strings.Contains(msg, "-> 409") {
			return nil, ErrMRConflicts
		}
		return nil, err
	}
	return &mr, nil
}
