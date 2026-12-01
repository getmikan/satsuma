package iptables

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func outputChain(rules ...plan.Rule) plan.Chain {
	return plan.Chain{Name: "filter_out", Hook: plan.HookOutput, Type: plan.ChainFilter, Priority: plan.PriorityFilter, Rules: rules}
}

func TestRenderErrors(t *testing.T) {
	tests := []struct {
		name  string
		table plan.Table
		owner Owner
	}{
		{
			name: "accept in a regular chain",
			table: plan.Table{Chains: []plan.Chain{
				outputChain(plan.Rule{Action: plan.Jump{Chain: "inner"}}),
				{Name: "inner", Rules: []plan.Rule{{Action: plan.Accept}}},
			}},
			owner: OwnerProxy,
		},
		{
			name:  "negated uid set",
			table: plan.Table{Sets: []plan.Set{{Name: "s", Kind: plan.SetUID, UIDs: []uint32{10123}}}, Chains: []plan.Chain{outputChain(plan.Rule{Matches: []plan.Match{plan.SkUIDSet{Set: "s", Invert: true}}, Action: plan.Accept})}},
			owner: OwnerProxy,
		},
		{
			name:  "ipv6 prefix in an ipv4 rule",
			table: plan.Table{Chains: []plan.Chain{outputChain(plan.Rule{Matches: []plan.Match{plan.Daddr{Prefixes: []netip.Prefix{netip.MustParsePrefix("fe80::/10")}}}, Action: plan.Return})}},
			owner: OwnerProxy,
		},
		{
			name:  "port before protocol",
			table: plan.Table{Chains: []plan.Chain{outputChain(plan.Rule{Matches: []plan.Match{plan.DPort{Ports: []uint16{53}}}, Action: plan.Return})}},
			owner: OwnerProxy,
		},
		{
			name:  "mark with a redirect",
			table: plan.Table{Chains: []plan.Chain{outputChain(plan.Rule{MarkOr: 1, Action: plan.Redirect{Port: 1}})}},
			owner: OwnerProxy,
		},
		{
			name:  "guard chain applied by the proxy",
			table: plan.Table{Chains: []plan.Chain{{Name: "guard", Hook: plan.HookOutput, Type: plan.ChainFilter, Priority: plan.PriorityFilter}}},
			owner: OwnerProxy,
		},
		{
			name:  "unreachable regular chain",
			table: plan.Table{Chains: []plan.Chain{{Name: "orphan"}}},
			owner: OwnerProxy,
		},
		{
			name:  "hook without iptables table",
			table: plan.Table{Chains: []plan.Chain{{Name: "x", Hook: plan.HookInput, Type: plan.ChainRoute}}},
			owner: OwnerProxy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := RenderRestore(tt.table, tt.owner, false); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestRenderEmptySetDropsRule(t *testing.T) {
	table := plan.Table{
		Sets: []plan.Set{{Name: "tether", Kind: plan.SetIfname}},
		Chains: []plan.Chain{outputChain(
			plan.Rule{Matches: []plan.Match{plan.IfnameSet{Dir: plan.DirOut, Set: "tether"}}, Action: plan.Drop},
			plan.Rule{Matches: []plan.Match{plan.Ifname{Dir: plan.DirOut, Names: []string{"rmnet*"}}}, Action: plan.Drop},
		)},
	}
	out, err := RenderRestore(table, OwnerProxy, false)
	if err != nil {
		t.Fatalf("RenderRestore: %v", err)
	}
	if strings.Count(out, "-j DROP") != 1 || !strings.Contains(out, "-o rmnet+ -j DROP") {
		t.Fatalf("output:\n%s", out)
	}
}

func TestRenderSkipsChainsWithoutRulesInFamily(t *testing.T) {
	table := plan.Table{Chains: []plan.Chain{
		outputChain(
			plan.Rule{Family: plan.FamilyIPv4, Matches: []plan.Match{plan.FibDaddrLocal{}}, Action: plan.Drop},
			plan.Rule{Family: plan.FamilyIPv6, Action: plan.Jump{Chain: "v6_only"}},
		),
		{Name: "v6_only", Rules: []plan.Rule{{Action: plan.Reject{With: plan.RejectAdminProhibited}}}},
	}}
	out, err := RenderRestore(table, OwnerProxy, true)
	if err != nil {
		t.Fatalf("RenderRestore: %v", err)
	}
	v4, v6, _ := strings.Cut(out, "# ip6tables-restore")
	if strings.Contains(v4, "SATSUMA_V6_ONLY") {
		t.Errorf("IPv4 has the IPv6-only chain:\n%s", v4)
	}
	if !strings.Contains(v6, "-A SATSUMA_FILTER_OUT -j SATSUMA_V6_ONLY") || strings.Contains(v6, "addrtype") {
		t.Errorf("IPv6 output:\n%s", v6)
	}
}

// TestRenderEmptyGuard: without locked apps the guard creates nothing, in
// iptables and in ip6tables.
func TestRenderEmptyGuard(t *testing.T) {
	off, err := plan.Guard(netengine.GuardState{Enabled: true}, netengine.BackendIptables)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := RenderRestore(off.Table, OwnerGuard, true); err != nil || strings.Contains(out, "SATSUMA") {
		t.Fatalf("an empty guard left a trace: %v\n%s", err, out)
	}
}
