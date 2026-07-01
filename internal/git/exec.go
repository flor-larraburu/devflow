package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return strings.TrimSpace(stdout.String()), nil
}

func CurrentBranch() (string, error) {
	return run("rev-parse", "--abbrev-ref", "HEAD")
}

// LocalBranchExists devuelve true si la rama existe en el repo local.
func LocalBranchExists(name string) (bool, error) {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+name)
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return false, nil
		}
		return false, fmt.Errorf("git show-ref refs/heads/%s: %w", name, err)
	}
	return true, nil
}

// RemoteBranchExists comprueba si <remote>/<name> existe consultando al remoto.
func RemoteBranchExists(remote, name string) (bool, error) {
	cmd := exec.Command("git", "ls-remote", "--exit-code", "--heads", remote, name)
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 2 {
			return false, nil
		}
		return false, fmt.Errorf("git ls-remote %s %s: %w", remote, name, err)
	}
	return true, nil
}

// CheckoutNewBranch crea `name` desde HEAD y hace checkout.
func CheckoutNewBranch(name string) error {
	return streamGit("checkout", "-b", name)
}

func GetRemoteURL(remote string) (string, error) {
	return run("remote", "get-url", remote)
}

func LastCommitSubject() (string, error) {
	return run("log", "-1", "--pretty=%s")
}

// Push ejecuta `git push` mostrando la salida en stdout/stderr.
// Si la rama no tiene upstream configurada, vuelve a intentarlo con -u.
func Push(remote, branch string) error {
	if err := streamGit("push", remote, branch); err != nil {
		// Reintento con -u (set upstream) ante el error típico de upstream ausente.
		return streamGit("push", "-u", remote, branch)
	}
	return nil
}

// PushSetUpstream ejecuta `git push --set-upstream <remote> <branch>`.
func PushSetUpstream(remote, branch string) error {
	return streamGit("push", "--set-upstream", remote, branch)
}

func streamGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// HasLocalChanges devuelve true si hay cambios en el working tree o staged
// (incluye archivos sin trackear).
func HasLocalChanges() (bool, error) {
	out, err := run("status", "--porcelain")
	if err != nil {
		return false, err
	}
	return out != "", nil
}

// Stash guarda los cambios locales (incluyendo untracked) con un mensaje.
func Stash(message string) error {
	return streamGit("stash", "push", "--include-untracked", "-m", message)
}

// StashPop restaura el último stash.
func StashPop() error {
	return streamGit("stash", "pop")
}

// Checkout cambia a la rama indicada.
func Checkout(branch string) error {
	return streamGit("checkout", branch)
}

// Pull hace `git pull` en la rama actual.
func Pull() error {
	return streamGit("pull")
}

// Merge mergea la rama indicada en la actual.
func Merge(branch string) error {
	return streamGit("merge", branch)
}

// ListRemotes devuelve los nombres de los remotes configurados (ej. ["origin"]).
func ListRemotes() ([]string, error) {
	out, err := run("remote")
	if err != nil || out == "" {
		return nil, err
	}
	var remotes []string
	for _, line := range strings.Split(out, "\n") {
		if r := strings.TrimSpace(line); r != "" {
			remotes = append(remotes, r)
		}
	}
	return remotes, nil
}

// RemoteBranches devuelve los nombres de ramas del remote (sin el prefijo remote/).
func RemoteBranches(remote string) ([]string, error) {
	out, err := run("branch", "-r", "--list", remote+"/*")
	if err != nil || out == "" {
		return nil, err
	}
	var branches []string
	prefix := remote + "/"
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "* ")
		if strings.HasPrefix(line, prefix) {
			name := strings.TrimPrefix(line, prefix)
			if name != "HEAD" && !strings.Contains(name, "->") {
				branches = append(branches, name)
			}
		}
	}
	return branches, nil
}
