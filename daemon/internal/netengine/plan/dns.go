package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

// The DNS plane is independent of the data plane: TCP and UDP to port 53 of
// every uid except the core get DNSMark in route_out (so they are routed to
// lo through table 2025) and are DNATed to the Citrus DNS listener in
// nat_out. netd and the system resolvers (0:0) are captured too; only
// skuid CoreUID with skgid CoreGID bypasses it.

func dnsMatches() []Match {
	return []Match{L4Proto{Protos: tcpUDP}, DPort{Ports: []uint16{portDNS}}}
}

// dnsMarkRule ends route_out for DNS with accept, so a DNS packet never gets
// the data mark as well. Only the families the DNAT covers are marked: a
// marked packet without its DNAT would be routed to lo and die there. Without
// IPv6 NAT, IPv6 DNS of proxied apps is carried by the data plane or rejected
// by leak prevention instead.
func (b *proxyBuilder) dnsMarkRule() Rule {
	return Rule{Family: b.natFamily(), Matches: dnsMatches(), MarkOr: netengine.DNSMark, Action: Accept}
}

func (b *proxyBuilder) dnsDNATRules() []Rule {
	marked := append([]Match{Mark{Mask: netengine.DNSMask, Value: netengine.DNSMark}}, dnsMatches()...)
	rules := []Rule{{Family: FamilyIPv4, Matches: marked, Action: DNAT{Addr: loopback4, Port: b.s.Ports.DNS}}}
	if b.v6Nat {
		rules = append(rules, Rule{Family: FamilyIPv6, Matches: marked, Action: DNAT{Addr: loopback6, Port: b.s.Ports.DNS}})
	}
	return rules
}

// dnsHotspotRedirect sends DNS of tethered clients to the DNS listener; it
// runs in nat prerouting, where REDIRECT targets the tether address.
func (b *proxyBuilder) dnsHotspotRedirect() Rule {
	matches := append([]Match{IfnameSet{Dir: DirIn, Set: SetTether}}, dnsMatches()...)
	return Rule{Family: b.filterFamily(), Matches: matches, Action: Redirect{Port: b.s.Ports.DNS}}
}

// dnsHotspotReturn leaves tethered DNS to dnsHotspotRedirect instead of the
// TPROXY listener, in the families the redirect covers.
func (b *proxyBuilder) dnsHotspotReturn() Rule {
	return Rule{Family: b.natFamily(), Matches: dnsMatches(), Action: Return}
}

func (b *proxyBuilder) dnsRouting() ([]IPRule, []LocalRoute) {
	rules := []IPRule{dnsIPRule(FamilyIPv4)}
	routes := []LocalRoute{{Family: FamilyIPv4, Table: netengine.DNSTable}}
	if b.v6Nat {
		rules = append(rules, dnsIPRule(FamilyIPv6))
		routes = append(routes, LocalRoute{Family: FamilyIPv6, Table: netengine.DNSTable})
	}
	return rules, routes
}

func dnsIPRule(f Family) IPRule {
	return IPRule{
		Priority: netengine.DNSRulePriority,
		Family:   f,
		Mark:     netengine.DNSMark,
		Mask:     netengine.DNSMask,
		Table:    netengine.DNSTable,
	}
}
