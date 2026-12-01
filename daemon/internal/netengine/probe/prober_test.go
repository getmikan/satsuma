package probe

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func TestChooseBackend(t *testing.T) {
	full := netengine.Capabilities{Nftables: true, NftTProxy: true, IptablesRestore: true, XtTProxy: true}
	tests := []struct {
		name   string
		caps   netengine.Capabilities
		forced netengine.BackendKind
		want   netengine.BackendKind
	}{
		{"nftables with tproxy", full, netengine.BackendNone, netengine.BackendNftables},
		{"forced iptables", full, netengine.BackendIptables, netengine.BackendIptables},
		{"iptables has tproxy, nftables not", netengine.Capabilities{Nftables: true, IptablesRestore: true, XtTProxy: true}, netengine.BackendNone, netengine.BackendIptables},
		{"neither has tproxy", netengine.Capabilities{Nftables: true, IptablesRestore: true}, netengine.BackendNone, netengine.BackendNftables},
		{"only iptables", netengine.Capabilities{IptablesRestore: true}, netengine.BackendNone, netengine.BackendIptables},
		{"nothing", netengine.Capabilities{}, netengine.BackendNone, netengine.BackendNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ChooseBackend(tt.caps, tt.forced); got != tt.want {
				t.Fatalf("ChooseBackend = %s, want %s", got, tt.want)
			}
		})
	}
}

// scriptedRunner fails the restores whose input contains a marker.
type scriptedRunner struct {
	failOn []string
	inputs []string
}

func (r *scriptedRunner) Run(_ context.Context, _ string, _ []string, stdin []byte) ([]byte, error) {
	in := string(stdin)
	r.inputs = append(r.inputs, in)
	for _, marker := range r.failOn {
		if strings.Contains(in, marker) {
			return nil, errors.New("iptables-restore: exit status 1")
		}
	}
	return nil, nil
}

func testProber(run *scriptedRunner) *Prober {
	return New(Config{Runner: run, Log: slog.New(slog.DiscardHandler), PID: 4242})
}

// everything is what a kernel with every table and extension reports.
var everything = iptablesResult{mangle: true, nat: true, filter: true, tproxy: true, addrtype: true}

// tableCleanup is the restore input that removed the probe chain from the
// tables: the last removal before the addrtype check, which reuses the chain
// name for its own run.
func tableCleanup(t *testing.T, run *scriptedRunner) string {
	t.Helper()
	end := len(run.inputs)
	for i, in := range run.inputs {
		if strings.Contains(in, "-m addrtype") {
			end = i
			break
		}
	}
	for i := end - 1; i >= 0; i-- {
		if strings.Contains(run.inputs[i], "-X SATSUMA_PROBE_4242") {
			return run.inputs[i]
		}
	}
	t.Fatal("the probe chain was never removed")
	return ""
}

func TestProbeIptablesInOneRestore(t *testing.T) {
	run := &scriptedRunner{}
	res, err := testProber(run).probeIptables(context.Background(), "iptables-restore", probeLoopback4)
	if err != nil {
		t.Fatalf("probeIptables: %v", err)
	}
	if diff := cmp.Diff(everything, res, cmp.AllowUnexported(iptablesResult{})); diff != "" {
		t.Fatalf("result (-want +got):\n%s", diff)
	}
	if len(run.inputs) != 4 {
		t.Fatalf("restores = %d, want create and remove, then the addrtype check and its removal", len(run.inputs))
	}
	for _, line := range []string{":SATSUMA_PROBE_4242 - [0:0]", "-j TPROXY --on-port 1 --on-ip 127.0.0.1 --tproxy-mark 0x1000000/0x1000000", "-m socket --transparent"} {
		if !strings.Contains(run.inputs[0], line) {
			t.Errorf("create script lacks %q:\n%s", line, run.inputs[0])
		}
	}
	if strings.Contains(run.inputs[0], "addrtype") {
		t.Errorf("the addrtype match must not ride on the table probe:\n%s", run.inputs[0])
	}
	if strings.Count(run.inputs[1], "-X SATSUMA_PROBE_4242") != 3 {
		t.Errorf("remove script:\n%s", run.inputs[1])
	}
}

func TestProbeIp6tablesTProxy(t *testing.T) {
	run := &scriptedRunner{}
	res, err := testProber(run).probeIptables(context.Background(), "ip6tables-restore", probeLoopback6)
	if err != nil || !res.tproxy || !strings.Contains(run.inputs[0], "--on-ip ::1 ") {
		t.Fatalf("result = %+v, %v:\n%s", res, err, run.inputs[0])
	}
}

func TestProbeIptablesWithoutTProxy(t *testing.T) {
	run := &scriptedRunner{failOn: []string{"TPROXY"}}
	res, err := testProber(run).probeIptables(context.Background(), "iptables-restore", probeLoopback4)
	if err != nil {
		t.Fatalf("probeIptables: %v", err)
	}
	want := everything
	want.tproxy = false
	if diff := cmp.Diff(want, res, cmp.AllowUnexported(iptablesResult{})); diff != "" {
		t.Fatalf("result (-want +got):\n%s", diff)
	}
	cleanup := tableCleanup(t, run)
	for _, table := range []string{"*mangle", "*nat", "*filter"} {
		if !strings.Contains(cleanup, table+"\n-F SATSUMA_PROBE_4242") {
			t.Errorf("chain not removed from %s:\n%s", table, cleanup)
		}
	}
}

func TestProbeIptablesMissingTable(t *testing.T) {
	run := &scriptedRunner{failOn: []string{"*mangle\n:SATSUMA"}}
	res, err := testProber(run).probeIptables(context.Background(), "ip6tables-restore", probeLoopback6)
	if err != nil {
		t.Fatalf("probeIptables: %v", err)
	}
	var caps netengine.Capabilities
	setIptables6(&caps, res)
	if caps.Ip6tablesRestore {
		t.Fatal("a missing mangle table must make ip6tables-restore unusable")
	}
	cleanup := tableCleanup(t, run)
	if strings.Contains(cleanup, "*mangle") || !strings.Contains(cleanup, "*nat") {
		t.Fatalf("cleanup must cover exactly the created tables:\n%s", cleanup)
	}
}

// GKI kernels often lack ip6table_nat. The IPv6 guard, leak prevention and
// TPROXY need only filter and mangle, so IPv6 stays usable without nat.
func TestProbeIp6tablesWithoutNat(t *testing.T) {
	run := &scriptedRunner{failOn: []string{"*nat\n:SATSUMA"}}
	res, err := testProber(run).probeIptables(context.Background(), "ip6tables-restore", probeLoopback6)
	if err != nil {
		t.Fatalf("probeIptables: %v", err)
	}
	var caps netengine.Capabilities
	setIptables6(&caps, res)
	if !caps.Ip6tablesRestore || caps.Ip6tablesNat || !caps.XtTProxy6 {
		t.Fatalf("caps = %+v, want ip6tables usable without nat and with TPROXY", caps)
	}
	if strings.Contains(tableCleanup(t, run), "*nat") {
		t.Fatal("the cleanup must not touch a nat table that was never created")
	}
	var v4 netengine.Capabilities
	setIptables4(&v4, res)
	if v4.IptablesRestore {
		t.Fatal("IPv4 still needs nat for the DNS plane and REDIRECT")
	}
}

// Without xt_addrtype only the addrtype check fails: the tables and TPROXY
// stay usable.
func TestProbeIptablesWithoutAddrtype(t *testing.T) {
	run := &scriptedRunner{failOn: []string{"-m addrtype"}}
	res, err := testProber(run).probeIptables(context.Background(), "iptables-restore", probeLoopback4)
	if err != nil {
		t.Fatalf("probeIptables: %v", err)
	}
	want := everything
	want.addrtype = false
	if diff := cmp.Diff(want, res, cmp.AllowUnexported(iptablesResult{})); diff != "" {
		t.Fatalf("result (-want +got):\n%s", diff)
	}
}

func TestProbeIptablesReportsLeftovers(t *testing.T) {
	run := &scriptedRunner{failOn: []string{"-X SATSUMA_PROBE"}}
	if _, err := testProber(run).probeIptables(context.Background(), "iptables-restore", probeLoopback4); err == nil {
		t.Fatal("a chain left behind must be an error")
	}
}

func TestKernelHelpers(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "if_inet6")
	if err := os.WriteFile(present, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !HasIPv6(present) || HasIPv6(filepath.Join(dir, "missing")) {
		t.Fatal("HasIPv6 does not follow the file")
	}
	release, err := kernelRelease()
	if err != nil || release == "" {
		t.Fatalf("kernelRelease = %q, %v", release, err)
	}
}

// Android 12-16 devices mostly have /dev/tun, generic Linux /dev/net/tun:
// either one makes the TUN modes usable.
func TestTunDeviceOnEitherPath(t *testing.T) {
	dir := t.TempDir()
	androidTun := filepath.Join(dir, "tun")
	linuxTun := filepath.Join(dir, "net-tun")
	missing := filepath.Join(dir, "missing")
	for _, path := range []string{androidTun, linuxTun} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name  string
		paths []string
		want  bool
	}{
		{"android path only", []string{androidTun, missing}, true},
		{"linux path only", []string{missing, linuxTun}, true},
		{"both", []string{androidTun, linuxTun}, true},
		{"neither", []string{missing, filepath.Join(dir, "also-missing")}, false},
		{"none configured", nil, false},
	}
	for _, c := range cases {
		if got := tunUsable(c.paths); got != c.want {
			t.Errorf("%s: tunUsable = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestProberTriesBothTunPathsByDefault(t *testing.T) {
	p := New(Config{})
	if !slices.Equal(p.tunPaths, []string{"/dev/tun", "/dev/net/tun"}) {
		t.Fatalf("default TUN paths = %v", p.tunPaths)
	}
	custom := []string{"/tmp/fake-tun"}
	if p := New(Config{TunPaths: custom}); !slices.Equal(p.tunPaths, custom) {
		t.Fatalf("custom TUN paths = %v", p.tunPaths)
	}
}
