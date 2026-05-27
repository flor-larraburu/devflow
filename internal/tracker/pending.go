package tracker

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

// PendingEntry es un worklog que no se pudo imputar a Jira y queda en cola
// para reintento. El formato JSON conserva los nombres en inglés de
// git-jira-tracker para facilitar la migración manual de pending.json.
type PendingEntry struct {
	Type    string `json:"type"`    // siempre "worklog"
	Task    string `json:"task"`    // jira key
	Seconds int    `json:"seconds"`
	Started string `json:"started"` // ISO UTC
	Comment string `json:"comment,omitempty"`
	SavedAt string `json:"saved_at,omitempty"`
}

func (s *Store) LoadPending() []PendingEntry {
	data, err := os.ReadFile(s.pendingPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return nil
	}
	var p []PendingEntry
	if err := json.Unmarshal(data, &p); err != nil {
		return nil
	}
	return p
}

func (s *Store) WritePending(entries []PendingEntry) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	if entries == nil {
		entries = []PendingEntry{}
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.pendingPath(), data, 0o644)
}

func (s *Store) AppendPending(e PendingEntry) error {
	if e.SavedAt == "" {
		e.SavedAt = s.now().Format(time.RFC3339)
	}
	cur := s.LoadPending()
	cur = append(cur, e)
	return s.WritePending(cur)
}
