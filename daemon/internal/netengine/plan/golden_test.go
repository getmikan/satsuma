//go:build linux

package plan_test

import (
	"flag"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
	"github.com/getmikan/satsuma/daemon/internal/netengine/nft"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

var goldenCaps = netengine.Capabilities{
	Nftables: true, NftTProxy: true, NftSocket: true,
	IptablesRestore: true, Ip6tablesRestore: true, Ip6tablesNat: true, XtTProxy: true, XtTProxy6: true,
	IPv6: true, TunDevice: true,
}

func goldenState(mode netengine.Mode) netengine.DesiredState {
	return netengine.DesiredState{
		Mode:  mode,
		Scope: netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{0, 10}},
		LocalAddrs: []netip.Prefix{
			netip.MustParsePrefix("192.168.1.23/32"),
			netip.MustParsePrefix("100.72.4.9/32"),
			netip.MustParsePrefix("2001:db8:1::23/128"),
		},
		Hotspot: netengine.Hotspot{
			Policy: netengine.HotspotBypass,
			Ifaces: []string{"wlan1"},
			CIDRs:  []netip.Prefix{netip.MustParsePrefix("192.168.43.0/24"), netip.MustParsePrefix("fd00:43::/64")},
		},
		DNS:       netengine.DNSPlane{Enabled: true, RejectDoT853: true},
		IPv6:      netengine.IPv6Policy{LeakPrevention: true, ExcludeIfaces: []string{"rndis*"}},
		TunDevice: netengine.TunDevice,
	}
}

type goldenCase struct {
	name  string
	state netengine.DesiredState
}

func goldenCases() []goldenCase {
	tproxyDual := goldenState(netengine.ModeTProxy)
	tproxyDual.Scope = netengine.ProxyScope{Kind: netengine.ScopeInclude, UIDs: []uint32{10123, 10245, 1010245}}
	tproxyDual.Hotspot.Policy = netengine.HotspotProxy
	tproxyDual.IPv6 = netengine.IPv6Policy{Proxy: true}

	redirect := goldenState(netengine.ModeRedirect)
	redirect.Scope = netengine.ProxyScope{Kind: netengine.ScopeExclude, Users: []uint32{0}, UIDs: []uint32{10123, 10245}}
	redirect.Hotspot.Policy = netengine.HotspotProxy

	mixed := goldenState(netengine.ModeMixed)
	mixed.DNS.RejectDoT853 = false
	mixed.IPv6 = netengine.IPv6Policy{Proxy: true}

	return []goldenCase{
		{"tproxy", goldenState(netengine.ModeTProxy)},
		{"tproxy_dualstack_hotspot", tproxyDual},
		{"tun", goldenState(netengine.ModeTUN)},
		{"redirect_exclude_hotspot", redirect},
		{"mixed_dualstack", mixed},
	}
}

func TestGoldenProxy(t *testing.T) {
	for _, tc := range goldenCases() {
		t.Run(tc.name+"/nftables", func(t *testing.T) {
			p, err := plan.Proxy(tc.state, goldenCaps, netengine.BackendNftables)
			if err != nil {
				t.Fatalf("Proxy: %v", err)
			}
			text, err := nft.RenderTable(p.Table)
			if err != nil {
				t.Fatalf("RenderTable: %v", err)
			}
			checkGolden(t, tc.name+".nft", text+routingText(p))
		})
		t.Run(tc.name+"/iptables", func(t *testing.T) {
			p, err := plan.Proxy(tc.state, goldenCaps, netengine.BackendIptables)
			if err != nil {
				t.Fatalf("Proxy: %v", err)
			}
			text, err := iptables.RenderRestore(p.Table, iptables.OwnerProxy, p.IPv6)
			if err != nil {
				t.Fatalf("RenderRestore: %v", err)
			}
			checkGolden(t, tc.name+".rules", text+routingText(p))
		})
	}
}

func TestGoldenGuard(t *testing.T) {
	g := netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{10123, 10245, 1010245},
		HomeOKUIDs:        []uint32{10245},
		TrustedHomeIfaces: []string{"wlan0"},
		ActiveTunIfaces:   []string{netengine.TunDevice},
	}
	checkGuardGolden(t, "guard", g)
}

func checkGuardGolden(t *testing.T, name string, g netengine.GuardState) {
	t.Helper()
	nftPlan, err := plan.Guard(g, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	text, err := nft.RenderTable(nftPlan.Table)
	if err != nil {
		t.Fatalf("RenderTable: %v", err)
	}
	checkGolden(t, name+".nft", text)

	iptPlan, err := plan.Guard(g, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	rules, err := iptables.RenderRestore(iptPlan.Table, iptables.OwnerGuard, true)
	if err != nil {
		t.Fatalf("RenderRestore: %v", err)
	}
	checkGolden(t, name+".rules", rules)
}

func routingText(p plan.NetworkPlan) string {
	var b strings.Builder
	b.WriteString("# policy routing\n")
	for _, r := range p.Rules {
		b.WriteString(r.String() + "\n")
	}
	for _, r := range p.Routes {
		b.WriteString(r.String() + "\n")
	}
	return b.String()
}

func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update to create it): %v", err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Fatalf("%s differs (-want +got):\n%s", name, diff)
	}
}
