//go:build linux && integration

package engine

import (
	"context"
	"net/netip"
	"os/exec"
	"strings"
	"testing"

	"github.com/google/nftables"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/nft"
)

// loopbackListener is where the test stands in for a Citrus listener.
func loopbackListener(port uint16) string {
	return netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port).String()
}

// proxyState proxies only lockedUID, so homeUID shows that the guard still
// blocks a locked app the data plane does not carry.
func proxyState(mode netengine.Mode, local ...string) netengine.DesiredState {
	s := netengine.DesiredState{
		Mode:  mode,
		Scope: netengine.ProxyScope{Kind: netengine.ScopeInclude, UIDs: []uint32{lockedUID}},
		DNS:   netengine.DNSPlane{Enabled: true, RejectDoT853: true},
		Hotspot: netengine.Hotspot{
			Policy: netengine.HotspotBypass,
			Ifaces: []string{"wlan1"},
			CIDRs:  []netip.Prefix{netip.MustParsePrefix("192.168.43.0/24")},
		},
		TunDevice: tunIface,
	}
	for _, l := range local {
		s.LocalAddrs = append(s.LocalAddrs, netip.MustParsePrefix(l))
	}
	return s
}

func TestIntegrationNftablesProxyThroughGuard(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendNftables)
	checkProxyThroughGuard(t, e)
}

func TestIntegrationIptablesProxyThroughGuard(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendIptables)
	checkProxyThroughGuard(t, e)
}

// checkProxyThroughGuard proves that the guard lets through exactly what
// the data plane diverted into Citrus: DNAT and REDIRECT to local listeners
// and TPROXY-marked packets, although their oifname is still uplink0.
func checkProxyThroughGuard(t *testing.T, e *Engine) {
	ctx := context.Background()
	mode, _ := netengine.EffectiveMode(netengine.ModeTProxy, e.caps, e.backend)
	if mode != netengine.ModeTProxy {
		t.Skipf("the %s backend cannot TPROXY on this kernel", e.backend)
	}
	if err := e.ApplyGuardOnly(ctx, lockState()); err != nil {
		t.Fatalf("ApplyGuardOnly: %v", err)
	}
	dns := listenUDP(t, loopbackListener(netengine.DNSPort))
	listenTCP(t, loopbackListener(netengine.DNSPort), false)
	listenTCP(t, loopbackListener(netengine.TProxyPort), true)
	listenTCP(t, loopbackListener(netengine.RedirPort), false)

	if err := e.ApplyProxy(ctx, proxyState(netengine.ModeTProxy, "192.0.2.1/32")); err != nil {
		t.Fatalf("ApplyProxy(tproxy): %v", err)
	}
	if text, err := e.Describe(ctx); err != nil || !strings.Contains(strings.ToLower(text), netengine.ProxyTableName) {
		t.Fatalf("diag does not name the applied proxy: %v\n%s", err, text)
	}
	expect(t, exitPassed, lockedUID, "udp", port(dnsServer, 53))
	if !received(t, dns) {
		t.Error("the DNS query did not reach the DNS listener")
	}
	expect(t, exitPassed, lockedUID, "tcp", port(dnsServer, 53))
	expect(t, exitPassed, lockedUID, "tcp", port(internet4, 80))
	expect(t, exitPassed, lockedUID, "udp", port(internet4, 9))
	expect(t, exitReset, homeUID, "tcp", port(internet4, 80))
	expect(t, exitReset, lockedUID, "tcp", port(internet4, 853))

	if err := e.ApplyProxy(ctx, proxyState(netengine.ModeRedirect, "192.0.2.1/32")); err != nil {
		t.Fatalf("ApplyProxy(redirect): %v", err)
	}
	expect(t, exitPassed, lockedUID, "tcp", port(internet4, 80))
	expect(t, exitRejected, lockedUID, "udp", port(internet4, 443))

	if err := e.TeardownProxy(ctx); err != nil {
		t.Fatalf("TeardownProxy: %v", err)
	}
	residue, err := e.VerifyClean(ctx)
	if err != nil || !residue.Clean() {
		t.Fatalf("VerifyClean after teardown = %v, %v", residue.Items, err)
	}
	expect(t, exitReset, lockedUID, "tcp", port(internet4, 80))
	if !guardPresent(t, e) {
		t.Fatal("the guard did not survive the proxy teardown")
	}
	// scripts/device-verify.sh checks "stop + recover-clean" by grepping
	// satsumad diag, case-insensitively, for the table names.
	text, err := e.Describe(ctx)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	lower := strings.ToLower(text)
	if strings.Contains(lower, netengine.ProxyTableName) || !strings.Contains(lower, netengine.GuardTableName) {
		t.Fatalf("diag must name satsuma_guard and not satsuma_proxy:\n%s", text)
	}
}

func guardPresent(t *testing.T, e *Engine) bool {
	t.Helper()
	if e.backend == netengine.BackendNftables {
		ok, err := nft.NewBackend(e.at.nftDialer()).TableExists(context.Background(), netengine.GuardTableName)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	return strings.Contains(iptablesSave(t, "iptables-save"), ":SATSUMA_GUARD ")
}

func iptablesSave(t *testing.T, program string) string {
	t.Helper()
	out, err := exec.Command(program).Output()
	if err != nil {
		t.Fatalf("%s: %v", program, err)
	}
	return string(out)
}

func TestIntegrationNftablesApplyIsIdempotent(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendNftables)
	checkIdempotent(t, e)
	checkTeardown(t, e)
}

func TestIntegrationIptablesApplyIsIdempotent(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendIptables)
	checkIdempotent(t, e)
	saved := iptablesSave(t, "iptables-save")
	for _, jump := range []string{"-A OUTPUT -j SATSUMA_ROUTE_OUT", "-A OUTPUT -j SATSUMA_NAT_OUT", "-A OUTPUT -j SATSUMA_FILTER_OUT", "-A INPUT -j SATSUMA_FILTER_IN"} {
		if n := strings.Count(saved, jump+"\n"); n != 1 {
			t.Errorf("%q appears %d times:\n%s", jump, n, saved)
		}
	}
	checkTeardown(t, e)
	if saved := iptablesSave(t, "iptables-save"); strings.Contains(saved, "SATSUMA") {
		t.Errorf("chains left after the teardown:\n%s", saved)
	}
}

// checkIdempotent applies the same state twice: the kernel state, rules and
// routes included, must not change.
func checkIdempotent(t *testing.T, e *Engine) {
	ctx := context.Background()
	s := proxyState(netengine.ModeRedirect, "192.0.2.1/32")
	if err := e.ApplyProxy(ctx, s); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	first, err := e.Describe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.ApplyProxy(ctx, s); err != nil {
		t.Fatalf("second ApplyProxy: %v", err)
	}
	second, err := e.Describe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("a repeated apply changed the kernel state:\n--- first\n%s\n--- second\n%s", first, second)
	}
	if !strings.Contains(first, "7998") {
		t.Fatalf("the DNS rule is missing:\n%s", first)
	}
}

func checkTeardown(t *testing.T, e *Engine) {
	t.Helper()
	ctx := context.Background()
	if err := e.TeardownProxy(ctx); err != nil {
		t.Fatalf("TeardownProxy: %v", err)
	}
	if residue, err := e.VerifyClean(ctx); err != nil || !residue.Clean() {
		t.Fatalf("VerifyClean = %v, %v", residue.Items, err)
	}
}

func TestIntegrationUpdateProxyDynamic(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendNftables)
	ctx := context.Background()
	if !e.caps.TunDevice {
		t.Skip("no /dev/tun or /dev/net/tun")
	}
	if err := e.ApplyProxy(ctx, proxyState(netengine.ModeTUN, "192.0.2.1/32", "192.0.2.200/32")); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	d := netengine.ProxyDynamic{
		LocalAddrs: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32"), netip.MustParsePrefix("192.0.2.77/32")},
		Hotspot:    netengine.Hotspot{Policy: netengine.HotspotBypass, Ifaces: []string{"ap0"}, CIDRs: []netip.Prefix{netip.MustParsePrefix("192.168.44.0/24")}},
	}
	if err := e.UpdateProxyDynamic(ctx, d); err != nil {
		t.Fatalf("UpdateProxyDynamic: %v", err)
	}
	text, err := e.Describe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"192.0.2.77", "\"ap0\"", "iif ap0 goto 9010", "to 192.168.44.0/24 goto 9010"} {
		if !strings.Contains(text, want) {
			t.Errorf("Describe lacks %q:\n%s", want, text)
		}
	}
	for _, stale := range []string{"192.0.2.200", "wlan1", "192.168.43.0"} {
		if strings.Contains(text, stale) {
			t.Errorf("Describe still shows %q:\n%s", stale, text)
		}
	}
	if err := e.TeardownProxy(ctx); err != nil {
		t.Fatal(err)
	}
	if residue, err := e.VerifyClean(ctx); err != nil || !residue.Clean() {
		t.Fatalf("VerifyClean = %v, %v", residue.Items, err)
	}
}

// TestIntegrationLeakPreventionFollowsScope: leak prevention rejects the
// IPv6 of the proxied app only; an app outside the scope keeps its IPv6.
func TestIntegrationLeakPreventionFollowsScope(t *testing.T) {
	ns := testNetns(t)
	e, ipv6 := integrationEngine(t, ns, netengine.BackendNftables)
	if !ipv6 {
		t.Skip("the kernel has no IPv6")
	}
	s := proxyState(netengine.ModeRedirect, "192.0.2.1/32")
	s.IPv6 = netengine.IPv6Policy{LeakPrevention: true}
	if err := e.ApplyProxy(context.Background(), s); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	expect(t, exitRejected, lockedUID, "udp", port(internet6, 9))
	expect(t, exitReset, lockedUID, "tcp", port(internet6, 80))
	expect(t, exitPassed, freeUID, "udp", port(internet6, 9))
	expect(t, exitPassed, lockedUID, "udp", port(internet4, 9))
	checkTeardown(t, e)
}

func TestIntegrationProbeCleansUp(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendNone)
	if e.caps.KernelRelease == "" {
		t.Error("no kernel release")
	}
	if e.caps.Nftables {
		conn, err := nftables.New(nftables.WithNetNSFd(int(ns)))
		if err != nil {
			t.Fatal(err)
		}
		tables, err := conn.ListTables()
		if err != nil {
			t.Fatalf("list tables: %v", err)
		}
		for _, table := range tables {
			if strings.HasPrefix(table.Name, "satsuma_probe") {
				t.Errorf("the probe left table %s", table.Name)
			}
		}
	}
	for _, program := range []string{"iptables-save", "ip6tables-save"} {
		out, err := exec.Command(program).Output()
		if err != nil {
			// A family whose tables cannot load cannot hold a probe chain.
			t.Logf("%s: %v", program, err)
			continue
		}
		if strings.Contains(string(out), "SATSUMA_PROBE") {
			t.Errorf("the probe left a chain in %s:\n%s", program, out)
		}
	}
}
