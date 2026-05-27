package jira

import (
	"fmt"
	"strings"
)

type transitionTo struct {
	Name string `json:"name"`
}
type transition struct {
	ID   string       `json:"id"`
	Name string       `json:"name"`
	To   transitionTo `json:"to"`
}

// AvailableTransitions devuelve los nombres de estado destino disponibles.
func (c *Client) AvailableTransitions(issueKey string) ([]string, error) {
	path := fmt.Sprintf("/rest/api/3/issue/%s/transitions", issueKey)
	var r struct {
		Transitions []transition `json:"transitions"`
	}
	if err := c.doJSON("GET", path, nil, &r); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(r.Transitions))
	for _, t := range r.Transitions {
		out = append(out, t.To.Name)
	}
	return out, nil
}

// Transition mueve la issue al estado destino indicado por nombre. Hace match
// case-insensitive exacto, y como fallback prueba match parcial.
// Si no encuentra ninguna candidata devuelve *ErrNoMatchingTransition.
func (c *Client) Transition(issueKey, targetStatusName string) error {
	path := fmt.Sprintf("/rest/api/3/issue/%s/transitions", issueKey)
	var r struct {
		Transitions []transition `json:"transitions"`
	}
	if err := c.doJSON("GET", path, nil, &r); err != nil {
		return err
	}
	target := strings.ToLower(strings.TrimSpace(targetStatusName))
	var match *transition
	for i := range r.Transitions {
		if strings.ToLower(r.Transitions[i].To.Name) == target {
			match = &r.Transitions[i]
			break
		}
	}
	if match == nil {
		for i := range r.Transitions {
			name := strings.ToLower(r.Transitions[i].To.Name)
			if strings.Contains(name, target) || strings.Contains(target, name) {
				match = &r.Transitions[i]
				break
			}
		}
	}
	if match == nil {
		available := make([]string, 0, len(r.Transitions))
		for _, t := range r.Transitions {
			available = append(available, t.To.Name)
		}
		return &ErrNoMatchingTransition{Target: targetStatusName, Available: available}
	}
	payload := map[string]any{
		"transition": map[string]string{"id": match.ID},
	}
	return c.doJSON("POST", path, payload, nil)
}

type ErrNoMatchingTransition struct {
	Target    string
	Available []string
}

func (e *ErrNoMatchingTransition) Error() string {
	return fmt.Sprintf("no se encontró transición a %q (disponibles: %s)",
		e.Target, strings.Join(e.Available, ", "))
}
