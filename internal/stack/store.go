// Package stack mantiene un registro local de ramas encadenadas (stacked MRs)
// y su MR asociada en GitLab. Se persiste en <DataDir>/stack.json.
package stack

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Entry struct {
	Parent string `json:"parent,omitempty"`
	MRIID  int    `json:"mr_iid,omitempty"`
	MRURL  string `json:"mr_url,omitempty"`
}

// Store carga/guarda <Dir>/stack.json. El JSON se indexa por path de repo
// para que distintos checkouts del mismo proyecto no se pisen.
type Store struct {
	Dir string
}

func NewStore(dir string) *Store { return &Store{Dir: dir} }

func (s *Store) path() string { return filepath.Join(s.Dir, "stack.json") }

type fileShape map[string]map[string]Entry

func (s *Store) load() fileShape {
	data, err := os.ReadFile(s.path())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fileShape{}
		}
		return fileShape{}
	}
	var f fileShape
	if err := json.Unmarshal(data, &f); err != nil {
		return fileShape{}
	}
	if f == nil {
		return fileShape{}
	}
	return f
}

func (s *Store) save(f fileShape) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(), data, 0o644)
}

// Register registra una rama con su padre (o "" si es raíz) y opcionalmente
// info de su MR.
func (s *Store) Register(repo, branch, parent string, mrIID int, mrURL string) error {
	f := s.load()
	if _, ok := f[repo]; !ok {
		f[repo] = map[string]Entry{}
	}
	f[repo][branch] = Entry{Parent: parent, MRIID: mrIID, MRURL: mrURL}
	return s.save(f)
}

// UpdateMR actualiza la info de MR de una rama ya registrada.
func (s *Store) UpdateMR(repo, branch string, mrIID int, mrURL string) error {
	f := s.load()
	e, ok := f[repo][branch]
	if !ok {
		return nil
	}
	e.MRIID = mrIID
	e.MRURL = mrURL
	f[repo][branch] = e
	return s.save(f)
}

// SetParent cambia el padre de una rama (usado en stack update tras un merge).
func (s *Store) SetParent(repo, branch, parent string) error {
	f := s.load()
	e, ok := f[repo][branch]
	if !ok {
		return nil
	}
	e.Parent = parent
	f[repo][branch] = e
	return s.save(f)
}

func (s *Store) Get(repo, branch string) (Entry, bool) {
	f := s.load()
	e, ok := f[repo][branch]
	return e, ok
}

func (s *Store) Parent(repo, branch string) string {
	e, _ := s.Get(repo, branch)
	return e.Parent
}

// Children devuelve las ramas hijas directas de `branch` en el repo.
func (s *Store) Children(repo, branch string) []string {
	f := s.load()
	var out []string
	for b, e := range f[repo] {
		if e.Parent == branch {
			out = append(out, b)
		}
	}
	return out
}

// All devuelve todas las ramas registradas en el repo.
func (s *Store) All(repo string) map[string]Entry {
	f := s.load()
	out := map[string]Entry{}
	for k, v := range f[repo] {
		out[k] = v
	}
	return out
}
