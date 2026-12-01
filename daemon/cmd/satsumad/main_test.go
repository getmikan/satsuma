package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/ipc"
)

func run(args ...string) (int, string, string) {
	return runWithStdin("", args...)
}

func runWithStdin(stdin string, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := runCommand(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestUsageAndVersion(t *testing.T) {
	if code, _, stderr := run(); code != exitUsage || !strings.Contains(stderr, "usage") {
		t.Fatalf("no command: %d %q", code, stderr)
	}
	if code, _, _ := run("explode"); code != exitUsage {
		t.Fatalf("unknown command: %d", code)
	}
	if code, stdout, _ := run("version"); code != exitOK || !strings.HasPrefix(stdout, "satsumad dev") {
		t.Fatalf("version: %d %q", code, stdout)
	}
}

func TestAuthIssueArguments(t *testing.T) {
	for _, args := range [][]string{
		{"auth-issue"},
		{"auth-issue", "a", "b"},
		{"auth-issue", "not-a-package"},
		{"auth-issue", "org.getmikan.satsuma;reboot"},
	} {
		if code, stdout, _ := run(args...); code != exitUsage || stdout != "" {
			t.Errorf("%q: exit %d, stdout %q", args, code, stdout)
		}
	}
}

func TestCommandsWithoutDaemon(t *testing.T) {
	if _, err := os.Stat(layout.AdminSocket()); err == nil {
		t.Skip("a daemon socket exists on this machine")
	}
	if code, stdout, _ := run("auth-issue", "org.getmikan.satsuma"); code != exitNotRunning || stdout != "" {
		t.Fatalf("auth-issue: exit %d, stdout %q", code, stdout)
	}
	if code, _, _ := run("ctl", "daemon.status"); code != exitNotRunning {
		t.Fatalf("ctl: exit %d", code)
	}
	// Valid params from stdin pass the checks and reach the (absent) daemon.
	key := `{"key":"AGE-SECRET-KEY-1` + strings.Repeat("Q", 58) + `"}` + "\n"
	if code, _, _ := runWithStdin(key, "ctl", apiv1.MethodSecretsSetAgeKey, "-"); code != exitNotRunning {
		t.Fatalf("ctl with stdin params: exit %d", code)
	}
}

func TestCtlArguments(t *testing.T) {
	if code, _, _ := run("ctl"); code != exitUsage {
		t.Fatalf("no method: %d", code)
	}
	if code, _, stderr := run("ctl", "settings.update", "{not json"); code != exitUsage || !strings.Contains(stderr, "JSON") {
		t.Fatalf("bad params: %d %q", code, stderr)
	}
	if code, _, stderr := runWithStdin("{not json", "ctl", "settings.update", "-"); code != exitUsage || !strings.Contains(stderr, "JSON") {
		t.Fatalf("bad params on stdin: %d %q", code, stderr)
	}
	tooLarge := `{"content":"` + strings.Repeat("x", ipc.MaxBody) + `"}`
	if code, _, stderr := runWithStdin(tooLarge, "ctl", "profiles.validate", "-"); code != exitUsage || !strings.Contains(stderr, "exceed") {
		t.Fatalf("params over the limit: %d %q", code, stderr)
	}
}

func TestCtlParams(t *testing.T) {
	got, err := ctlParams([]string{"-"}, strings.NewReader(" {\"key\": \"\"}\n"))
	if err != nil || !json.Valid(got) {
		t.Fatalf("stdin params %q %v", got, err)
	}
	if got, err := ctlParams(nil, strings.NewReader("ignored")); err != nil || got != nil {
		t.Fatalf("no params must not read stdin: %q %v", got, err)
	}
	if got, err := ctlParams([]string{`{"id":"x"}`}, strings.NewReader("")); err != nil || string(got) != `{"id":"x"}` {
		t.Fatalf("positional params %q %v", got, err)
	}
}

func TestCallExitCode(t *testing.T) {
	tests := map[int]error{
		exitNotRunning:   ipc.ErrDaemonNotRunning,
		exitNotInstalled: apiv1.NewError(apiv1.CodeNotFound, "not_found", "package x is not installed"),
		exitFailure:      errors.New("anything else"),
	}
	for want, err := range tests {
		if got := callExitCode(err); got != want {
			t.Errorf("callExitCode(%v) = %d, want %d", err, got, want)
		}
	}
}

func TestPrintJSONLine(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := printJSONLine(&stdout, &stderr, []byte("{\n  \"port\": 956\n}")); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if stdout.String() != "{\"port\":956}\n" {
		t.Fatalf("output %q", stdout.String())
	}
}
