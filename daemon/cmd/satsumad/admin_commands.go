package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/ipc"
)

// Deadlines of the admin calls. proxy.start may wait for the core to become
// ready and for a restart of a crashed one.
const (
	authIssueTimeout = 10 * time.Second
	ctlTimeout       = 90 * time.Second
)

var layout = config.NewLayout(config.DefaultRoot)

// cmdAuthIssue prints one line of JSON (the AuthGrant) and nothing else on
// stdout; the exit code tells the app what went wrong.
func cmdAuthIssue(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || config.ValidatePackageName("package", args[0]) != nil {
		fmt.Fprintln(stderr, "usage: satsumad auth-issue <package>")
		return exitUsage
	}
	params, err := json.Marshal(apiv1.AuthIssueParams{Package: args[0]})
	if err != nil {
		fmt.Fprintln(stderr, "satsumad:", err)
		return exitFailure
	}
	ctx, cancel := context.WithTimeout(context.Background(), authIssueTimeout)
	defer cancel()
	raw, err := ipc.NewAdminClient(layout.AdminSocket()).Call(ctx, apiv1.MethodAuthIssue, params)
	if err != nil {
		fmt.Fprintln(stderr, "satsumad:", err)
		return callExitCode(err)
	}
	return printJSONLine(stdout, stderr, raw)
}

// stdinParams in place of the params JSON makes ctl read it from stdin, so a
// secret (secrets.set_age_key) never shows in the process arguments.
const stdinParams = "-"

// cmdCtl calls any method and prints its result as one line of JSON.
func cmdCtl(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) < 1 || len(args) > 2 {
		fmt.Fprintln(stderr, "usage: satsumad ctl <method> [params-json|-]")
		return exitUsage
	}
	params, err := ctlParams(args[1:], stdin)
	if err != nil {
		fmt.Fprintln(stderr, "satsumad:", err)
		return exitUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), ctlTimeout)
	defer cancel()
	raw, err := ipc.NewAdminClient(layout.AdminSocket()).Call(ctx, args[0], params)
	if err != nil {
		fmt.Fprintln(stderr, "satsumad:", err)
		return callExitCode(err)
	}
	return printJSONLine(stdout, stderr, raw)
}

// ctlParams returns the params of a ctl call: none, the argument, or stdin
// (at most ipc.MaxBody, the most the daemon accepts).
func ctlParams(rest []string, stdin io.Reader) (json.RawMessage, error) {
	if len(rest) == 0 {
		return nil, nil
	}
	raw := []byte(rest[0])
	if rest[0] == stdinParams {
		read, err := io.ReadAll(io.LimitReader(stdin, ipc.MaxBody+1))
		if err != nil {
			return nil, fmt.Errorf("read the params from stdin: %w", err)
		}
		if len(read) > ipc.MaxBody {
			return nil, fmt.Errorf("the params on stdin exceed %d bytes", ipc.MaxBody)
		}
		raw = read
	}
	if !json.Valid(raw) {
		return nil, errors.New("the params are not valid JSON")
	}
	return json.RawMessage(raw), nil
}

func callExitCode(err error) int {
	var rpcErr *apiv1.Error
	switch {
	case errors.Is(err, ipc.ErrDaemonNotRunning):
		return exitNotRunning
	case errors.As(err, &rpcErr) && rpcErr.Code == apiv1.CodeNotFound:
		return exitNotInstalled
	}
	return exitFailure
}

func printJSONLine(stdout, stderr io.Writer, raw json.RawMessage) int {
	var line bytes.Buffer
	if err := json.Compact(&line, raw); err != nil {
		fmt.Fprintln(stderr, "satsumad: malformed result:", err)
		return exitFailure
	}
	line.WriteByte('\n')
	if _, err := stdout.Write(line.Bytes()); err != nil {
		fmt.Fprintln(stderr, "satsumad:", err)
		return exitFailure
	}
	return exitOK
}
