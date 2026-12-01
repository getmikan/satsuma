package plan

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func guardState() netengine.GuardState {
	return netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{10245, 10123, 1010123, 10123},
		HomeOKUIDs:        []uint32{10123},
		TrustedHomeIfaces: []string{"wlan0"},
		ActiveTunIfaces:   []string{netengine.TunDevice},
	}
}

func TestGuardNftablesRuleOrder(t *testing.T) {
	p, err := Guard(guardState(), netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	if diff := cmp.Diff([]string{ChainGuardOutput}, chainNames(p.Table)); diff != "" {
		t.Fatalf("chains (-want +got):\n%s", diff)
	}
	c := p.Table.Chains[0]
	if c.Hook != HookOutput || c.Type != ChainFilter || c.Priority != PriorityFilter {
		t.Fatalf("chain = %+v", c)
	}
	want := []Rule{
		{Matches: []Match{SkUIDSet{Set: "locked_uids", Invert: true}}, Action: Accept},
		{Matches: []Match{Ifname{Dir: DirOut, Names: []string{"lo"}}}, Action: Accept},
		{Matches: []Match{IfnameSet{Dir: DirOut, Set: "active_tun_ifaces"}}, Action: Accept},
		{Matches: []Match{Mark{Mask: 0x01000000, Value: 0x01000000}}, Action: Accept},
		{Matches: []Match{FibDaddrLocal{}}, Action: Accept},
		{Matches: []Match{SkUIDSet{Set: "locked_uids_home_ok"}, IfnameSet{Dir: DirOut, Set: "trusted_home_ifaces"}}, Action: Accept},
		{Matches: []Match{L4Proto{Protos: []Proto{ProtoTCP}}}, Counter: true, Action: Reject{With: RejectTCPReset}},
		{Counter: true, Action: Reject{With: RejectAdminProhibited}},
	}
	if diff := cmp.Diff(want, c.Rules); diff != "" {
		t.Fatalf("rules (-want +got):\n%s", diff)
	}
	locked, _ := p.Table.Set(netengine.SetLockedUIDs)
	if diff := cmp.Diff([]uint32{10123, 10245, 1010123}, locked.UIDs); diff != "" {
		t.Fatalf("locked uids (-want +got):\n%s", diff)
	}
}

func TestGuardIptablesJumpsPerLockedUID(t *testing.T) {
	p, err := Guard(guardState(), netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	if diff := cmp.Diff([]string{ChainGuard, ChainGuardLocked}, chainNames(p.Table)); diff != "" {
		t.Fatalf("chains (-want +got):\n%s", diff)
	}
	base := p.Table.Chains[0]
	if diff := cmp.Diff([]Rule{{Matches: []Match{SkUIDSet{Set: "locked_uids"}}, Action: Jump{Chain: ChainGuardLocked}}}, base.Rules); diff != "" {
		t.Fatalf("base rules (-want +got):\n%s", diff)
	}
	locked := p.Table.Chains[1]
	if locked.Base() {
		t.Fatal("locked chain must be a regular chain")
	}
	for _, r := range locked.Rules[:5] {
		if r.Action != Return {
			t.Fatalf("allow rule %+v does not return", r)
		}
	}
}

func TestGuardValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*netengine.GuardState)
	}{
		{"home ok not locked", func(g *netengine.GuardState) { g.HomeOKUIDs = []uint32{10999} }},
		{"system uid", func(g *netengine.GuardState) { g.LockedUIDs = append(g.LockedUIDs, 1000) }},
		{"cellular trusted home", func(g *netengine.GuardState) { g.TrustedHomeIfaces = []string{"rmnet_data0"} }},
		{"clat trusted home", func(g *netengine.GuardState) { g.TrustedHomeIfaces = []string{"v4-rmnet_data0"} }},
		{"mediatek modem", func(g *netengine.GuardState) { g.TrustedHomeIfaces = []string{"ccmni1"} }},
		{"wildcard tun", func(g *netengine.GuardState) { g.ActiveTunIfaces = []string{"tun*"} }},
		{"empty iface", func(g *netengine.GuardState) { g.TrustedHomeIfaces = []string{""} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := guardState()
			tt.mutate(&g)
			if _, err := Guard(g, netengine.BackendNftables); !errors.Is(err, netengine.ErrInvalidState) {
				t.Fatalf("error = %v, want ErrInvalidState", err)
			}
		})
	}
	if _, err := Guard(guardState(), netengine.BackendNone); !errors.Is(err, netengine.ErrUnsupported) {
		t.Fatalf("backend none: error = %v", err)
	}
}

func TestGuardEmptyIsValid(t *testing.T) {
	p, err := Guard(netengine.GuardState{Enabled: true}, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	for _, s := range p.Table.Sets {
		if len(s.UIDs)+len(s.Ifnames)+len(s.Prefixes) != 0 {
			t.Fatalf("set %s is not empty", s.Name)
		}
	}
}

// TestGuardNeverMatchesPorts: the lock is by uid and interface only. It never
// rejects DoT (TCP/853): with the proxy off nothing captures port 53, so that
// would only push netd from DoT to plain DNS for the whole device.
func TestGuardNeverMatchesPorts(t *testing.T) {
	for _, backend := range []netengine.BackendKind{netengine.BackendNftables, netengine.BackendIptables} {
		p, err := Guard(guardState(), backend)
		if err != nil {
			t.Fatalf("Guard: %v", err)
		}
		for _, c := range p.Table.Chains {
			for _, r := range c.Rules {
				for _, m := range r.Matches {
					if dp, ok := m.(DPort); ok {
						t.Fatalf("%s: the lock matches port %v", backend, dp.Ports)
					}
				}
			}
		}
	}
}
