package cli

import "testing"

func TestMissingScopes(t *testing.T) {
	cases := []struct {
		have, need, want []string
	}{
		{[]string{"api", "read_user"}, []string{"api"}, nil},
		{[]string{"read_api"}, []string{"api"}, []string{"api"}},
		{[]string{}, []string{"api"}, []string{"api"}},
		{[]string{"api"}, []string{"api", "read_user"}, []string{"read_user"}},
	}
	for _, c := range cases {
		got := missingScopes(c.have, c.need)
		if len(got) != len(c.want) {
			t.Fatalf("have=%v need=%v got=%v want=%v", c.have, c.need, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("have=%v need=%v got=%v want=%v", c.have, c.need, got, c.want)
			}
		}
	}
}
