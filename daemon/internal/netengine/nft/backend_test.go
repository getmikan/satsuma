package nft

import (
	"context"
	"net/netip"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// testProxyTable is a TPROXY dual-stack plan with a proxied hotspot: it uses
// every kind of match, statement and action.
func testProxyTable(t *testing.T) plan.Table {
	t.Helper()
	s := netengine.DesiredState{
		Mode:       netengine.ModeTProxy,
		Scope:      netengine.ProxyScope{Kind: netengine.ScopeExclude, Users: []uint32{0, 10}, UIDs: []uint32{10123}},
		LocalAddrs: []netip.Prefix{netip.MustParsePrefix("192.168.1.23/32"), netip.MustParsePrefix("2001:db8::23/128")},
		Hotspot: netengine.Hotspot{
			Policy: netengine.HotspotProxy,
			Ifaces: []string{"wlan1"},
			CIDRs:  []netip.Prefix{netip.MustParsePrefix("192.168.43.0/24")},
		},
		DNS:  netengine.DNSPlane{Enabled: true, RejectDoT853: true},
		IPv6: netengine.IPv6Policy{Proxy: true},
	}
	caps := netengine.Capabilities{Nftables: true, NftTProxy: true, NftSocket: true, IPv6: true, TunDevice: true}
	p, err := plan.Proxy(s, caps, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	return p.Table
}

func ruleCount(t plan.Table) int {
	n := 0
	for _, c := range t.Chains {
		n += len(c.Rules)
	}
	return n
}

func TestReplaceTableIsOneTransaction(t *testing.T) {
	table := testProxyTable(t)
	r := &recorder{}
	if err := r.backend().ReplaceTable(context.Background(), table); err != nil {
		t.Fatalf("ReplaceTable: %v", err)
	}
	if len(r.requests) != 1 {
		t.Fatalf("%d sends, want one batch", len(r.requests))
	}
	k := kinds(r.requests[0])
	if k[0] != "begin" || k[len(k)-1] != "end" || count(k, "begin") != 1 {
		t.Fatalf("not a single batch: %v", k)
	}
	if diff := cmp.Diff([]string{"newtable", "deltable", "newtable"}, k[1:4]); diff != "" {
		t.Fatalf("the batch must create, delete and recreate the table (-want +got):\n%s", diff)
	}
	if got := count(k, "newchain"); got != len(table.Chains) {
		t.Errorf("chains = %d, want %d", got, len(table.Chains))
	}
	if got := count(k, "newrule"); got != ruleCount(table) {
		t.Errorf("rules = %d, want %d", got, ruleCount(table))
	}
	firstChain := slices.Index(k, "newchain")
	firstRule := slices.Index(k, "newrule")
	if count(k[:firstChain], "newset") < len(table.Sets) || firstRule < firstChain {
		t.Errorf("named sets, chains and rules are out of order: %v", k)
	}
	if slices.Index(k[firstRule:], "newchain") >= 0 {
		t.Errorf("a chain is created after the first rule: %v", k)
	}
}

func TestUpdateSetsIsOneTransaction(t *testing.T) {
	table := testProxyTable(t)
	r := &recorder{}
	if err := r.backend().UpdateSets(context.Background(), table); err != nil {
		t.Fatalf("UpdateSets: %v", err)
	}
	if len(r.requests) != 1 {
		t.Fatalf("%d sends, want one batch", len(r.requests))
	}
	k := kinds(r.requests[0])
	nonEmpty := 0
	for _, s := range table.Sets {
		if len(setElements(s)) > 0 {
			nonEmpty++
		}
	}
	if count(k, "delsetelem") != len(table.Sets) || count(k, "newsetelem") != nonEmpty {
		t.Fatalf("want a flush per set and an add per non-empty set: %v", k)
	}
	for _, forbidden := range []string{"newtable", "deltable", "newchain", "newrule"} {
		if count(k, forbidden) != 0 {
			t.Fatalf("set update touches the table: %v", k)
		}
	}
}

func TestDeleteTableToleratesAbsence(t *testing.T) {
	r := &recorder{}
	if err := r.backend().DeleteTable(context.Background(), "satsuma_proxy"); err != nil {
		t.Fatalf("DeleteTable: %v", err)
	}
	if diff := cmp.Diff([]string{"begin", "newtable", "deltable", "end"}, kinds(r.requests[0])); diff != "" {
		t.Fatalf("delete batch (-want +got):\n%s", diff)
	}
}

func TestGuardTableRenders(t *testing.T) {
	g := netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{10123},
		HomeOKUIDs:        []uint32{10123},
		TrustedHomeIfaces: []string{"wlan0"},
	}
	p, err := plan.Guard(g, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	r := &recorder{}
	if err := r.backend().ReplaceTable(context.Background(), p.Table); err != nil {
		t.Fatalf("ReplaceTable: %v", err)
	}
	if got := count(kinds(r.requests[0]), "newrule"); got != ruleCount(p.Table) {
		t.Fatalf("rules = %d, want %d", got, ruleCount(p.Table))
	}
}
