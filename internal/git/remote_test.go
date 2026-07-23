package git

import "testing"

func TestParseRemote(t *testing.T) {
	cases := []struct {
		in       string
		host     string
		path     string
		wantErr  bool
	}{
		{"git@gitlab.example.com:grupo/repo.git", "gitlab.example.com", "grupo/repo", false},
		{"git@gitlab.example.com:grupo/sub/repo.git", "gitlab.example.com", "grupo/sub/repo", false},
		{"https://gitlab.example.com/grupo/repo.git", "gitlab.example.com", "grupo/repo", false},
		{"https://gitlab.example.com/grupo/sub/repo", "gitlab.example.com", "grupo/sub/repo", false},
		{"ssh://git@gitlab.example.com:2222/grupo/repo.git", "gitlab.example.com:2222", "grupo/repo", false},
		{"", "", "", true},
		{"not-a-url", "", "", true},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			h, p, err := ParseRemote(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("esperaba error, got host=%q path=%q", h, p)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if h != c.host || p != c.path {
				t.Fatalf("got (%q,%q) want (%q,%q)", h, p, c.host, c.path)
			}
		})
	}
}
