package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	// Para macOS, os.UserConfigDir usa $HOME/Library/Application Support si HOME está set.
	t.Setenv("HOME", dir)
	p, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMinimal(t *testing.T) {
	writeConfig(t, `
gitlab:
  host: https://gitlab.example.com/
  token: glpat-abc
`)
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Gitlab.Host != "https://gitlab.example.com" {
		t.Errorf("host trim: %q", c.Gitlab.Host)
	}
	if c.Defaults.Remote != "origin" {
		t.Errorf("default remote: %q", c.Defaults.Remote)
	}
	if c.Defaults.TargetBranch != "develop" {
		t.Errorf("default target: %q", c.Defaults.TargetBranch)
	}
	if c.Defaults.BranchPattern != DefaultBranchPattern {
		t.Errorf("default branch pattern: %q", c.Defaults.BranchPattern)
	}
	if c.Tracker.MinTrackMinutes != 2 || c.Tracker.IdleThresholdMinutes != 60 {
		t.Errorf("tracker defaults: %+v", c.Tracker)
	}
	if c.Stale.Hours != 48 {
		t.Errorf("stale default: %v", c.Stale.Hours)
	}
	if c.Jira.Enabled() {
		t.Errorf("Jira should be disabled when not configured")
	}
}

func TestLoadFull(t *testing.T) {
	writeConfig(t, `
gitlab:
  host: https://gitlab.example.com
  token: glpat-abc
jira:
  url: https://x.atlassian.net/
  user: test@example.com
  token: jt
  statuses:
    in_progress: "In Progress"
    in_review: "In Review"
    in_review_draft: "Draft"
    done: "Done"
defaults:
  remote: upstream
  target_branch: main
  branch_pattern: '^foo/([A-Z]+-\d+).*$'
tracker:
  min_track_minutes: 5
  idle_threshold_minutes: 90
stale:
  hours: 24
  notify_channel: "https://hooks.slack.com/x"
`)
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !c.Jira.Enabled() {
		t.Fatal("Jira should be enabled")
	}
	if c.Jira.URL != "https://x.atlassian.net" {
		t.Errorf("jira url trim: %q", c.Jira.URL)
	}
	if c.Jira.Statuses.InReview != "In Review" {
		t.Errorf("jira statuses: %+v", c.Jira.Statuses)
	}
	if c.Defaults.Remote != "upstream" || c.Defaults.TargetBranch != "main" {
		t.Errorf("defaults override: %+v", c.Defaults)
	}
	if c.Tracker.MinTrackMinutes != 5 || c.Tracker.IdleThresholdMinutes != 90 {
		t.Errorf("tracker override: %+v", c.Tracker)
	}
	if c.Stale.Hours != 24 || c.Stale.NotifyChannel == "" {
		t.Errorf("stale override: %+v", c.Stale)
	}
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "no se encontró la configuración") {
		t.Fatalf("expected not-found error, got: %v", err)
	}
}

func TestLoadMissingFields(t *testing.T) {
	writeConfig(t, `gitlab:
  host: ""
  token: glpat`)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "gitlab.host") {
		t.Fatalf("expected gitlab.host error, got: %v", err)
	}
}

func TestDataDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	d, err := DataDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(d, filepath.Join("devflow", "data")) {
		t.Errorf("DataDir: %q", d)
	}
}
