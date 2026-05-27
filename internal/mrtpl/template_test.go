package mrtpl

import (
	"strings"
	"testing"
)

func TestFormatDuration(t *testing.T) {
	cases := map[int]string{
		0:    "No registrado",
		-5:   "No registrado",
		30:   "< 1m",
		60:   "1m",
		3600: "1h",
		3660: "1h 1m",
		5400: "1h 30m",
	}
	for in, want := range cases {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%d) = %q want %q", in, got, want)
		}
	}
}

func TestTitle(t *testing.T) {
	if Title("X-1", "foo", true) != "Draft: [X-1] foo" {
		t.Errorf("draft title")
	}
	if Title("X-1", "foo", false) != "[X-1] foo" {
		t.Errorf("ready title")
	}
}

func TestDescription(t *testing.T) {
	d := Description(DescriptionInput{
		JiraSummary:     "Login",
		JiraDescription: "Implementar OAuth",
		JiraURL:         "https://x/browse/QMS-1",
		TimeSpentSecs:   3600,
		ParentMRURL:     "https://x/!42",
		ParentMRTitle:   "Draft: [QMS-0] base",
	})
	for _, want := range []string{
		"## ¿Qué hace esta MR?",
		"Implementar OAuth",
		"[https://x/browse/QMS-1](https://x/browse/QMS-1)",
		"1h",
		"[Draft: [QMS-0] base](https://x/!42)",
		"## Checklist",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("missing %q in description:\n%s", want, d)
		}
	}
}

func TestDescriptionEmpty(t *testing.T) {
	d := Description(DescriptionInput{})
	for _, want := range []string{
		"_Sin descripción en Jira_",
		"_No vinculada_",
		"No registrado",
		"_No aplica — rama sale de la rama principal_",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("missing %q in empty description:\n%s", want, d)
		}
	}
}
