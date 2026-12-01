package plan_test

import (
	"strings"
	"testing"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// capsGKI is a GKI kernel without nftables and without ip6table_nat: the
// iptables fallback with IPv6 filter, mangle and TPROXY but no IPv6 NAT.
var capsGKI = netengine.Capabilities{
	IptablesRestore: true, Ip6tablesRestore: true, XtTProxy: true, XtTProxy6: true,
	IPv6: true, TunDevice: true,
}

// ip6tablesInput is the IPv6 half of the restore input of an iptables plan.
func ip6tablesInput(t *testing.T, s netengine.DesiredState) (string, plan.NetworkPlan) {
	t.Helper()
	p, err := plan.Proxy(s, capsGKI, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	text, err := iptables.RenderRestore(p.Table, iptables.OwnerProxy, p.IPv6)
	if err != nil {
		t.Fatalf("RenderRestore: %v", err)
	}
	_, v6, ok := strings.Cut(text, "# ip6tables-restore")
	if !ok {
		t.Fatalf("no IPv6 part:\n%s", text)
	}
	return v6, p
}

func hasRule(p plan.NetworkPlan, priority int, family plan.Family) bool {
	for _, r := range p.Rules {
		if r.Priority == priority && r.Family == family {
			return true
		}
	}
	return false
}

// IPv6 TPROXY runs in mangle and keeps working; only the IPv6 DNS DNAT,
// which needs nat, is left out, and IPv6 DNS is not routed into a dead end.
func TestIptablesWithoutIp6NatKeepsIPv6TProxy(t *testing.T) {
	s := goldenState(netengine.ModeTProxy)
	s.Hotspot.Policy = netengine.HotspotProxy
	s.IPv6 = netengine.IPv6Policy{Proxy: true}
	v6, p := ip6tablesInput(t, s)
	if strings.Contains(v6, "*nat") || strings.Contains(v6, "DNAT") || strings.Contains(v6, "REDIRECT") {
		t.Fatalf("ip6tables got NAT without ip6table_nat:\n%s", v6)
	}
	if !strings.Contains(v6, "-j TPROXY --on-port 954 --on-ip ::1") {
		t.Fatalf("IPv6 TPROXY is gone:\n%s", v6)
	}
	if hasRule(p, netengine.DNSRulePriority, plan.FamilyIPv6) {
		t.Fatal("IPv6 DNS is marked and routed to lo without a DNAT behind it")
	}
	if !hasRule(p, netengine.DNSRulePriority, plan.FamilyIPv4) || !hasRule(p, netengine.DataRulePriority, plan.FamilyIPv6) {
		t.Fatalf("IPv4 DNS plane or IPv6 data plane missing: %+v", p.Rules)
	}
}

// REDIRECT needs nat, so IPv6 is not carried: leak prevention rejects the
// IPv6 of the proxied apps, which retry over the redirected IPv4.
func TestIptablesWithoutIp6NatTurnsIPv6RedirectIntoLeakPrevention(t *testing.T) {
	for _, mode := range []netengine.Mode{netengine.ModeRedirect, netengine.ModeMixed} {
		s := goldenState(mode)
		s.Hotspot.Policy = netengine.HotspotProxy
		s.IPv6 = netengine.IPv6Policy{Proxy: true}
		v6, _ := ip6tablesInput(t, s)
		if strings.Contains(v6, "*nat") {
			t.Fatalf("%s: ip6tables got a nat table without ip6table_nat:\n%s", mode, v6)
		}
		if !strings.Contains(v6, "-j SATSUMA_V6_LEAK") || !strings.Contains(v6, "--reject-with tcp-reset") {
			t.Fatalf("%s: IPv6 of proxied apps is neither carried nor rejected:\n%s", mode, v6)
		}
	}
}

// With ip6table_nat the iptables fallback NATs IPv6 as before.
func TestIptablesWithIp6NatKeepsIPv6DNSDNAT(t *testing.T) {
	caps := capsGKI
	caps.Ip6tablesNat = true
	p, err := plan.Proxy(goldenState(netengine.ModeRedirect), caps, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	text, err := iptables.RenderRestore(p.Table, iptables.OwnerProxy, p.IPv6)
	if err != nil {
		t.Fatalf("RenderRestore: %v", err)
	}
	if _, v6, _ := strings.Cut(text, "# ip6tables-restore"); !strings.Contains(v6, "-j DNAT --to-destination [::1]:953") {
		t.Fatalf("IPv6 DNS DNAT missing with ip6table_nat:\n%s", v6)
	}
}
