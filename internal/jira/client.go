// Package jira es un cliente mínimo de la REST API v3 de Jira Cloud,
// suficiente para los flujos de devflow: leer issues, imputar worklogs y
// transicionar de estado.
package jira

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	User    string
	Token   string
	HTTP    *http.Client
}

// HTTPError representa una respuesta no-2xx de Jira.
type HTTPError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	msg := fmt.Sprintf("jira %s %s -> %d", e.Method, e.Path, e.StatusCode)
	if e.Body != "" {
		msg += ": " + e.Body
	}
	return msg
}

// Message intenta extraer un mensaje legible de la respuesta de error de Jira.
func (e *HTTPError) Message() string {
	if e.Body == "" {
		return ""
	}
	var payload struct {
		ErrorMessages []string          `json:"errorMessages"`
		Errors        map[string]string `json:"errors"`
	}
	if err := json.Unmarshal([]byte(e.Body), &payload); err == nil {
		if len(payload.ErrorMessages) > 0 {
			return strings.Join(payload.ErrorMessages, "; ")
		}
		if len(payload.Errors) > 0 {
			parts := make([]string, 0, len(payload.Errors))
			for k, v := range payload.Errors {
				parts = append(parts, fmt.Sprintf("%s: %s", k, v))
			}
			return strings.Join(parts, "; ")
		}
	}
	if len(e.Body) > 200 {
		return e.Body[:200]
	}
	return e.Body
}

func New(baseURL, user, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		User:    user,
		Token:   token,
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) basicAuth() string {
	raw := c.User + ":" + c.Token
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(raw))
}

// doJSON ejecuta una request JSON. Si la respuesta es 2xx y out != nil, hace
// unmarshal del body en out. Si es >=400, devuelve *HTTPError.
func (c *Client) doJSON(method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.basicAuth())
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return &HTTPError{Method: method, Path: path, StatusCode: resp.StatusCode, Body: string(data)}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("parseando respuesta de %s %s: %w", method, path, err)
		}
	}
	return nil
}

// User es el resultado de /myself, útil para validar credenciales.
type User struct {
	AccountID   string `json:"accountId"`
	DisplayName string `json:"displayName"`
	Email       string `json:"emailAddress"`
}

func (c *Client) Myself() (*User, error) {
	var u User
	if err := c.doJSON("GET", "/rest/api/3/myself", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}
