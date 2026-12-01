package engine

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

var fullCaps = netengine.Capabilities{
	Nftables: true, NftTProxy: true, NftSocket: true,
	IptablesRestore: true, Ip6tablesRestore: true, Ip6tablesNat: true, XtTProxy: true, XtTProxy6: true,
	IPv6: true, TunDevice: true,
}

func tproxyState(local ...string) netengine.DesiredState {
	s := netengine.DesiredState{
		Mode:  netengine.ModeTProxy,
		Scope: netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{0}},
		DNS:   netengine.DNSPlane{Enabled: true},
	}
	for _, l := range local {
		s.LocalAddrs = append(s.LocalAddrs, netip.MustParsePrefix(l))
	}
	return s
}

func TestNewTouchesNothing(t *testing.T) {
	e, err := New(netengine.Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	impl := e.(*Engine)
	if impl.comps != nil || impl.probed || e.Backend() != netengine.BackendNone {
		t.Fatalf("New did work up front: %+v", impl)
	}
}

func TestProbeChoosesBackend(t *testing.T) {
	tests := []struct {
		name   string
		caps   netengine.Capabilities
		forced netengine.BackendKind
		want   netengine.BackendKind
	}{
		{"nftables", fullCaps, netengine.BackendNone, netengine.BackendNftables},
		{"forced iptables", fullCaps, netengine.BackendIptables, netengine.BackendIptables},
		{"iptables fallback", netengine.Capabilities{IptablesRestore: true, XtTProxy: true}, netengine.BackendNone, netengine.BackendIptables},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(tt.caps, tt.forced)
			caps, err := r.engine.Probe(context.Background())
			if err != nil || caps != tt.caps {
				t.Fatalf("Probe = %+v, %v", caps, err)
			}
			if got := r.engine.Backend(); got != tt.want {
				t.Fatalf("Backend = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestProbeCutShortIsNotCached(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.engine.Probe(ctx); err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if r.engine.probed {
		t.Fatal("a probe whose context ran out was cached")
	}
	if err := r.engine.ApplyProxy(context.Background(), tproxyState()); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	if r.prober.calls != 2 || r.engine.Backend() != netengine.BackendNftables {
		t.Fatalf("probes = %d, backend = %s", r.prober.calls, r.engine.Backend())
	}
}

func TestApplyProxyIsFailOpen(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	if err := r.engine.ApplyProxy(context.Background(), tproxyState()); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	want := []string{"iptables remove", "router apply 3 rules", "nftables replace satsuma_proxy"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if r.prober.calls != 1 {
		t.Fatalf("probes = %d, want a lazy probe", r.prober.calls)
	}
}

// TestPrepareProxyKeepsTheListenersLocalFirst: the listener filter goes in
// alone, without policy routing; ApplyProxy then replaces the table with the
// whole proxy, and PrepareProxy leaves a whole proxy alone (SAT-010).
func TestPrepareProxyKeepsTheListenersLocalFirst(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.PrepareProxy(ctx, tproxyState()); err != nil {
		t.Fatalf("PrepareProxy: %v", err)
	}
	want := []string{"iptables remove", "router apply 0 rules", "nftables replace satsuma_proxy"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	chains := r.engine.applied.plan.Table.Chains
	if !r.engine.applied.listenersOnly || len(chains) != 1 || chains[0].Name != plan.ChainFilterIn {
		t.Fatalf("prepared %+v", r.engine.applied)
	}

	r.log.Ops = nil
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	want = []string{"router apply 3 rules", "nftables replace satsuma_proxy"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" || r.engine.applied.listenersOnly {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}

	r.log.Ops = nil
	if err := r.engine.PrepareProxy(ctx, tproxyState()); err != nil || len(r.log.Ops) != 0 {
		t.Fatalf("PrepareProxy over a whole proxy: %v, %v", err, r.log.Ops)
	}
}

// A prepared proxy whose core never came up is removed like a whole one, and
// a network change meanwhile keeps it a listener filter.
func TestPreparedProxyFollowsTheNetworkAndIsTornDown(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.PrepareProxy(ctx, tproxyState()); err != nil {
		t.Fatalf("PrepareProxy: %v", err)
	}
	d := netengine.ProxyDynamic{LocalAddrs: tproxyState("192.0.2.9/32").LocalAddrs}
	if err := r.engine.UpdateProxyDynamic(ctx, d); err != nil || !r.engine.applied.listenersOnly {
		t.Fatalf("UpdateProxyDynamic: %v, %+v", err, r.engine.applied)
	}
	if len(r.router.rules) != 0 {
		t.Fatalf("a starting core got policy routing: %v", r.router.rules)
	}
	r.log.Ops = nil
	if err := r.engine.TeardownProxy(ctx); err != nil {
		t.Fatalf("TeardownProxy: %v", err)
	}
	want := []string{"nftables remove", "iptables remove", "router teardown"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" || r.engine.applied != nil {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if err := r.engine.PrepareProxy(ctx, netengine.DesiredState{Mode: netengine.ModeOff}); !errors.Is(err, netengine.ErrInvalidState) {
		t.Fatalf("PrepareProxy(off) = %v", err)
	}
}

func TestTeardownProxyRemovesTablesFirst(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	if err := r.engine.ApplyProxy(context.Background(), tproxyState()); err != nil {
		t.Fatal(err)
	}
	r.log.Ops = nil
	if err := r.engine.TeardownProxy(context.Background()); err != nil {
		t.Fatalf("TeardownProxy: %v", err)
	}
	want := []string{"nftables remove", "iptables remove", "router teardown"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if r.engine.applied != nil {
		t.Fatal("engine still remembers a proxy")
	}
}

func TestModeOffIsTeardown(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	if err := r.engine.ApplyProxy(context.Background(), netengine.DesiredState{Mode: netengine.ModeOff}); err != nil {
		t.Fatalf("ApplyProxy(off): %v", err)
	}
	if diff := cmp.Diff([]string{"nftables remove", "iptables remove", "router teardown"}, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if r.prober.calls != 0 {
		t.Fatal("turning the proxy off must not need a probe")
	}
}

func TestApplyProxyRollsBackRouting(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatal(err)
	}
	before := r.router.rules
	boom := errors.New("netlink: file exists")
	r.router.fail = func(rules []plan.IPRule) error {
		if len(rules) != len(before) {
			return boom
		}
		return nil
	}
	r.log.Ops = nil
	next := tproxyState()
	next.Mode = netengine.ModeRedirect
	err := r.engine.ApplyProxy(ctx, next)
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	want := []string{"router apply 2 rules", "router apply 3 rules", "nftables replace satsuma_proxy"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if r.engine.applied == nil || r.engine.applied.plan.Mode != netengine.ModeTProxy {
		t.Fatal("the previous proxy is not the applied state any more")
	}
}

func TestApplyProxyFailureWithoutPreviousTearsDown(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	boom := errors.New("nftables: replace table satsuma_proxy: operation not supported")
	r.nft.ReplaceErr = boom
	err := r.engine.ApplyProxy(context.Background(), tproxyState())
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	want := []string{"iptables remove", "router apply 3 rules", "nftables replace satsuma_proxy", "nftables remove", "iptables remove", "router teardown"}
	if diff := cmp.Diff(want, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if r.engine.applied != nil || r.router.rules != nil {
		t.Fatal("a failed first apply left state behind")
	}
}

func TestApplyProxyRejectsUnavailableMode(t *testing.T) {
	r := newRig(netengine.Capabilities{Nftables: true, TunDevice: true}, netengine.BackendNone)
	err := r.engine.ApplyProxy(context.Background(), tproxyState())
	if !errors.Is(err, netengine.ErrUnsupported) || len(r.log.Ops) != 0 {
		t.Fatalf("error = %v, operations = %v", err, r.log.Ops)
	}
}

func TestUpdateProxyDynamicReplacesSetElements(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState("192.168.1.10/32", "192.168.1.11/32")); err != nil {
		t.Fatal(err)
	}
	r.log.Ops = nil
	d := netengine.ProxyDynamic{LocalAddrs: []netip.Prefix{netip.MustParsePrefix("192.168.1.11/32"), netip.MustParsePrefix("10.20.0.5/32")}}
	if err := r.engine.UpdateProxyDynamic(ctx, d); err != nil {
		t.Fatalf("UpdateProxyDynamic: %v", err)
	}
	if diff := cmp.Diff([]string{"router apply 3 rules", "nftables update satsuma_proxy"}, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	set, _ := r.nft.Present.Set(netengine.SetLocalIPs4)
	want := []netip.Prefix{netip.MustParsePrefix("10.20.0.5/32"), netip.MustParsePrefix("192.168.1.11/32")}
	if diff := cmp.Diff(want, set.Prefixes, cmp.Comparer(func(a, b netip.Prefix) bool { return a == b })); diff != "" {
		t.Fatalf("local_ips4 keeps a stale address (-want +got):\n%s", diff)
	}
}

func TestUpdateProxyDynamicRebuildsOnPolicyChange(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatal(err)
	}
	r.log.Ops = nil
	d := netengine.ProxyDynamic{Hotspot: netengine.Hotspot{Policy: netengine.HotspotProxy, Ifaces: []string{"wlan1"}}}
	if err := r.engine.UpdateProxyDynamic(ctx, d); err != nil {
		t.Fatalf("UpdateProxyDynamic: %v", err)
	}
	if diff := cmp.Diff([]string{"router apply 3 rules", "nftables replace satsuma_proxy"}, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if _, ok := r.nft.Present.Chain(plan.ChainHotspotTProxy); !ok {
		t.Fatal("hotspot chain missing after the policy change")
	}
}

func TestUpdateProxyDynamicWithoutProxy(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	if err := r.engine.UpdateProxyDynamic(context.Background(), netengine.ProxyDynamic{}); err != nil || len(r.log.Ops) != 0 {
		t.Fatalf("err = %v, operations = %v", err, r.log.Ops)
	}
}

func TestGuardNeedsNoProbe(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	g := netengine.GuardState{Enabled: true, LockedUIDs: []uint32{10123}}
	if err := r.engine.ApplyGuardOnly(ctx, g); err != nil {
		t.Fatalf("ApplyGuardOnly: %v", err)
	}
	counters, err := r.engine.GuardCounters(ctx)
	if err != nil || counters.Packets != 3 {
		t.Fatalf("GuardCounters = %+v, %v", counters, err)
	}
	if err := r.engine.TeardownGuard(ctx); err != nil {
		t.Fatalf("TeardownGuard: %v", err)
	}
	if r.prober.calls != 0 {
		t.Fatal("the guard paths probed the kernel")
	}
	if diff := cmp.Diff([]string{"guard apply", "guard teardown"}, r.log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
}

func TestVerifyCleanAndDescribe(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatal(err)
	}
	r.router.residue = []string{"ip -4 rule 7998"}
	residue, err := r.engine.VerifyClean(ctx)
	if err != nil {
		t.Fatalf("VerifyClean: %v", err)
	}
	if diff := cmp.Diff([]string{"nftables table satsuma_proxy", "ip -4 rule 7998"}, residue.Items); diff != "" {
		t.Fatalf("residue (-want +got):\n%s", diff)
	}
	text, err := r.engine.Describe(ctx)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	for _, part := range []string{"backend: nftables", "applied mode: tproxy", "proxy on nftables:\ntable satsuma_proxy", "guard: fake", "policy routing: fake"} {
		if !strings.Contains(text, part) {
			t.Errorf("Describe lacks %q:\n%s", part, text)
		}
	}
	if err := r.engine.TeardownProxy(ctx); err != nil {
		t.Fatal(err)
	}
	r.router.residue = nil
	residue, err = r.engine.VerifyClean(ctx)
	if err != nil || !residue.Clean() {
		t.Fatalf("VerifyClean after teardown = %+v, %v", residue, err)
	}
	// device-verify.sh greps diag for the table names: an absent table must
	// not be named.
	text, err = r.engine.Describe(ctx)
	if err != nil || !strings.Contains(text, "proxy table: none") || strings.Contains(text, netengine.ProxyTableName) {
		t.Fatalf("Describe after teardown = %q, %v", text, err)
	}
}
