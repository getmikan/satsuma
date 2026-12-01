package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// probeFailingEngine fails its probe the way a cold boot can; every method
// it does not define panics through the nil interface.
type probeFailingEngine struct {
	netengine.Engine
	probes  int
	applied []netengine.GuardState
}

func (e *probeFailingEngine) Probe(context.Context) (netengine.Capabilities, error) {
	e.probes++
	return netengine.Capabilities{}, errors.New("probe: iptables-restore did not clean up after itself")
}

func (e *probeFailingEngine) ApplyGuardOnly(_ context.Context, g netengine.GuardState) error {
	e.applied = append(e.applied, g)
	return nil
}

// TestEarlyGuardNeedsNoProbe: a probe that fails no longer leaves the boot
// without the saved guard.
func TestEarlyGuardNeedsNoProbe(t *testing.T) {
	store := config.NewGuardStore(filepath.Join(t.TempDir(), "guard.json"))
	saved := netengine.GuardState{Enabled: true, LockedUIDs: []uint32{10245, 20245}, HomeOKUIDs: []uint32{10245, 20245}}
	if err := store.Save(saved); err != nil {
		t.Fatal(err)
	}
	eng := &probeFailingEngine{}
	build := func(io.Writer) (netengine.Engine, error) { return eng, nil }
	var stderr bytes.Buffer
	if code := raiseSavedGuard(store, build, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if eng.probes != 0 {
		t.Fatalf("early-guard probed the kernel %d times", eng.probes)
	}
	if diff := cmp.Diff([]netengine.GuardState{saved}, eng.applied); diff != "" {
		t.Fatalf("applied (-want +got):\n%s", diff)
	}
	if !strings.Contains(stderr.String(), "2 locked uids, enabled=true") {
		t.Fatalf("stderr %q", stderr.String())
	}
}

func TestEarlyGuardWithoutASavedState(t *testing.T) {
	store := config.NewGuardStore(filepath.Join(t.TempDir(), "guard.json"))
	build := func(io.Writer) (netengine.Engine, error) {
		t.Fatal("an engine was built without a saved guard")
		return nil, nil
	}
	if code := raiseSavedGuard(store, build, io.Discard); code != exitOK {
		t.Fatalf("exit %d", code)
	}
}

func TestPortProtection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ip_unprivileged_port_start")
	for _, tc := range []struct {
		content   string
		protected bool
	}{
		{"1024\n", true},
		{"958\n", true},
		{"957\n", false},
		{"0\n", false},
	} {
		if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
			t.Fatal(err)
		}
		ports, err := readPortProtection(path)
		if err != nil {
			t.Fatal(err)
		}
		if ports.protected() != tc.protected || ports.highest != 957 {
			t.Errorf("%q: %+v", tc.content, ports)
		}
		if !tc.protected && !strings.HasPrefix(ports.String(), "NOT protected") {
			t.Errorf("%q: diag line %q", tc.content, ports)
		}
	}
	if err := os.WriteFile(path, []byte("lots\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readPortProtection(path); err == nil {
		t.Fatal("a malformed value was accepted")
	}
	if _, err := readPortProtection(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("a missing file was accepted")
	}
}
