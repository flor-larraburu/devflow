package stack

import (
	"bytes"
	"strings"
	"testing"
)

func TestRegisterAndChildren(t *testing.T) {
	s := NewStore(t.TempDir())
	if err := s.Register("/r", "feat/A", "", 42, "https://x/!42"); err != nil {
		t.Fatal(err)
	}
	if err := s.Register("/r", "feat/B", "feat/A", 0, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Register("/r", "feat/C", "feat/A", 0, ""); err != nil {
		t.Fatal(err)
	}
	if p := s.Parent("/r", "feat/B"); p != "feat/A" {
		t.Errorf("parent: %q", p)
	}
	kids := s.Children("/r", "feat/A")
	if len(kids) != 2 {
		t.Errorf("children: %v", kids)
	}
}

func TestUpdateMRAndSetParent(t *testing.T) {
	s := NewStore(t.TempDir())
	_ = s.Register("/r", "feat/A", "", 0, "")
	if err := s.UpdateMR("/r", "feat/A", 99, "url"); err != nil {
		t.Fatal(err)
	}
	if e, _ := s.Get("/r", "feat/A"); e.MRIID != 99 || e.MRURL != "url" {
		t.Errorf("after UpdateMR: %+v", e)
	}
	_ = s.SetParent("/r", "feat/A", "develop")
	if p := s.Parent("/r", "feat/A"); p != "develop" {
		t.Errorf("after SetParent: %q", p)
	}
}

func TestTree(t *testing.T) {
	s := NewStore(t.TempDir())
	_ = s.Register("/r", "feat/A", "", 42, "")
	_ = s.Register("/r", "feat/B", "feat/A", 45, "")
	_ = s.Register("/r", "feat/C", "feat/B", 0, "")
	var buf bytes.Buffer
	Tree(&buf, "/r", s.All("/r"), func(iid int) string {
		if iid == 42 {
			return "draft"
		}
		return "opened"
	})
	out := buf.String()
	for _, want := range []string{"feat/A", "→ !42 [draft]", "feat/B", "→ !45 [opened]", "feat/C", "(sin MR)"} {
		if !strings.Contains(out, want) {
			t.Errorf("tree missing %q in:\n%s", want, out)
		}
	}
}
