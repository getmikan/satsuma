package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/ipc"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/engine"
)

const (
	// earlyGuardBudget is the whole early-guard path: post-fs-data blocks
	// the boot while it runs.
	earlyGuardBudget = 3 * time.Second
	recoverTimeout   = 30 * time.Second
	diagTimeout      = 15 * time.Second
	allFlag          = "--all"
)

// engineFactory builds the engine of a one-shot command without touching the
// kernel.
type engineFactory func(stderr io.Writer) (netengine.Engine, error)

func newEngine(stderr io.Writer) (netengine.Engine, error) {
	eng, err := engine.New(netengine.Options{Logger: slog.New(slog.NewTextHandler(stderr, nil))})
	if err != nil {
		return nil, fmt.Errorf("engine: %w", err)
	}
	return eng, nil
}

// newProbedEngine builds the engine and probes the kernel, for the commands
// that deal with the proxy.
func newProbedEngine(ctx context.Context, stderr io.Writer) (netengine.Engine, error) {
	eng, err := newEngine(stderr)
	if err != nil {
		return nil, err
	}
	if _, err := eng.Probe(ctx); err != nil {
		return nil, fmt.Errorf("probe: %w", err)
	}
	return eng, nil
}

// cmdEarlyGuard raises the saved guard before Zygote; without a saved state
// there is nothing to raise. No network, no core.
func cmdEarlyGuard(args []string, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: satsumad early-guard")
		return exitUsage
	}
	return raiseSavedGuard(config.NewGuardStore(layout.GuardFile()), newEngine, stderr)
}

// raiseSavedGuard applies the saved guard with the whole budget and no
// probe: ApplyGuardOnly finds a working backend by itself, while a probe
// that fails, or runs out of time on a slow cold boot, would leave the
// locked apps without the lock until the daemon is up.
func raiseSavedGuard(store *config.GuardStore, build engineFactory, stderr io.Writer) int {
	state, ok, err := store.Load()
	if err != nil {
		fmt.Fprintln(stderr, "satsumad early-guard:", err)
		return exitFailure
	}
	if !ok {
		return exitOK
	}
	ctx, cancel := context.WithTimeout(context.Background(), earlyGuardBudget)
	defer cancel()
	eng, err := build(stderr)
	if err == nil {
		err = eng.ApplyGuardOnly(ctx, state)
	}
	if err != nil {
		fmt.Fprintln(stderr, "satsumad early-guard:", err)
		return exitFailure
	}
	fmt.Fprintf(stderr, "satsumad early-guard: %d locked uids, enabled=%v\n", len(state.LockedUIDs), state.Enabled)
	return exitOK
}

// cmdRecoverClean removes the proxy rules (and with --all the guard), then
// verifies that nothing of the proxy is left.
func cmdRecoverClean(args []string, stdout, stderr io.Writer) int {
	all := len(args) == 1 && args[0] == allFlag
	if len(args) > 1 || (len(args) == 1 && !all) {
		fmt.Fprintln(stderr, "usage: satsumad recover-clean [--all]")
		return exitUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), recoverTimeout)
	defer cancel()
	eng, err := newProbedEngine(ctx, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "satsumad recover-clean:", err)
		return exitFailure
	}
	err = eng.TeardownProxy(ctx)
	if all {
		err = errors.Join(err, eng.TeardownGuard(ctx))
	}
	residue, verifyErr := eng.VerifyClean(ctx)
	if err = errors.Join(err, verifyErr); err != nil {
		fmt.Fprintln(stderr, "satsumad recover-clean:", err)
	}
	for _, item := range residue.Items {
		fmt.Fprintln(stdout, "left:", item)
	}
	if err != nil || !residue.Clean() {
		return exitFailure
	}
	fmt.Fprintln(stdout, "clean")
	return exitOK
}

// cmdDiag prints what Satsuma has in the kernel and the daemon's status.
func cmdDiag(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: satsumad diag")
		return exitUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), diagTimeout)
	defer cancel()
	code := exitOK
	fmt.Fprintln(stdout, "== kernel ==")
	if err := describeEngine(ctx, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "satsumad diag:", err)
		code = exitFailure
	}
	fmt.Fprintln(stdout, "== ports ==")
	if ports, err := readPortProtection(unprivilegedPortStartFile); err != nil {
		fmt.Fprintln(stdout, "unknown:", err)
	} else {
		fmt.Fprintln(stdout, ports)
	}
	fmt.Fprintln(stdout, "== daemon ==")
	raw, err := ipc.NewAdminClient(layout.AdminSocket()).Call(ctx, apiv1.MethodDaemonStatus, nil)
	if err != nil {
		fmt.Fprintln(stdout, err)
		return code
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err != nil {
		fmt.Fprintln(stderr, "satsumad diag: malformed status:", err)
		return exitFailure
	}
	fmt.Fprintln(stdout, pretty.String())
	return code
}

func describeEngine(ctx context.Context, stdout, stderr io.Writer) error {
	eng, err := newProbedEngine(ctx, stderr)
	if err != nil {
		return err
	}
	text, err := eng.Describe(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, text)
	return nil
}
