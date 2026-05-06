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

func streamGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
