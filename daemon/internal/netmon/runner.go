package netmon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	// DefaultCommandTimeout bounds every framework command.
	DefaultCommandTimeout = 3 * time.Second
	// maxCommandOutput bounds what is kept of a command's output; "dumpsys
	// wifi" with scan history is the largest.
	maxCommandOutput = 8 << 20
	maxCommandStderr = 4 << 10
	// maxOutputLine bounds one line of a parsed output.
	maxOutputLine    = 1 << 20
	commandWaitDelay = time.Second
)

// CommandRunner runs a program by argv (never through a shell) and returns
// its standard output.
type CommandRunner interface {
	Run(ctx context.Context, argv ...string) (string, error)
}

// ExecRunner runs commands with a timeout.
type ExecRunner struct {
	Timeout time.Duration
}

// Run implements CommandRunner.
func (r ExecRunner) Run(ctx context.Context, argv ...string) (string, error) {
	if len(argv) == 0 {
		return "", errors.New("empty command")
	}
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	stdout := &cappedBuffer{limit: maxCommandOutput}
	stderr := &cappedBuffer{limit: maxCommandStderr}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	cmd.WaitDelay = commandWaitDelay
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %w: %s", strings.Join(argv, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// cappedBuffer keeps the first limit bytes and accepts the rest unseen.
type cappedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	kept := p[:min(len(p), max(b.limit-b.Len(), 0))]
	if _, err := b.Buffer.Write(kept); err != nil {
		return 0, err
	}
	return len(p), nil
}
