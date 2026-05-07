package gitlab

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
