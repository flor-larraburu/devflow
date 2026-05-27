package notify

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

func TestChannel(t *testing.T) {
	cases := map[string]string{
		"":                                       "none",
		"https://hooks.slack.com/services/x":     "slack",
		"https://x.webhook.office.com/foo":       "teams",
		"https://example.com/webhook":            "webhook",
		"http://example.com/webhook":             "webhook",
		"smtp:host:25:u:p:to@x.com":              "smtp",
		"weird":                                  "unknown",
	}
	for in, want := range cases {
		if got := Channel(in); got != want {
			t.Errorf("Channel(%q)=%q want %q", in, got, want)
		}
	}
}

func TestSendSlack(t *testing.T) {
	var got map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	// Test server uses http://, detected as "webhook" → sendSlack format.
	if err := Send(srv.URL, "subj", "hola", nil); err != nil {
		t.Fatal(err)
	}
	if got["text"] != "hola" {
		t.Errorf("text: %v", got)
	}
}

func TestSendTeamsDirect(t *testing.T) {
	var got teamsCard
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	mrs := []MR{{IID: 42, Title: "foo", JiraKey: "X-1", WebURL: "https://gl/!42", Reviewer: "alice", InactiveFor: 50 * time.Hour}}
	if err := sendTeams(srv.URL, "Stale MRs", "body", mrs); err != nil {
		t.Fatal(err)
	}
	if got.Type != "MessageCard" {
		t.Errorf("type: %q", got.Type)
	}
	if len(got.Sections) != 1 || !strings.Contains(got.Sections[0].ActivityTitle, "[X-1]") {
		t.Errorf("section: %+v", got.Sections)
	}
	if got.Sections[0].Facts[1].Value != "2 días" {
		t.Errorf("inactivity fact: %+v", got.Sections[0].Facts)
	}
}

func TestSendSMTPInvalidFormat(t *testing.T) {
	err := Send("smtp:onlyone", "s", "t", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSendNone(t *testing.T) {
	if err := Send("", "s", "t", nil); !errors.Is(err, err) || !strings.Contains(err.Error(), "no configurado") {
		t.Errorf("err: %v", err)
	}
}

func TestHumanDuration(t *testing.T) {
	if humanDuration(30*time.Minute) != "30 minutos" {
		t.Error("minutes")
	}
	if humanDuration(5*time.Hour) != "5 horas" {
		t.Error("hours")
	}
	if humanDuration(72*time.Hour) != "3 días" {
		t.Error("days")
	}
}
