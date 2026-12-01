// Package iptables is the fallback packet filter: plan tables become
// SATSUMA_* chains applied with iptables-restore --noflush, one restore per
// address family, every table section committed atomically.
package iptables

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultCommandTimeout = 10 * time.Second
	// waitDelay bounds the wait for pipes after the process is killed.
	waitDelay     = time.Second
	maxStderrEcho = 512
)

// CommandRunner runs a program directly (never through a shell) and returns
// its standard output.
type CommandRunner interface {
	Run(ctx context.Context, name string, args []string, stdin []byte) ([]byte, error)
}

// ExecRunner runs programs with os/exec, killed at the context deadline or
// after Timeout, whichever comes first.
type ExecRunner struct {
	Timeout time.Duration
}

func (r ExecRunner) Run(ctx context.Context, name string, args []string, stdin []byte) ([]byte, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = defaultCommandTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.WaitDelay = waitDelay
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s %s: %w: %s", filepath.Base(name), strings.Join(args, " "), err, stderrEcho(stderr.Bytes()))
	}
	return stdout.Bytes(), nil
}

// stderrEcho keeps the first line of the diagnostics short enough for a log.
func stderrEcho(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > maxStderrEcho {
		s = s[:maxStderrEcho] + "..."
	}
	return s
}
