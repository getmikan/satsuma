package plan

import (
	"net/netip"
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

var (
	tcpUDP   = []Proto{ProtoTCP, ProtoUDP}
	tcpOnly  = []Proto{ProtoTCP}
	udpOnly  = []Proto{ProtoUDP}
	loopback = []string{LoopbackIface}

	loopback4 = netip.AddrFrom4([4]byte{127, 0, 0, 1})
	loopback6 = netip.IPv6Loopback()
)

// proxyBuilder derives satsuma_proxy from a normalized desired state.
type proxyBuilder struct {
	s     netengine.DesiredState
	scope []UIDRange
	// kernelIPv6: the kernel has IPv6 at all (policy routing works).
	kernelIPv6 bool
	// v6: the packet filter can filter IPv6 (always with nftables, with
	// ip6tables-restore in the iptables fallback).
	v6 bool
	// v6Nat: the packet filter can NAT IPv6 (always with nftables, only with
	// ip6table_nat in the iptables fallback). Without it IPv6 REDIRECT and
	// the IPv6 DNS DNAT are left out and every NAT rule is IPv4 only.
	v6Nat bool
	// v6Proxy: the data plane carries IPv6.
	v6Proxy bool
	// v6Leak: IPv6 of the scope's app uids is rejected because nothing
	// carries it.
	v6Leak bool
	// divert: established transparent sockets skip the TPROXY lookup.
	divert bool
}

func newProxyBuilder(s netengine.DesiredState, caps netengine.Capabilities, backend netengine.BackendKind) (*proxyBuilder, error) {
	v6 := caps.IPv6 && (backend == netengine.BackendNftables || caps.Ip6tablesRestore)
	if caps.IPv6 && !v6 && (s.IPv6.Proxy || s.IPv6.LeakPrevention) {
		return nil, unsupportedf("ipv6 proxying and leak prevention need ip6tables-restore")
	}
	b := &proxyBuilder{
		s:          s,
		scope:      scopeRanges(s.Scope),
		kernelIPv6: caps.IPv6,
		v6:         v6,
		v6Nat:      v6 && (backend == netengine.BackendNftables || caps.Ip6tablesNat),
		v6Proxy:    v6 && s.IPv6.Proxy && ipv6DataPlane(s.Mode, caps, backend),
		divert:     backend == netengine.BackendIptables || caps.NftSocket,
	}
	// An IPv6 proxy the kernel cannot run falls back to IPv4: rejecting the
	// apps' IPv6 makes them retry over the proxied IPv4 instead of leaking.
	wantsNoLeak := s.IPv6.LeakPrevention || s.IPv6.Proxy
	b.v6Leak = v6 && wantsNoLeak && !b.v6Proxy && len(b.scope) > 0
	return b, nil
}

// ipv6DataPlane reports whether the data plane of mode can carry IPv6. Only
// the iptables fallback can fall short: TPROXY needs the IPv6 TPROXY target,
// REDIRECT and mixed (whose TCP is redirected) need ip6table_nat.
func ipv6DataPlane(m netengine.Mode, caps netengine.Capabilities, backend netengine.BackendKind) bool {
	if backend != netengine.BackendIptables {
		return true
	}
	switch m {
	case netengine.ModeTProxy:
		return caps.XtTProxy6
	case netengine.ModeRedirect, netengine.ModeMixed:
		return caps.Ip6tablesNat
	}
	return true
}

func (b *proxyBuilder) redirects() bool {
	return b.s.Mode == netengine.ModeRedirect || b.s.Mode == netengine.ModeMixed
}

func (b *proxyBuilder) hotspotProxy() bool { return b.s.Hotspot.Policy == netengine.HotspotProxy }

// dataFamily is the family of the data plane rules: IPv4 unless IPv6 is
// proxied too.
func (b *proxyBuilder) dataFamily() Family {
	if b.v6Proxy {
		return FamilyAny
	}
	return FamilyIPv4
}

// filterFamily covers IPv6 whenever the packet filter can.
func (b *proxyBuilder) filterFamily() Family {
	if b.v6 {
		return FamilyAny
	}
	return FamilyIPv4
}

// natFamily is the family of the rules that need NAT behind them: IPv4 when
// IPv6 is filtered but cannot be NATed (iptables without ip6table_nat),
// otherwise every family.
func (b *proxyBuilder) natFamily() Family {
	if b.v6 && !b.v6Nat {
		return FamilyIPv4
	}
	return FamilyAny
}

// natRules pins the rules of a NAT chain to IPv4 when IPv6 cannot be NATed,
// so the chain renders empty for IPv6 and ip6tables never sees a nat table
// the kernel lacks (ip6table_nat on GKI).
func (b *proxyBuilder) natRules(rules []Rule) []Rule {
	if b.natFamily() == FamilyAny {
		return rules
	}
	out := make([]Rule, 0, len(rules))
	for _, r := range rules {
		switch r.Family {
		case FamilyIPv6:
			continue
		case FamilyAny:
			r.Family = FamilyIPv4
		}
		out = append(out, r)
	}
	return out
}

func (b *proxyBuilder) scopeMatch() Match { return SkUID{Ranges: slices.Clone(b.scope)} }

// selfBypass lets the core out untouched.
func selfBypass() Rule {
	return Rule{Matches: coreOwner(), Action: Return}
}

// coreOwner matches the core's sockets. It needs uid AND gid so that netd
// and the system resolvers (0:0) stay under control.
func coreOwner() []Match {
	return []Match{SkUID{Ranges: []UIDRange{{First: netengine.CoreUID, Last: netengine.CoreUID}}}, SkGID{GID: netengine.CoreGID}}
}

// destinationReturns keeps traffic to this host, reserved ranges and the
// hotspot subnets away from the data plane.
func (b *proxyBuilder) destinationReturns() []Rule {
	rules := []Rule{
		{Matches: []Match{FibDaddrLocal{}}, Action: Return},
		{Family: FamilyIPv4, Matches: []Match{DaddrSet{Set: netengine.SetLocalIPs4}}, Action: Return},
	}
	if b.v6Proxy {
		rules = append(rules, Rule{Family: FamilyIPv6, Matches: []Match{DaddrSet{Set: netengine.SetLocalIPs6}}, Action: Return})
	}
	rules = append(rules, Rule{Family: FamilyIPv4, Matches: []Match{Daddr{Prefixes: slices.Clone(netengine.ReservedPrefixes4)}}, Action: Return})
	if b.v6Proxy {
		rules = append(rules, Rule{Family: FamilyIPv6, Matches: []Match{Daddr{Prefixes: slices.Clone(netengine.ReservedPrefixes6)}}, Action: Return})
	}
	rules = append(rules, Rule{Family: FamilyIPv4, Matches: []Match{DaddrSet{Set: SetHotspotCIDRs4}}, Action: Return})
	if b.v6Proxy {
		rules = append(rules, Rule{Family: FamilyIPv6, Matches: []Match{DaddrSet{Set: SetHotspotCIDRs6}}, Action: Return})
	}
	return rules
}

// sets are always all present, so updating addresses and tether interfaces
// never changes the table shape.
func (b *proxyBuilder) sets() []Set {
	local4, local6 := splitFamilies(b.s.LocalAddrs)
	hot4, hot6 := splitFamilies(b.s.Hotspot.CIDRs)
	return []Set{
		{Name: netengine.SetLocalIPs4, Kind: SetIPv4, Prefixes: local4},
		{Name: netengine.SetLocalIPs6, Kind: SetIPv6, Prefixes: local6},
		{Name: SetTether, Kind: SetIfname, Ifnames: slices.Clone(b.s.Hotspot.Ifaces)},
		{Name: SetHotspotCIDRs4, Kind: SetIPv4, Prefixes: hot4},
		{Name: SetHotspotCIDRs6, Kind: SetIPv6, Prefixes: hot6},
	}
}

// withEffect returns the chain unless every rule is a bare return, which
// would do nothing but cost a traversal.
func withEffect(c Chain) (Chain, bool) {
	for _, r := range c.Rules {
		if r.Action != Return || r.MarkOr != 0 || r.Counter {
			return c, true
		}
	}
	return Chain{}, false
}
