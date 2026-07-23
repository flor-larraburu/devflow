package cli

import (
	"fmt"

	"devflow/internal/config"
	"devflow/internal/git"
	"devflow/internal/gitlab"
	"devflow/internal/jira"
	"devflow/internal/tracker"
)

// trackerStore devuelve un Store apuntando al DataDir.
func trackerStore() (*tracker.Store, error) {
	d, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	return tracker.NewStore(d), nil
}

// jiraClient devuelve un cliente Jira o un error claro si no está configurado.
func jiraClient(cfg *config.Config) (*jira.Client, error) {
	if !cfg.Jira.Enabled() {
		return nil, fmt.Errorf("jira no está configurado en config.yaml (faltan jira.url/user/token)")
	}
	return jira.New(cfg.Jira.URL, cfg.Jira.User, cfg.Jira.Token), nil
}

// projectPath devuelve el path GitLab (group/repo) del remote configurado.
func projectPath(cfg *config.Config) (string, error) {
	url, err := git.GetRemoteURL(cfg.Defaults.Remote)
	if err != nil {
		return "", err
	}
	_, p, err := git.ParseRemote(url)
	return p, err
}

// fmtDuration es el formato corto "1h 30m" / "< 1m" usado por status/log.
func fmtDuration(seconds int) string {
	if seconds <= 0 {
		return "0m"
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	if h > 0 && m > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh", h)
	}
	if m > 0 {
		return fmt.Sprintf("%dm", m)
	}
	return "< 1m"
}

// tryWorklog imputa segundos a Jira. Si falla, lo guarda en pending.
// Devuelve (true, "") en éxito, (false, motivo) si quedó en pending.
func tryWorklog(cfg *config.Config, store *tracker.Store, jiraKey string, seconds int, started string, comment string) (bool, string) {
	if seconds < 60 {
		return false, "menos de 1 minuto"
	}
	cli, err := jiraClient(cfg)
	if err != nil {
		_ = store.AppendPending(tracker.PendingEntry{Type: "worklog", Task: jiraKey, Seconds: seconds, Started: started, Comment: comment})
		return false, err.Error()
	}
	startedT, _ := timeParse(started)
	if err := cli.AddWorklog(jiraKey, seconds, startedT, comment); err != nil {
		_ = store.AppendPending(tracker.PendingEntry{Type: "worklog", Task: jiraKey, Seconds: seconds, Started: started, Comment: comment})
		if he, ok := err.(*jira.HTTPError); ok {
			return false, he.Message()
		}
		return false, err.Error()
	}
	return true, ""
}

// transitionIfConfigured invoca jira.Transition solo si el status está configurado.
// Si jira no está habilitado o el status está vacío, no hace nada y no devuelve error.
func transitionIfConfigured(cfg *config.Config, jiraKey, statusName string) {
	if statusName == "" || !cfg.Jira.Enabled() {
		return
	}
	cli, _ := jiraClient(cfg)
	if cli == nil {
		return
	}
	if err := cli.Transition(jiraKey, statusName); err != nil {
		fmt.Printf("[devflow] Aviso: no se pudo transicionar %s a %q: %v\n", jiraKey, statusName, err)
	}
}

// retryPending reintenta los pendientes contra Jira. Devuelve (ok, remaining, errores).
func retryPending(cfg *config.Config, store *tracker.Store) (int, int, []pendingErr) {
	pending := store.LoadPending()
	if len(pending) == 0 {
		return 0, 0, nil
	}
	cli, err := jiraClient(cfg)
	if err != nil {
		return 0, len(pending), []pendingErr{{Task: "(general)", Err: err.Error()}}
	}
	var remaining []tracker.PendingEntry
	var errs []pendingErr
	ok := 0
	for _, p := range pending {
		startedT, _ := timeParse(p.Started)
		if err := cli.AddWorklog(p.Task, p.Seconds, startedT, p.Comment); err != nil {
			msg := err.Error()
			if he, isHTTP := err.(*jira.HTTPError); isHTTP {
				if m := he.Message(); m != "" {
					msg = m
				}
			}
			errs = append(errs, pendingErr{Task: p.Task, Err: msg})
			remaining = append(remaining, p)
			continue
		}
		ok++
	}
	_ = store.WritePending(remaining)
	return ok, len(remaining), errs
}

type pendingErr struct {
	Task string
	Err  string
}

// silenceUnused evita un import "lint" si gitlab no se usa.
var _ = gitlab.MR{}
