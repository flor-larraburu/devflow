// Package tracker implementa el time-tracking local por rama.
//
// State se persiste en <DataDir>/state.json y representa la única sesión
// activa global (un cronómetro a la vez). El historial se acumula en
// <DataDir>/time_log.json. Los worklogs que no se pudieron imputar a Jira
// se almacenan en <DataDir>/pending.json (ver pending.go).
//
// Detección de inactividad
// ────────────────────────
// last_active_ts es el latido. Lo actualizan:
//   - git commit  → SavePartial()
//   - tracker status/log → CurrentState()
//
// Al hacer Stop(), si now - last_active_ts > idleThreshold, el tramo muerto
// se descarta.
package tracker

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Store agrupa las operaciones contra los ficheros del tracker en un
// directorio dado (normalmente config.DataDir()).
type Store struct {
	Dir string
	// Now es inyectable en tests; si es nil usa time.Now.
	Now func() time.Time
}

func NewStore(dir string) *Store {
	return &Store{Dir: dir}
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s *Store) statePath() string   { return filepath.Join(s.Dir, "state.json") }
func (s *Store) logPath() string     { return filepath.Join(s.Dir, "time_log.json") }
func (s *Store) pendingPath() string { return filepath.Join(s.Dir, "pending.json") }

// State es la sesión activa actual. Si JiraKey está vacío, no hay sesión.
type State struct {
	Branch         string  `json:"branch"`
	JiraKey        string  `json:"jira_key"`
	Repo           string  `json:"repo"`
	StartTime      string  `json:"start_time"`       // ISO UTC, inicio absoluto
	StartTS        float64 `json:"start_ts"`         // epoch, inicio del tramo no-commit
	PartialSeconds int     `json:"partial_seconds"`  // segs ya confirmados por commits
	LastActiveTS   float64 `json:"last_active_ts"`   // latido
	Paused         bool    `json:"paused"`
}

func (s *Store) loadState() (*State, error) {
	data, err := os.ReadFile(s.statePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &State{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return &State{}, nil
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return &State{}, nil // corrupto = empezar limpio
	}
	return &st, nil
}

func (s *Store) saveState(st *State) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.statePath(), data, 0o644)
}

func (s *Store) clearState() error {
	return s.saveState(&State{})
}

// Start arranca una sesión sobre branch/jiraKey/repo. Sobrescribe la anterior
// si la hubiera (el caller debió hacer Stop antes).
func (s *Store) Start(branch, jiraKey, repo string) error {
	now := s.now()
	st := &State{
		Branch:       branch,
		JiraKey:      jiraKey,
		Repo:         repo,
		StartTime:    now.Format(time.RFC3339),
		StartTS:      float64(now.Unix()),
		LastActiveTS: float64(now.Unix()),
	}
	if err := s.saveState(st); err != nil {
		return err
	}
	_ = s.appendLog(LogEntry{Type: "session_start", JiraKey: jiraKey, Branch: branch, Repo: repo})
	return nil
}

// Ping actualiza last_active_ts si hay sesión activa no pausada.
func (s *Store) Ping() error {
	st, err := s.loadState()
	if err != nil {
		return err
	}
	if st.JiraKey == "" || st.Paused {
		return nil
	}
	st.LastActiveTS = float64(s.now().Unix())
	return s.saveState(st)
}

// SavePartial es el checkpoint de un commit en el repo dado. No actúa si
// no hay sesión activa o si el commit no es del repo trackeado o si está
// pausada.
func (s *Store) SavePartial(repo string, idleThresholdSeconds int) (*State, error) {
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	if st.JiraKey == "" || st.Repo != repo || st.Paused {
		return nil, nil
	}
	now := s.now()
	nowTS := float64(now.Unix())
	elapsed := int(nowTS - st.StartTS)
	if elapsed < 0 {
		elapsed = 0
	}
	// Aplicar filtro idle igual que en Stop
	sinceActive := int(nowTS - st.LastActiveTS)
	if sinceActive > idleThresholdSeconds {
		billable := elapsed - (sinceActive - idleThresholdSeconds)
		if billable < 0 {
			billable = 0
		}
		_ = s.appendLog(LogEntry{Type: "idle_gap_discarded", JiraKey: st.JiraKey, Branch: st.Branch, Repo: repo, DiscardedSeconds: elapsed - billable})
		elapsed = billable
	}
	st.PartialSeconds += elapsed
	st.StartTS = nowTS
	st.LastActiveTS = nowTS
	if err := s.saveState(st); err != nil {
		return nil, err
	}
	_ = s.appendLog(LogEntry{Type: "partial_save", JiraKey: st.JiraKey, Branch: st.Branch, Repo: repo, PartialSeconds: st.PartialSeconds})
	return st, nil
}

// PauseResult devuelve la sesión que se acaba de pausar.
type PauseResult struct {
	JiraKey            string
	Branch             string
	Repo               string
	StartTime          string
	AccumulatedSeconds int
}

// Pause congela el cronómetro sin imputar. Devuelve nil si no hay sesión o
// ya estaba pausada.
func (s *Store) Pause() (*PauseResult, error) {
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	if st.JiraKey == "" || st.Paused {
		return nil, nil
	}
	now := s.now()
	nowTS := float64(now.Unix())
	elapsed := int(nowTS - st.StartTS)
	if elapsed < 0 {
		elapsed = 0
	}
	acc := st.PartialSeconds + elapsed
	st.PartialSeconds = acc
	st.StartTS = nowTS
	st.LastActiveTS = nowTS
	st.Paused = true
	if err := s.saveState(st); err != nil {
		return nil, err
	}
	_ = s.appendLog(LogEntry{Type: "paused", JiraKey: st.JiraKey, Branch: st.Branch, Repo: st.Repo, PartialSeconds: acc})
	return &PauseResult{
		JiraKey:            st.JiraKey,
		Branch:             st.Branch,
		Repo:               st.Repo,
		StartTime:          st.StartTime,
		AccumulatedSeconds: acc,
	}, nil
}

// ResumeResult devuelve la sesión recién reanudada.
type ResumeResult struct {
	JiraKey        string
	Branch         string
	PartialSeconds int
}

func (s *Store) Resume() (*ResumeResult, error) {
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	if st.JiraKey == "" || !st.Paused {
		return nil, nil
	}
	now := s.now()
	nowTS := float64(now.Unix())
	st.StartTS = nowTS
	st.LastActiveTS = nowTS
	st.Paused = false
	if err := s.saveState(st); err != nil {
		return nil, err
	}
	_ = s.appendLog(LogEntry{Type: "resumed", JiraKey: st.JiraKey, Branch: st.Branch})
	return &ResumeResult{JiraKey: st.JiraKey, Branch: st.Branch, PartialSeconds: st.PartialSeconds}, nil
}

// StopResult es la sesión cerrada con tiempo facturable ya calculado.
type StopResult struct {
	JiraKey   string
	Branch    string
	Repo      string
	Started   time.Time
	Seconds   int
	Discarded int  // segundos descartados por idle gap
	Skipped   bool // true si Seconds < minSeconds (no se imputa)
}

// Stop cierra la sesión activa aplicando detección de inactividad si no
// estaba pausada. Si elapsed < minSeconds devuelve Skipped=true y Seconds=elapsed.
// Si no hay sesión devuelve nil, nil.
func (s *Store) Stop(minSeconds, idleThresholdSeconds int) (*StopResult, error) {
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	if st.JiraKey == "" {
		return nil, nil
	}
	var elapsed, discarded int
	if st.Paused {
		elapsed = st.PartialSeconds
	} else {
		nowTS := float64(s.now().Unix())
		uncommitted := int(nowTS - st.StartTS)
		if uncommitted < 0 {
			uncommitted = 0
		}
		sinceActive := int(nowTS - st.LastActiveTS)
		if sinceActive > idleThresholdSeconds {
			billable := uncommitted - (sinceActive - idleThresholdSeconds)
			if billable < 0 {
				billable = 0
			}
			discarded = uncommitted - billable
			uncommitted = billable
		}
		elapsed = st.PartialSeconds + uncommitted
	}

	started, _ := time.Parse(time.RFC3339, st.StartTime)
	if started.IsZero() {
		started = s.now()
	}
	result := &StopResult{
		JiraKey:   st.JiraKey,
		Branch:    st.Branch,
		Repo:      st.Repo,
		Started:   started,
		Seconds:   elapsed,
		Discarded: discarded,
	}
	if err := s.clearState(); err != nil {
		return nil, err
	}
	if discarded > 0 {
		_ = s.appendLog(LogEntry{Type: "idle_gap_discarded", JiraKey: result.JiraKey, Branch: result.Branch, Repo: result.Repo, DiscardedSeconds: discarded})
	}
	if elapsed < minSeconds {
		result.Skipped = true
		_ = s.appendLog(LogEntry{Type: "ignored", Reason: "below_minimum", JiraKey: result.JiraKey, Branch: result.Branch, Repo: result.Repo, Seconds: elapsed, MinSeconds: minSeconds})
		return result, nil
	}
	_ = s.appendLog(LogEntry{Type: "session_end", JiraKey: result.JiraKey, Branch: result.Branch, Repo: result.Repo, Seconds: elapsed, Started: st.StartTime})
	return result, nil
}

// CurrentView es lo que muestra `devflow status` sin mutar nada (excepto el
// latido, que sí se actualiza).
type CurrentView struct {
	JiraKey        string
	Branch         string
	Repo           string
	StartTime      string
	ElapsedSeconds int
	Paused         bool
}

// CurrentState llama a Ping internamente y devuelve la vista. Devuelve nil
// si no hay sesión activa.
func (s *Store) CurrentState() (*CurrentView, error) {
	_ = s.Ping()
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	if st.JiraKey == "" {
		return nil, nil
	}
	var elapsed int
	if st.Paused {
		elapsed = st.PartialSeconds
	} else {
		elapsed = st.PartialSeconds + int(float64(s.now().Unix())-st.StartTS)
	}
	return &CurrentView{
		JiraKey:        st.JiraKey,
		Branch:         st.Branch,
		Repo:           st.Repo,
		StartTime:      st.StartTime,
		ElapsedSeconds: elapsed,
		Paused:         st.Paused,
	}, nil
}
