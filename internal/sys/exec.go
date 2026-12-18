// Package sys wraps the external commands the app relies on.
package sys

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ErrNotFound reports a missing external command.
var ErrNotFound = errors.New("command not found")

// Exists reports whether name can be found in PATH.
func Exists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// Run executes a command and returns its trimmed stdout. The stderr output is
// included in the error so the UI can show a useful message.
func Run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = append(os.Environ(),
		"LC_ALL=C",
		"LANG=C",
		"SYSTEMD_COLORS=0",
		"SYSTEMD_PAGER=cat",
		"PAGER=cat",
		"NO_COLOR=1",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := strings.TrimRight(stdout.String(), "\n")
	if err == nil {
		return out, nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return out, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return out, fmt.Errorf("%s timed out after %s", name, timeout)
	}
	msg := strings.TrimSpace(stderr.String())
	if msg == "" {
		msg = err.Error()
	}
	return out, fmt.Errorf("%s: %s", name, FirstLine(msg))
}

// FirstLine returns the first non-empty line of s.
func FirstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}

// elevationTools lists the supported privilege helpers in preference order.
var elevationTools = []string{"pkexec", "sudo", "doas", "run0"}

// elevate builds a command that runs with administrator rights: directly when
// already root, otherwise through pkexec, sudo, doas or run0.
func elevate(name string, args ...string) (*exec.Cmd, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, ErrNotFound)
	}
	if os.Geteuid() == 0 {
		return exec.Command(path, args...), nil
	}
	for _, tool := range elevationTools {
		helper, err := exec.LookPath(tool)
		if err != nil {
			continue
		}
		helperArgs := []string{path}
		if tool != "pkexec" {
			helperArgs = append([]string{"--"}, helperArgs...)
		}
		return exec.Command(helper, append(helperArgs, args...)...), nil
	}
	return nil, errors.New("root required: install polkit (pkexec), sudo, doas or run0")
}

// Privileged builds a command that runs with administrator rights.
func Privileged(name string, args ...string) (*exec.Cmd, error) {
	return elevate(name, args...)
}

// PrivilegedShell builds an administrator shell command from a script.
func PrivilegedShell(script string) (*exec.Cmd, error) {
	return elevate("/bin/sh", "-c", script)
}

// ElevationTool names the helper used to gain root rights.
func ElevationTool() string {
	if os.Geteuid() == 0 {
		return "root"
	}
	for _, tool := range elevationTools {
		if Exists(tool) {
			return tool
		}
	}
	return ""
}

// Quote single-quotes a string for /bin/sh.
func Quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
