// Package notify envía notificaciones a Slack, Microsoft Teams o por SMTP.
// El destino se elige según el formato del string `channel`:
//
//	https://hooks.slack.com/...           → Slack incoming webhook
//	https://*.webhook.office.com/...      → Teams incoming webhook (MessageCard)
//	https://...                            → genérico, se intenta como Slack
//	smtp:host:port:user:password:to        → SMTP plano (puerto 25/587)
package notify

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

// Channel inspecciona el string de configuración y devuelve un identificador
// legible del backend que se usaría.
func Channel(channel string) string {
	switch {
	case channel == "":
		return "none"
	case strings.HasPrefix(channel, "smtp:"):
		return "smtp"
	case strings.Contains(channel, "hooks.slack.com"):
		return "slack"
	case strings.Contains(channel, "webhook.office.com"), strings.Contains(channel, "outlook.office.com/webhook"):
		return "teams"
	case strings.HasPrefix(channel, "https://"), strings.HasPrefix(channel, "http://"):
		return "webhook"
	}
	return "unknown"
}

// MR es un alias mínimo del summary que necesita notify, para no acoplar el
// paquete al de gitlab.
type MR struct {
	IID        int
	Title      string
	JiraKey    string
	WebURL     string
	Reviewer   string
	InactiveFor time.Duration
}

// Send despacha el mensaje según el tipo de canal. `subject` se usa como
// asunto del email o título de la tarjeta de Teams. `text` es el cuerpo
// principal en texto plano. `mrs` se usa para construir MessageCard ricas
// en Teams; si nil, Teams cae a un mensaje simple.
func Send(channel, subject, text string, mrs []MR) error {
	switch Channel(channel) {
	case "none":
		return errors.New("notify_channel no configurado")
	case "teams":
		return sendTeams(channel, subject, text, mrs)
	case "slack", "webhook":
		return sendSlack(channel, text)
	case "smtp":
		return sendSMTP(channel, subject, text)
	}
	return fmt.Errorf("formato de canal no reconocido: %s", channel)
}

func sendSlack(url, text string) error {
	body, _ := json.Marshal(map[string]string{"text": text})
	resp, err := postJSON(url, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("slack webhook -> %d", resp.StatusCode)
	}
	return nil
}

type teamsCard struct {
	Type       string         `json:"@type"`
	Context    string         `json:"@context"`
	Summary    string         `json:"summary"`
	Title      string         `json:"title"`
	Text       string         `json:"text"`
	Sections   []teamsSection `json:"sections,omitempty"`
	ThemeColor string         `json:"themeColor,omitempty"`
}

type teamsSection struct {
	ActivityTitle    string      `json:"activityTitle,omitempty"`
	ActivitySubtitle string      `json:"activitySubtitle,omitempty"`
	Facts            []teamsFact `json:"facts,omitempty"`
	Markdown         bool        `json:"markdown"`
}

type teamsFact struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func sendTeams(url, subject, text string, mrs []MR) error {
	card := teamsCard{
		Type:       "MessageCard",
		Context:    "https://schema.org/extensions",
		Summary:    subject,
		Title:      subject,
		Text:       text,
		ThemeColor: "E81123",
	}
	for _, mr := range mrs {
		title := mr.Title
		if mr.JiraKey != "" {
			title = "[" + mr.JiraKey + "] " + title
		}
		reviewer := mr.Reviewer
		if reviewer == "" {
			reviewer = "⚠️ Sin asignar"
		}
		inactivity := humanDuration(mr.InactiveFor)
		card.Sections = append(card.Sections, teamsSection{
			ActivityTitle:    fmt.Sprintf("!%d — %s", mr.IID, title),
			ActivitySubtitle: fmt.Sprintf("[Abrir MR](%s)", mr.WebURL),
			Markdown:         true,
			Facts: []teamsFact{
				{Name: "Reviewer", Value: reviewer},
				{Name: "Inactividad", Value: inactivity},
			},
		})
	}
	body, _ := json.Marshal(card)
	resp, err := postJSON(url, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("teams webhook -> %d", resp.StatusCode)
	}
	return nil
}

func sendSMTP(channel, subject, text string) error {
	parts := strings.SplitN(channel, ":", 6)
	if len(parts) != 6 {
		return fmt.Errorf("formato SMTP inválido (esperado smtp:host:port:user:password:to)")
	}
	host, port, user, password, to := parts[1], parts[2], parts[3], parts[4], parts[5]
	addr := host + ":" + port
	auth := smtp.PlainAuth("", user, password, host)
	msg := []byte("From: " + user + "\r\nTo: " + to + "\r\nSubject: " + subject + "\r\n\r\n" + text)
	return smtp.SendMail(addr, auth, user, []string{to}, msg)
}

func postJSON(url string, body []byte) (*http.Response, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return client.Do(req)
}

func humanDuration(d time.Duration) string {
	h := int(d.Hours())
	if h < 1 {
		return fmt.Sprintf("%d minutos", int(d.Minutes()))
	}
	if h < 24 {
		return fmt.Sprintf("%d horas", h)
	}
	return fmt.Sprintf("%d días", h/24)
}
