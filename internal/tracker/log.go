package tracker

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

// LogEntry es una entrada del time_log.json. Los campos opcionales se omiten
// cuando están vacíos para mantener compatibilidad con el formato original
// de git-jira-tracker.
type LogEntry struct {
	Type             string `json:"type"`
	JiraKey          string `json:"jira_key,omitempty"`
	Branch           string `json:"branch,omitempty"`
	Repo             string `json:"repo,omitempty"`
	Seconds          int    `json:"seconds,omitempty"`
	PartialSeconds   int    `json:"partial_seconds,omitempty"`
	DiscardedSeconds int    `json:"discarded_seconds,omitempty"`
	MinSeconds       int    `json:"min_seconds,omitempty"`
	Reason           string `json:"reason,omitempty"`
	Started          string `json:"started,omitempty"`
	LoggedAt         string `json:"logged_at,omitempty"`
}

const logCap = 50000

func (s *Store) loadLog() []LogEntry {
	data, err := os.ReadFile(s.logPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return nil
	}
	var log []LogEntry
	if err := json.Unmarshal(data, &log); err != nil {
		return nil
	}
	return log
}

func (s *Store) appendLog(e LogEntry) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	log := s.loadLog()
	e.LoggedAt = s.now().Format(time.RFC3339)
	log = append(log, e)
	if len(log) > logCap {
		log = log[len(log)-logCap:]
	}
	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.logPath(), data, 0o644)
}

// TodaySummary devuelve segundos imputables por jira_key acumulados hoy
// (incluyendo la sesión activa). Se basa en LoggedAt UTC.
func (s *Store) TodaySummary() (map[string]int, error) {
	_ = s.Ping()
	today := s.now().Format("2006-01-02")
	return s.summaryFrom(today)
}

// WeeklySummary acumula desde el lunes UTC.
func (s *Store) WeeklySummary() (map[string]int, error) {
	_ = s.Ping()
	now := s.now()
	// Lunes = 1, Domingo = 0; restamos para llegar a lunes.
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7
	}
	start := now.AddDate(0, 0, -(wd - 1)).Format("2006-01-02")
	return s.summaryFrom(start)
}

func (s *Store) summaryFrom(startDay string) (map[string]int, error) {
	out := map[string]int{}
	for _, e := range s.loadLog() {
		if e.Type != "session_end" {
			continue
		}
		if e.LoggedAt[:10] < startDay {
			continue
		}
		if e.JiraKey == "" {
			continue
		}
		out[e.JiraKey] += e.Seconds
	}
	cur, err := s.CurrentState()
	if err == nil && cur != nil {
		out[cur.JiraKey] += cur.ElapsedSeconds
	}
	return out, nil
}

// BranchTotalSeconds devuelve el tiempo total imputado a un jira_key sumando
// el histórico session_end + la sesión activa si corresponde.
func (s *Store) BranchTotalSeconds(jiraKey string) int {
	total := 0
	for _, e := range s.loadLog() {
		if e.Type == "session_end" && e.JiraKey == jiraKey {
			total += e.Seconds
		}
	}
	cur, err := s.CurrentState()
	if err == nil && cur != nil && cur.JiraKey == jiraKey {
		total += cur.ElapsedSeconds
	}
	return total
}
