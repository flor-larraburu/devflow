package jira

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type recorded struct {
	Method        string
	Path          string
	Body          string
	Authorization string
}

func newTestServer(t *testing.T, handler func(http.ResponseWriter, *http.Request, *recorded)) (*Client, *recorded) {
	t.Helper()
	rec := &recorded{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		rec.Method = r.Method
		rec.Path = r.URL.Path
		rec.Body = string(body)
		rec.Authorization = r.Header.Get("Authorization")
		handler(w, r, rec)
	}))
	t.Cleanup(srv.Close)
	c := New(srv.URL, "test@example.com", "tkn")
	return c, rec
}

func TestBasicAuth(t *testing.T) {
	c, rec := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"accountId":"a","displayName":"Me"}`))
	})
	u, err := c.Myself()
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName != "Me" {
		t.Errorf("DisplayName: %q", u.DisplayName)
	}
	if !strings.HasPrefix(rec.Authorization, "Basic ") {
		t.Errorf("Authorization header: %q", rec.Authorization)
	}
}

func TestHTTPErrorMessage(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"errorMessages":["Issue does not exist"],"errors":{}}`))
	})
	_, err := c.GetIssue("FOO-1")
	var he *HTTPError
	if !errors.As(err, &he) {
		t.Fatalf("expected *HTTPError, got %T: %v", err, err)
	}
	if he.StatusCode != 404 {
		t.Errorf("status: %d", he.StatusCode)
	}
	if msg := he.Message(); !strings.Contains(msg, "Issue does not exist") {
		t.Errorf("Message: %q", msg)
	}
}

func TestGetIssueADF(t *testing.T) {
	body := `{
      "fields": {
        "summary": "Login OAuth",
        "status": {"name": "In Progress"},
        "description": {
          "type": "doc", "version": 1,
          "content": [
            {"type":"paragraph","content":[{"type":"text","text":"Hola mundo"}]},
            {"type":"heading","content":[{"type":"text","text":"Sub"}]},
            {"type":"bulletList","content":[
              {"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"uno"}]}]},
              {"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"dos"}]}]}
            ]}
          ]
        }
      }
    }`
	c, rec := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		_, _ = w.Write([]byte(body))
	})
	issue, err := c.GetIssue("QMS-123")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Path != "/rest/api/3/issue/QMS-123" {
		t.Errorf("path: %s", rec.Path)
	}
	if issue.Summary != "Login OAuth" {
		t.Errorf("summary: %q", issue.Summary)
	}
	if !strings.HasSuffix(issue.URL, "/browse/QMS-123") {
		t.Errorf("url: %q", issue.URL)
	}
	want := "Hola mundo\n\n### Sub\n- uno\n- dos"
	if issue.Description != want {
		t.Errorf("description:\nGOT:\n%q\nWANT:\n%q", issue.Description, want)
	}
}

func TestGetIssueStringDescription(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		_, _ = w.Write([]byte(`{"fields":{"summary":"S","status":{"name":"X"},"description":"texto plano"}}`))
	})
	issue, err := c.GetIssue("A-1")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Description != "texto plano" {
		t.Errorf("description: %q", issue.Description)
	}
}

func TestAddWorklogSkipsShort(t *testing.T) {
	called := false
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		called = true
	})
	if err := c.AddWorklog("X-1", 30, time.Now(), "x"); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Errorf("AddWorklog should skip when seconds < 60")
	}
}

func TestAddWorklogPayload(t *testing.T) {
	c, rec := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{}`))
	})
	started := time.Date(2025, 1, 2, 9, 30, 0, 0, time.UTC)
	if err := c.AddWorklog("QMS-1", 3600, started, "hola"); err != nil {
		t.Fatal(err)
	}
	if rec.Method != "POST" || rec.Path != "/rest/api/3/issue/QMS-1/worklog" {
		t.Errorf("call: %s %s", rec.Method, rec.Path)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(rec.Body), &got); err != nil {
		t.Fatal(err)
	}
	if int(got["timeSpentSeconds"].(float64)) != 3600 {
		t.Errorf("timeSpentSeconds: %v", got["timeSpentSeconds"])
	}
	if got["started"] != "2025-01-02T09:30:00.000+0000" {
		t.Errorf("started: %v", got["started"])
	}
	comment, ok := got["comment"].(map[string]any)
	if !ok || comment["type"] != "doc" {
		t.Errorf("comment not ADF: %v", got["comment"])
	}
}

func TestTransitionMatches(t *testing.T) {
	calls := 0
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request, rec *recorded) {
		calls++
		if r.Method == "GET" {
			_, _ = w.Write([]byte(`{"transitions":[
                {"id":"11","name":"Start","to":{"name":"En progreso"}},
                {"id":"21","name":"Review","to":{"name":"En revisión"}}
            ]}`))
			return
		}
		// POST
		if !strings.Contains(rec.Body, `"id":"21"`) {
			t.Errorf("POST body did not pick id 21: %s", rec.Body)
		}
		w.WriteHeader(204)
	})
	if err := c.Transition("X-1", "en revisión"); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if calls != 2 {
		t.Errorf("expected GET+POST, got %d calls", calls)
	}
}

func TestTransitionPartialFallback(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request, rec *recorded) {
		if r.Method == "GET" {
			_, _ = w.Write([]byte(`{"transitions":[
                {"id":"31","name":"Done","to":{"name":"Hecho final"}}
            ]}`))
			return
		}
		if !strings.Contains(rec.Body, `"id":"31"`) {
			t.Errorf("did not pick id 31: %s", rec.Body)
		}
		w.WriteHeader(204)
	})
	if err := c.Transition("X-1", "Hecho"); err != nil {
		t.Fatalf("Transition: %v", err)
	}
}

func TestTransitionNoMatch(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request, _ *recorded) {
		_, _ = w.Write([]byte(`{"transitions":[{"id":"1","name":"a","to":{"name":"Alpha"}}]}`))
	})
	err := c.Transition("X-1", "Omega")
	var nm *ErrNoMatchingTransition
	if !errors.As(err, &nm) {
		t.Fatalf("expected ErrNoMatchingTransition, got %v", err)
	}
	if len(nm.Available) != 1 || nm.Available[0] != "Alpha" {
		t.Errorf("Available: %v", nm.Available)
	}
}

func TestADFToTextNilAndUnknown(t *testing.T) {
	if ADFToText(nil) != "" {
		t.Error("nil should be empty")
	}
	if ADFToText(123) != "" {
		t.Error("non-string non-map should be empty")
	}
	if ADFToText("hola") != "hola" {
		t.Error("string passthrough")
	}
}
