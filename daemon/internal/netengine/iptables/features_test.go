package iptables

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// addrtypeRunner is a fakeRunner whose restores fail when they carry the
// addrtype match, like a GKI kernel without xt_addrtype.
type addrtypeRunner struct {
	fakeRunner
	missing bool
}

func (r *addrtypeRunner) Run(ctx context.Context, name string, args []string, stdin []byte) ([]byte, error) {
	out, err := r.fakeRunner.Run(ctx, name, args, stdin)
	if r.missing && strings.Contains(string(stdin), "-m addrtype") {
		return nil, errors.New("exit status 2: Couldn't load match `addrtype'")
	}
	return out, err
}

func newAddrtypeRunner(missing bool) *addrtypeRunner {
	return &addrtypeRunner{
		fakeRunner: fakeRunner{saves: map[string]string{testBins.Save4: emptySave, testBins.Save6: emptySave}},
		missing:    missing,
	}
}

// applyScripts applies the guard in both families and returns the restore
// input that built its chains, one per family.
func applyScripts(t *testing.T, run *addrtypeRunner) []string {
	t.Helper()
	b := NewBackend(run, testBins, nil)
	if err := b.ApplyTable(context.Background(), guardTable(t), OwnerGuard, true); err != nil {
		t.Fatalf("ApplyTable: %v", err)
	}
	var scripts []string
	for _, c := range run.restores() {
		if strings.Contains(c.stdin, ":"+GuardChainPrefix) {
			scripts = append(scripts, c.stdin)
		}
	}
	if len(scripts) != 2 {
		t.Fatalf("guard restores = %d, want one per family", len(scripts))
	}
	return scripts
}

func TestGuardUsesAddrtypeWhenTheKernelHasIt(t *testing.T) {
	scripts := applyScripts(t, newAddrtypeRunner(false))
	for _, s := range scripts {
		if !strings.Contains(s, "-m addrtype --dst-type LOCAL") {
			t.Errorf("guard without the addrtype match:\n%s", s)
		}
	}
}

// Without xt_addrtype a restore with the match fails as a whole, guard
// included; the guard then accepts the loopback destinations that REDIRECT
// and DNAT in OUTPUT rewrite to.
func TestGuardFallsBackToLoopbackWithoutAddrtype(t *testing.T) {
	scripts := applyScripts(t, newAddrtypeRunner(true))
	for i, want := range []string{"-d 127.0.0.0/8", "-d ::1/128"} {
		if strings.Contains(scripts[i], "addrtype") || !strings.Contains(scripts[i], want) {
			t.Errorf("family %d: want %q and no addrtype:\n%s", i, want, scripts[i])
		}
	}
}

func TestExtensionsAreCheckedOncePerFamily(t *testing.T) {
	run := newAddrtypeRunner(true)
	b := NewBackend(run, testBins, nil)
	for range 2 {
		if err := b.ApplyTable(context.Background(), guardTable(t), OwnerGuard, true); err != nil {
			t.Fatalf("ApplyTable: %v", err)
		}
	}
	checks := 0
	for _, c := range run.restores() {
		if strings.Contains(c.stdin, "-m addrtype") {
			checks++
		}
	}
	if checks != 2 {
		t.Fatalf("addrtype checks = %d, want one per family", checks)
	}
}

func TestCheckAddrtype(t *testing.T) {
	ctx := context.Background()
	present := newAddrtypeRunner(false)
	if err := CheckAddrtype(ctx, present, testBins.Restore4, "SATSUMA_PROBE_AT1"); err != nil {
		t.Fatalf("present: %v", err)
	}
	restores := present.restores()
	if len(restores) != 2 || !strings.Contains(restores[1].stdin, "-X SATSUMA_PROBE_AT1") {
		t.Fatalf("the check chain was not removed: %v", restores)
	}
	if err := CheckAddrtype(ctx, newAddrtypeRunner(true), testBins.Restore4, "SATSUMA_PROBE_AT1"); !errors.Is(err, ErrUnusable) {
		t.Fatalf("missing: %v, want ErrUnusable", err)
	}
	if err := CheckAddrtype(ctx, cleanupFailRunner{}, testBins.Restore4, "SATSUMA_PROBE_AT1"); err == nil || errors.Is(err, ErrUnusable) {
		t.Fatalf("a chain left behind must be an error of its own: %v", err)
	}
}

// cleanupFailRunner accepts the check and refuses to remove its chain.
type cleanupFailRunner struct{}

func (cleanupFailRunner) Run(_ context.Context, _ string, _ []string, stdin []byte) ([]byte, error) {
	if strings.Contains(string(stdin), "-X ") {
		return nil, errors.New("exit status 1: chain in use")
	}
	return nil, nil
}
