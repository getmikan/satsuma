// Command satsumad is the Satsuma root daemon and its command line: the
// daemon itself (run), the boot-time guard (early-guard), recovery
// (recover-clean), the app handshake (auth-issue) and admin calls (ctl, diag).
package main

import (
	"fmt"
	"io"
	"os"
)

// Set with -ldflags "-X main.version=... -X main.commit=...".
var (
	version = "dev"
	commit  = ""
)

// Exit codes; auth-issue's are part of the IPC contract.
const (
	exitOK           = 0
	exitFailure      = 1
	exitUsage        = 2
	exitNotRunning   = 3
	exitNotInstalled = 4
)

const usage = `usage: satsumad <command> [arguments]

commands:
  run                       run the daemon
  early-guard               raise the Anti-Leak Lock from the saved state (post-fs-data)
  recover-clean [--all]     remove the proxy rules (--all: the guard too) and verify
  auth-issue <package>      issue an app token, print it as one line of JSON
  ctl <method> [params|-]   call a JSON-RPC method over the admin socket;
                            - reads the params JSON from stdin (keeps secrets out of argv)
  diag                      print the kernel state of Satsuma and the daemon status
  version                   print the version
`

func main() {
	os.Exit(runCommand(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func runCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	command, rest := args[0], args[1:]
	switch command {
	case "run":
		return cmdRun(rest, stderr)
	case "early-guard":
		return cmdEarlyGuard(rest, stderr)
	case "recover-clean":
		return cmdRecoverClean(rest, stdout, stderr)
	case "auth-issue":
		return cmdAuthIssue(rest, stdout, stderr)
	case "ctl":
		return cmdCtl(rest, stdin, stdout, stderr)
	case "diag":
		return cmdDiag(rest, stdout, stderr)
	case "version":
		printVersion(stdout)
		return exitOK
	}
	fmt.Fprintf(stderr, "satsumad: unknown command %q\n%s", command, usage)
	return exitUsage
}

func printVersion(stdout io.Writer) {
	if commit == "" {
		fmt.Fprintf(stdout, "satsumad %s\n", version)
		return
	}
	fmt.Fprintf(stdout, "satsumad %s (%s)\n", version, commit)
}
