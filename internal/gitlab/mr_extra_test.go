package gitlab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStripDraftPrefix(t *testing.T) {
	cases := map[string]string{
		"Draft: foo":      "foo",
		"DRAFT: foo":      "foo",
		"wip: bar":        "bar",
		"plain title":     "plain title",
		"Draft:no space":  "Draft:no space",
	}
	for in, want := range cases {
		if got := stripDraftPrefix(in); got != want {
			t.Errorf("stripDraftPrefix(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestListOpenMRsPaginated(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		page := r.URL.Query().Get("page")
		w.Header().Set("Content-Type", "application/json")
		if page == "1" {
			arr := make([]MRSummary, 100)
			for i := range arr {
				arr[i] = MRSummary{IID: i + 1, Title: fmt.Sprintf("mr %d", i+1)}
			}
			_ = json.NewEncoder(w).Encode(arr)
			return
		}
		_ = json.NewEncoder(w).Encode([]MRSummary{{IID: 101, Title: "last"}})
	}))
	defer srv.Close()
	c := New(srv.URL, "tkn")
	mrs, err := c.ListOpenMRs("g/r")
	if err != nil {
		t.Fatal(err)
	}
	if len(mrs) != 101 || hits != 2 {
		t.Errorf("len=%d hits=%d", len(mrs), hits)
	}
}

func TestPrimaryReviewer(t *testing.T) {
	m := MRSummary{Reviewers: []Author{{Username: "alice"}}, Assignee: &Author{Username: "bob"}}
	if m.PrimaryReviewer() != "alice" {
		t.Errorf("should prefer reviewer")
	}
	m = MRSummary{Assignee: &Author{Username: "bob"}}
	if m.PrimaryReviewer() != "bob" {
		t.Errorf("fallback assignee")
	}
	m = MRSummary{}
	if m.PrimaryReviewer() != "" {
		t.Errorf("empty when none")
	}
}

func TestLastActivity(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		notes := []MRNote{
			{CreatedAt: time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)},
			{CreatedAt: time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)},
			{CreatedAt: time.Date(2025, 1, 2, 8, 0, 0, 0, time.UTC)},
		}
		_ = json.NewEncoder(w).Encode(notes)
	}))
	defer srv.Close()
	c := New(srv.URL, "t")
	last, err := c.LastActivity("g/r", 5)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	if !last.Equal(want) {
		t.Errorf("last=%v want %v", last, want)
	}
}

func TestUpdateMRAndSetReady(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			_ = json.NewEncoder(w).Encode(MR{IID: 7, Title: "Draft: [X-1] foo", WebURL: "u"})
		case "PUT":
			body := map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if title, _ := body["title"].(string); title != "[X-1] foo" {
				t.Errorf("PUT title=%q", title)
			}
			_ = json.NewEncoder(w).Encode(MR{IID: 7, Title: "[X-1] foo", WebURL: "u"})
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "t")
	mr, err := c.SetReady("g/r", 7)
	if err != nil {
		t.Fatal(err)
	}
	if mr.Title != "[X-1] foo" {
		t.Errorf("title %q", mr.Title)
	}
}

func TestSetReadyNoop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("should not PUT, got %s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(MR{IID: 7, Title: "[X-1] foo", WebURL: "u"})
	}))
	defer srv.Close()
	c := New(srv.URL, "t")
	mr, err := c.SetReady("g/r", 7)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(mr.Title, "[X-1]") {
		t.Errorf("title: %q", mr.Title)
	}
}
