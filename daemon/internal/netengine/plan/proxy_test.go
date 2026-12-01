package plan

import (
	"errors"
	"net/netip"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func TestProxyChainsPerMode(t *testing.T) {
	type tc struct {
		name    string
		state   func() netengine.DesiredState
		caps    netengine.Capabilities
		backend netengine.BackendKind
		chains  []string
	}
	hotspotProxy := func(mode netengine.Mode) func() netengine.DesiredState {
		return func() netengine.DesiredState {
			s := baseState(mode)
			s.Hotspot.Policy = netengine.HotspotProxy
			return s
		}
	}
	plain := func(mode netengine.Mode) func() netengine.DesiredState {
		return func() netengine.DesiredState { return baseState(mode) }
	}
	minimal := func(mode netengine.Mode) func() netengine.DesiredState {
		return func() netengine.DesiredState {
			s := baseState(mode)
			s.DNS = netengine.DNSPlane{}
			s.IPv6 = netengine.IPv6Policy{}
			return s
		}
	}
	nft := netengine.BackendNftables
	tests := []tc{
		{"tproxy", plain(netengine.ModeTProxy), capsFull, nft,
			[]string{ChainRouteOut, ChainPreTProxy, ChainNATOut, ChainFilterIn, ChainFilterOut, ChainV6Leak}},
		{"tproxy hotspot proxy", hotspotProxy(netengine.ModeTProxy), capsFull, nft,
			[]string{ChainRouteOut, ChainPreTProxy, ChainNATOut, ChainNATPre, ChainFilterIn, ChainFilterOut, ChainHotspotTProxy, ChainV6Leak}},
		{"tproxy minimal", minimal(netengine.ModeTProxy), capsFull, nft,
			[]string{ChainRouteOut, ChainPreTProxy, ChainFilterIn}},
		{"tun", plain(netengine.ModeTUN), capsFull, nft,
			[]string{ChainRouteOut, ChainNATOut, ChainFilterIn, ChainFilterOut, ChainV6Leak}},
		{"tun minimal", minimal(netengine.ModeTUN), capsFull, nft,
			[]string{ChainFilterIn}},
		{"tun hotspot proxy", hotspotProxy(netengine.ModeTUN), capsFull, nft,
			[]string{ChainRouteOut, ChainNATOut, ChainNATPre, ChainFilterIn, ChainFilterOut, ChainV6Leak}},
		{"redirect", plain(netengine.ModeRedirect), capsFull, nft,
			[]string{ChainRouteOut, ChainNATOut, ChainFilterIn, ChainFilterOut, ChainV6Leak}},
		{"redirect hotspot proxy", hotspotProxy(netengine.ModeRedirect), capsFull, nft,
			[]string{ChainRouteOut, ChainNATOut, ChainNATPre, ChainFilterIn, ChainFilterOut, ChainHotspotRedirect, ChainV6Leak}},
		{"redirect minimal", minimal(netengine.ModeRedirect), capsFull, nft,
			[]string{ChainNATOut, ChainFilterIn, ChainFilterOut}},
		{"mixed", plain(netengine.ModeMixed), capsFull, nft,
			[]string{ChainRouteOut, ChainNATOut, ChainFilterIn, ChainFilterOut, ChainV6Leak}},
		{"mixed minimal", minimal(netengine.ModeMixed), capsFull, nft,
			[]string{ChainNATOut, ChainFilterIn}},
		{"no ipv6 in the kernel", plain(netengine.ModeTProxy), capsNoIPv6, nft,
			[]string{ChainRouteOut, ChainPreTProxy, ChainNATOut, ChainFilterIn, ChainFilterOut}},
		{"iptables", plain(netengine.ModeTProxy), capsFull, netengine.BackendIptables,
			[]string{ChainRouteOut, ChainPreTProxy, ChainNATOut, ChainFilterIn, ChainFilterOut, ChainV6Leak}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Proxy(tt.state(), tt.caps, tt.backend)
			if err != nil {
				t.Fatalf("Proxy: %v", err)
			}
			if diff := cmp.Diff(tt.chains, chainNames(p.Table)); diff != "" {
				t.Fatalf("chains (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProxyRouting(t *testing.T) {
	v4cidr := netip.MustParsePrefix("192.168.43.0/24")
	v6cidr := netip.MustParsePrefix("fd00:43::/64")
	dns4 := IPRule{Priority: 7998, Family: FamilyIPv4, Mark: 0x02000000, Mask: 0x02000000, Table: 2025}
	dns6 := IPRule{Priority: 7998, Family: FamilyIPv6, Mark: 0x02000000, Mask: 0x02000000, Table: 2025}
	data4 := IPRule{Priority: 7999, Family: FamilyIPv4, Mark: 0x01000000, Mask: 0x01000000, Table: 2024}
	data6 := IPRule{Priority: 7999, Family: FamilyIPv6, Mark: 0x01000000, Mask: 0x01000000, Table: 2024}
	bypass := []IPRule{
		{Priority: 8000, Family: FamilyIPv4, IIF: "wlan1", Goto: 9010},
		{Priority: 8001, Family: FamilyIPv6, IIF: "wlan1", Goto: 9010},
		{Priority: 8002, Family: FamilyIPv4, Dst: v4cidr, Goto: 9010},
		{Priority: 8003, Family: FamilyIPv6, Dst: v6cidr, Goto: 9010},
	}
	tests := []struct {
		name   string
		state  func() netengine.DesiredState
		rules  []IPRule
		routes []LocalRoute
	}{
		{
			name:   "tproxy ipv4 data plane",
			state:  func() netengine.DesiredState { return baseState(netengine.ModeTProxy) },
			rules:  []IPRule{dns4, dns6, data4},
			routes: []LocalRoute{{FamilyIPv4, 2025}, {FamilyIPv6, 2025}, {FamilyIPv4, 2024}},
		},
		{
			name: "tproxy dual stack",
			state: func() netengine.DesiredState {
				s := baseState(netengine.ModeTProxy)
				s.IPv6.Proxy = true
				return s
			},
			rules:  []IPRule{dns4, dns6, data4, data6},
			routes: []LocalRoute{{FamilyIPv4, 2025}, {FamilyIPv6, 2025}, {FamilyIPv4, 2024}, {FamilyIPv6, 2024}},
		},
		{
			name:   "tun bypasses the hotspot",
			state:  func() netengine.DesiredState { return baseState(netengine.ModeTUN) },
			rules:  append([]IPRule{dns4, dns6}, bypass...),
			routes: []LocalRoute{{FamilyIPv4, 2025}, {FamilyIPv6, 2025}},
		},
		{
			name: "mixed with proxied hotspot has no bypass",
			state: func() netengine.DesiredState {
				s := baseState(netengine.ModeMixed)
				s.Hotspot.Policy = netengine.HotspotProxy
				return s
			},
			rules:  []IPRule{dns4, dns6},
			routes: []LocalRoute{{FamilyIPv4, 2025}, {FamilyIPv6, 2025}},
		},
		{
			name: "redirect without dns has no routing",
			state: func() netengine.DesiredState {
				s := baseState(netengine.ModeRedirect)
				s.DNS.Enabled = false
				return s
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Proxy(tt.state(), capsFull, netengine.BackendNftables)
			if err != nil {
				t.Fatalf("Proxy: %v", err)
			}
			if diff := cmp.Diff(tt.rules, p.Rules, cmp.Comparer(func(a, b netip.Prefix) bool { return a == b })); diff != "" {
				t.Errorf("rules (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.routes, p.Routes); diff != "" {
				t.Errorf("routes (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProxyRouteOutTProxy(t *testing.T) {
	p, err := Proxy(baseState(netengine.ModeTProxy), capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	rules := mustChain(p.Table, ChainRouteOut).Rules
	if !isSelfBypass(rules[0]) {
		t.Fatalf("rule 0 is not the self-bypass: %+v", rules[0])
	}
	dns := rules[1]
	if dns.MarkOr != netengine.DNSMark || dns.Action != Accept {
		t.Fatalf("rule 1 is not the DNS plane: %+v", dns)
	}
	last := rules[len(rules)-1]
	want := Rule{
		Family:  FamilyIPv4,
		Matches: []Match{SkUID{Ranges: []UIDRange{{10000, 99999}, {1010000, 1099999}}}, L4Proto{Protos: []Proto{ProtoTCP, ProtoUDP}}},
		MarkOr:  netengine.DataMark,
	}
	if diff := cmp.Diff(want, last); diff != "" {
		t.Fatalf("data mark rule (-want +got):\n%s", diff)
	}
}

func TestProxyScopes(t *testing.T) {
	tests := []struct {
		name  string
		scope netengine.ProxyScope
		want  []UIDRange
	}{
		{
			name:  "all apps of every user",
			scope: netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{10, 0}},
			want:  []UIDRange{{10000, 99999}, {1010000, 1099999}},
		},
		{
			name:  "include drops system uids and merges neighbours",
			scope: netengine.ProxyScope{Kind: netengine.ScopeInclude, UIDs: []uint32{10124, 1000, 10123, 1010123, 10123, 100999}, Users: []uint32{0}},
			want:  []UIDRange{{10123, 10124}, {1010123, 1010123}},
		},
		{
			name:  "exclude splits the app ranges",
			scope: netengine.ProxyScope{Kind: netengine.ScopeExclude, Users: []uint32{0}, UIDs: []uint32{10000, 10500, 99999, 1000}},
			want:  []UIDRange{{10001, 10499}, {10501, 99998}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := baseState(netengine.ModeRedirect)
			s.Scope = tt.scope
			p, err := Proxy(s, capsFull, netengine.BackendNftables)
			if err != nil {
				t.Fatalf("Proxy: %v", err)
			}
			rules := mustChain(p.Table, ChainNATOut).Rules
			got := rules[len(rules)-1].Matches[0].(SkUID).Ranges
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("scope (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProxyEmptyIncludeScope(t *testing.T) {
	s := baseState(netengine.ModeTProxy)
	s.Scope = netengine.ProxyScope{Kind: netengine.ScopeInclude, UIDs: []uint32{1000}, Users: []uint32{0}}
	p, err := Proxy(s, capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	for _, r := range mustChain(p.Table, ChainRouteOut).Rules {
		if r.MarkOr == netengine.DataMark {
			t.Fatalf("route_out marks data without a scope: %+v", r)
		}
	}
	if _, ok := p.Table.Chain(ChainV6Leak); ok {
		t.Fatal("leak prevention without a scope")
	}
	for _, r := range mustChain(p.Table, ChainFilterOut).Rules {
		if r.Action == (Jump{Chain: ChainV6Leak}) {
			t.Fatalf("jump to a chain that does not exist: %+v", r)
		}
	}
}

// TestProxyLeakPreventionFollowsScope: only the proxied app uids lose their
// IPv6; apps outside the scope keep it.
func TestProxyLeakPreventionFollowsScope(t *testing.T) {
	tests := []struct {
		name  string
		scope netengine.ProxyScope
		want  []UIDRange
	}{
		{"all apps", netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{0, 10}}, []UIDRange{{10000, 99999}, {1010000, 1099999}}},
		{"exclude", netengine.ProxyScope{Kind: netengine.ScopeExclude, Users: []uint32{0}, UIDs: []uint32{10123}}, []UIDRange{{10000, 10122}, {10124, 99999}}},
		{"include needs no users", netengine.ProxyScope{Kind: netengine.ScopeInclude, UIDs: []uint32{10123, 1000}}, []UIDRange{{10123, 10123}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := baseState(netengine.ModeRedirect)
			s.Scope = tt.scope
			p, err := Proxy(s, capsFull, netengine.BackendNftables)
			if err != nil {
				t.Fatalf("Proxy: %v", err)
			}
			rules := mustChain(p.Table, ChainFilterOut).Rules
			want := Rule{Family: FamilyIPv6, Matches: []Match{SkUID{Ranges: tt.want}}, Action: Jump{Chain: ChainV6Leak}}
			if diff := cmp.Diff(want, rules[len(rules)-1]); diff != "" {
				t.Fatalf("leak prevention jump (-want +got):\n%s", diff)
			}
		})
	}
}

// TestProxyIPv6TProxyFallsBackOnIptables: without TPROXY in ip6tables the
// requested IPv6 proxy becomes IPv4 only, and the proxied apps' IPv6 is
// rejected so they retry over IPv4 instead of leaking.
func TestProxyIPv6TProxyFallsBackOnIptables(t *testing.T) {
	caps := capsFull
	caps.XtTProxy6 = false
	s := baseState(netengine.ModeTProxy)
	s.IPv6 = netengine.IPv6Policy{Proxy: true}
	p, err := Proxy(s, caps, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	for _, r := range mustChain(p.Table, ChainPreTProxy).Rules {
		if tp, ok := r.Action.(TProxy); ok && tp.Addr.Is6() {
			t.Fatalf("IPv6 TPROXY planned without ip6tables TPROXY: %+v", r)
		}
	}
	for _, r := range p.Rules {
		if r.Priority == netengine.DataRulePriority && r.Family == FamilyIPv6 {
			t.Fatalf("IPv6 data rule planned: %+v", r)
		}
	}
	if _, ok := p.Table.Chain(ChainV6Leak); !ok {
		t.Fatal("the IPv6 of proxied apps leaks")
	}
	s.Mode = netengine.ModeRedirect
	p, err = Proxy(s, caps, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Proxy(redirect): %v", err)
	}
	if _, ok := p.Table.Chain(ChainV6Leak); ok {
		t.Fatal("REDIRECT carries IPv6 without TPROXY, nothing to reject")
	}
}

func TestProxyTProxyWithoutSocketMatch(t *testing.T) {
	caps := capsFull
	caps.NftSocket = false
	p, err := Proxy(baseState(netengine.ModeTProxy), caps, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	for _, r := range mustChain(p.Table, ChainPreTProxy).Rules {
		for _, m := range r.Matches {
			if _, ok := m.(SocketTransparent); ok {
				t.Fatal("socket match planned without nft_socket")
			}
		}
	}
}

func TestProxyLeakPreventionExclusions(t *testing.T) {
	s := baseState(netengine.ModeMixed)
	p, err := Proxy(s, capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	var allowed []string
	rules := mustChain(p.Table, ChainV6Leak).Rules
	rejects := rules[len(rules)-2:]
	for _, r := range rules[:len(rules)-2] {
		allowed = append(allowed, r.Matches[0].(Ifname).Names...)
	}
	if diff := cmp.Diff([]string{"lo", "rndis*", netengine.TunDevice}, allowed); diff != "" {
		t.Fatalf("allowed interfaces (-want +got):\n%s", diff)
	}
	want := []Rule{
		{Matches: []Match{L4Proto{Protos: []Proto{ProtoTCP}}}, Action: Reject{With: RejectTCPReset}},
		{Action: Reject{With: RejectAdminProhibited}},
	}
	if diff := cmp.Diff(want, rejects); diff != "" {
		t.Fatalf("TCP must be reset, the rest refused (-want +got):\n%s", diff)
	}
}

func TestProxyIPv6ProxyDisablesLeakPrevention(t *testing.T) {
	s := baseState(netengine.ModeTProxy)
	s.IPv6.Proxy = true
	p, err := Proxy(s, capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	if _, ok := p.Table.Chain(ChainV6Leak); ok {
		t.Fatal("leak prevention while IPv6 is proxied")
	}
	pre := mustChain(p.Table, ChainPreTProxy).Rules
	var tproxyAddrs []netip.Addr
	for _, r := range pre {
		if tp, ok := r.Action.(TProxy); ok {
			tproxyAddrs = append(tproxyAddrs, tp.Addr)
		}
	}
	want := []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("::1")}
	if diff := cmp.Diff(want, tproxyAddrs, cmp.Comparer(func(a, b netip.Addr) bool { return a == b })); diff != "" {
		t.Fatalf("tproxy targets (-want +got):\n%s", diff)
	}
}

func TestProxySets(t *testing.T) {
	s := baseState(netengine.ModeTProxy)
	s.LocalAddrs = append(s.LocalAddrs,
		netip.MustParsePrefix("192.168.1.0/24"),
		netip.MustParsePrefix("::ffff:10.1.2.3/128"),
		netip.MustParsePrefix("192.168.1.23/32"))
	s.Hotspot.Ifaces = []string{"wlan1", "rndis0", "wlan1"}
	p, err := Proxy(s, capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	local4, _ := p.Table.Set(netengine.SetLocalIPs4)
	want4 := []netip.Prefix{netip.MustParsePrefix("10.1.2.3/32"), netip.MustParsePrefix("192.168.1.0/24")}
	if diff := cmp.Diff(want4, local4.Prefixes, cmp.Comparer(func(a, b netip.Prefix) bool { return a == b })); diff != "" {
		t.Errorf("local_ips4 (-want +got):\n%s", diff)
	}
	tether, _ := p.Table.Set(SetTether)
	if diff := cmp.Diff([]string{"rndis0", "wlan1"}, tether.Ifnames); diff != "" {
		t.Errorf("tether (-want +got):\n%s", diff)
	}
	var names []string
	for _, set := range p.Table.Sets {
		names = append(names, set.Name)
	}
	wantNames := []string{"local_ips4", "local_ips6", "tether", "hotspot_cidrs4", "hotspot_cidrs6"}
	if diff := cmp.Diff(wantNames, names); diff != "" {
		t.Errorf("sets (-want +got):\n%s", diff)
	}
}

func TestProxyShapeIgnoresElements(t *testing.T) {
	a, err := Proxy(baseState(netengine.ModeTProxy), capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatal(err)
	}
	s := baseState(netengine.ModeTProxy)
	s.LocalAddrs = []netip.Prefix{netip.MustParsePrefix("10.9.9.9/32")}
	s.Hotspot.Ifaces = []string{"ap0"}
	b, err := Proxy(s, capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(a.Table.Shape(), b.Table.Shape(), cmp.Comparer(func(x, y netip.Prefix) bool { return x == y }), cmp.Comparer(func(x, y netip.Addr) bool { return x == y })); diff != "" {
		t.Fatalf("shapes differ:\n%s", diff)
	}
	if cmp.Equal(a.Table.Sets, b.Table.Sets, cmp.Comparer(func(x, y netip.Prefix) bool { return x == y })) {
		t.Fatal("sets should differ")
	}
}

func TestProxyValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*netengine.DesiredState)
		caps    netengine.Capabilities
		backend netengine.BackendKind
		want    error
	}{
		{"mode off", func(s *netengine.DesiredState) { s.Mode = netengine.ModeOff }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"no backend", nil, capsFull, netengine.BackendNone, netengine.ErrUnsupported},
		{"tproxy without nft_tproxy", nil, netengine.Capabilities{Nftables: true, TunDevice: true}, netengine.BackendNftables, netengine.ErrUnsupported},
		{"tun without device", func(s *netengine.DesiredState) { s.Mode = netengine.ModeTUN }, netengine.Capabilities{Nftables: true, NftTProxy: true}, netengine.BackendNftables, netengine.ErrUnsupported},
		{"unknown mode", func(s *netengine.DesiredState) { s.Mode = 42 }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"unknown scope", func(s *netengine.DesiredState) { s.Scope.Kind = 9 }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"all apps without users", func(s *netengine.DesiredState) { s.Scope.Users = nil }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"user out of range", func(s *netengine.DesiredState) { s.Scope.Users = []uint32{50000} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"bad hotspot iface", func(s *netengine.DesiredState) { s.Hotspot.Ifaces = []string{"wl an"} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"wildcard hotspot iface", func(s *netengine.DesiredState) { s.Hotspot.Ifaces = []string{"wlan*"} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"long iface", func(s *netengine.DesiredState) { s.IPv6.ExcludeIfaces = []string{"abcdefghijklmnop"} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"bare wildcard", func(s *netengine.DesiredState) { s.IPv6.ExcludeIfaces = []string{"*"} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"quote in iface", func(s *netengine.DesiredState) { s.TunDevice = `tun"0` }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"invalid prefix", func(s *netengine.DesiredState) { s.LocalAddrs = []netip.Prefix{{}} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"default route as hotspot", func(s *netengine.DesiredState) { s.Hotspot.CIDRs = []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"unknown hotspot policy", func(s *netengine.DesiredState) { s.Hotspot.Policy = 7 }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
		{"ipv6 proxy without ip6tables", func(s *netengine.DesiredState) { s.IPv6.Proxy = true }, capsNoIp6tables, netengine.BackendIptables, netengine.ErrUnsupported},
		{"ipv6 leak prevention without ip6tables", nil, capsNoIp6tables, netengine.BackendIptables, netengine.ErrUnsupported},
		{"last user fits", func(s *netengine.DesiredState) { s.Scope.Users = []uint32{netengine.MaxUserID} }, capsFull, netengine.BackendNftables, nil},
		{"user past the uid space", func(s *netengine.DesiredState) { s.Scope.Users = []uint32{netengine.MaxUserID + 1} }, capsFull, netengine.BackendNftables, netengine.ErrInvalidState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := baseState(netengine.ModeTProxy)
			if tt.mutate != nil {
				tt.mutate(&s)
			}
			_, err := Proxy(s, tt.caps, tt.backend)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestProxyDefaultsPorts(t *testing.T) {
	s := baseState(netengine.ModeRedirect)
	s.Ports = netengine.Ports{Redir: 7777}
	p, err := Proxy(s, capsFull, netengine.BackendNftables)
	if err != nil {
		t.Fatal(err)
	}
	in := mustChain(p.Table, ChainFilterIn).Rules[0].Matches[1].(DPort).Ports
	want := []uint16{netengine.DNSPort, netengine.TProxyPort, 7777}
	slices.Sort(want)
	if diff := cmp.Diff(want, in); diff != "" {
		t.Fatalf("listener ports (-want +got):\n%s", diff)
	}
}
