package git

import "testing"

func TestExtractJiraKey(t *testing.T) {
	pat := `^(feature|fix|chore)/([A-Z]+-[0-9]+)-.*$`
	cases := map[string]string{
		"feature/QMS-123-login":             "QMS-123",
		"fix/AB-9-null":                     "AB-9",
		"chore/PEOIT-314-deps":              "PEOIT-314",
		"hotfix/QMS-1-x":                    "QMS-1", // fallback
		"sin-jira":                          "",
		"feature/lowercase-foo":             "",
		"random-prefix-QMS-77-end":          "QMS-77",
	}
	for branch, want := range cases {
		if got := ExtractJiraKey(branch, pat); got != want {
			t.Errorf("ExtractJiraKey(%q)=%q want %q", branch, got, want)
		}
	}
}

func TestExtractJiraKeyInvalidPattern(t *testing.T) {
	// Patrón inválido: cae al fallback de regex.
	if got := ExtractJiraKey("feature/QMS-1-x", "[invalid"); got != "QMS-1" {
		t.Errorf("got %q", got)
	}
}
