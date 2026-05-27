package cli

import "time"

func timeParse(s string) (time.Time, error) {
	if s == "" {
		return time.Now().UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Now().UTC(), err
	}
	return t.UTC(), nil
}
