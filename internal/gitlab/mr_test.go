package gitlab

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

func TestFindOpenMR_Found(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "tkn" {
			t.Fatalf("token header = %q", got)
		}
		if !strings.Contains(r.RequestURI, "/api/v4/projects/grupo%2Frepo/merge_requests") {
			t.Fatalf("request-uri = %q", r.RequestURI)
		}
		if r.URL.Query().Get("source_branch") != "feat" || r.URL.Query().Get("target_branch") != "develop" {
			t.Fatalf("query = %v", r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode([]MR{{IID: 7, WebURL: "https://x/mr/7", State: "opened"}})
	}))
	defer srv.Close()

	c := New(srv.URL, "tkn")
	mr, err := c.FindOpenMR("grupo/repo", "feat", "develop")
	if err != nil {
		t.Fatal(err)
	}
	if mr == nil || mr.IID != 7 {
		t.Fatalf("got %+v", mr)
	}
}

func TestFindOpenMR_None(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[]"))
	}))
	defer srv.Close()
	mr, err := New(srv.URL, "t").FindOpenMR("g/r", "a", "b")
	if err != nil || mr != nil {
		t.Fatalf("got mr=%v err=%v", mr, err)
	}
}

func TestCreateMR(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Fatalf("method = %s", r.Method)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["source_branch"] != "feat" || body["target_branch"] != "develop" || body["title"] != "Add login" {
			t.Fatalf("body = %v", body)
		}
		if body["description"] != "una desc\nlarga" {
			t.Fatalf("description = %q", body["description"])
		}
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(MR{IID: 42, WebURL: "https://x/mr/42", Title: "Add login"})
	}))
	defer srv.Close()
	mr, err := New(srv.URL, "t").CreateMR("g/r", "feat", "develop", "Add login", "una desc\nlarga")
	if err != nil {
		t.Fatal(err)
	}
	if mr.IID != 42 {
		t.Fatalf("got %+v", mr)
	}
}

func TestDoJSON_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"message":"bad token"}`))
	}))
	defer srv.Close()
	_, err := New(srv.URL, "t").FindOpenMR("g/r", "a", "b")
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("err = %v", err)
	}
}

func TestWaitForMergeable_Ready(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		mr := MR{IID: 7, WebURL: "https://x/mr/7", State: "opened"}
		if calls < 3 {
			mr.DetailedMergeStatus = "checking"
		} else {
			mr.DetailedMergeStatus = "mergeable"
		}
		_ = json.NewEncoder(w).Encode(mr)
	}))
	defer srv.Close()

	mr, err := New(srv.URL, "t").WaitForMergeable("g/r", 7, 5, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if mr.DetailedMergeStatus != "mergeable" {
		t.Fatalf("got %+v", mr)
	}
	if calls != 3 {
		t.Fatalf("expected 3 polls, got %d", calls)
	}
}

func TestWaitForMergeable_Conflicts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(MR{IID: 7, HasConflicts: true, DetailedMergeStatus: "conflict"})
	}))
	defer srv.Close()

	_, err := New(srv.URL, "t").WaitForMergeable("g/r", 7, 2, time.Millisecond)
	if !errors.Is(err, ErrMRConflicts) {
		t.Fatalf("expected ErrMRConflicts, got %v", err)
	}
}

func TestWaitForMergeable_Blocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(MR{IID: 7, DetailedMergeStatus: "ci_must_pass"})
	}))
	defer srv.Close()

	_, err := New(srv.URL, "t").WaitForMergeable("g/r", 7, 2, time.Millisecond)
	var blocked *ErrMRNotMergeable
	if !errors.As(err, &blocked) || blocked.Status != "ci_must_pass" {
		t.Fatalf("expected ErrMRNotMergeable{ci_must_pass}, got %v", err)
	}
}

func TestWaitForMergeable_LegacyStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(MR{IID: 7, MergeStatus: "can_be_merged"})
	}))
	defer srv.Close()

	mr, err := New(srv.URL, "t").WaitForMergeable("g/r", 7, 1, time.Millisecond)
	if err != nil || mr.MergeStatus != "can_be_merged" {
		t.Fatalf("got mr=%+v err=%v", mr, err)
	}
}

func TestMergeMR_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Fatalf("method = %s", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/merge_requests/42/merge") {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(MR{IID: 42, State: "merged", WebURL: "https://x/mr/42"})
	}))
	defer srv.Close()

	mr, err := New(srv.URL, "t").MergeMR("g/r", 42, MergeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if mr.State != "merged" {
		t.Fatalf("got %+v", mr)
	}
}

func TestMergeMR_Conflicts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(405)
		_, _ = w.Write([]byte(`{"message":"Method Not Allowed"}`))
	}))
	defer srv.Close()

	_, err := New(srv.URL, "t").MergeMR("g/r", 42, MergeOptions{})
	if !errors.Is(err, ErrMRConflicts) {
		t.Fatalf("expected ErrMRConflicts, got %v", err)
	}
}

func TestMergeMR_RemoveSourceBranchOption(t *testing.T) {
	cases := []struct {
		name    string
		opts    MergeOptions
		wantKey bool
		wantVal bool
	}{
		{"default omits key", MergeOptions{}, false, false},
		{"explicit false", MergeOptions{RemoveSourceBranch: boolPtr(false)}, true, false},
		{"explicit true", MergeOptions{RemoveSourceBranch: boolPtr(true)}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				var payload map[string]any
				_ = json.Unmarshal(body, &payload)
				got, ok := payload["should_remove_source_branch"]
				if ok != tc.wantKey {
					t.Fatalf("key present = %v, want %v (body=%s)", ok, tc.wantKey, string(body))
				}
				if tc.wantKey && got != tc.wantVal {
					t.Fatalf("should_remove_source_branch = %v, want %v", got, tc.wantVal)
				}
				_ = json.NewEncoder(w).Encode(MR{IID: 42, State: "merged"})
			}))
			defer srv.Close()

			if _, err := New(srv.URL, "t").MergeMR("g/r", 42, tc.opts); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func boolPtr(b bool) *bool { return &b }
