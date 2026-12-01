package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

// routing is the policy routing of the plan: the DNS plane (7998, table
// 2025), the TPROXY data plane (7999, table 2024) and, in TUN modes with
// HotspotBypass, rules 8000-8003 that skip the sing-tun rules for tethered
// traffic.
func (b *proxyBuilder) routing() ([]IPRule, []LocalRoute) {
	var (
		rules  []IPRule
		routes []LocalRoute
	)
	if b.s.DNS.Enabled {
		rules, routes = b.dnsRouting()
	}
	if b.s.Mode == netengine.ModeTProxy {
		rules = append(rules, dataIPRule(FamilyIPv4))
		routes = append(routes, LocalRoute{Family: FamilyIPv4, Table: netengine.DataTable})
		if b.v6Proxy {
			rules = append(rules, dataIPRule(FamilyIPv6))
			routes = append(routes, LocalRoute{Family: FamilyIPv6, Table: netengine.DataTable})
		}
	}
	if b.s.Mode.UsesTun() && !b.hotspotProxy() {
		rules = append(rules, b.hotspotBypassRules()...)
	}
	return rules, routes
}

func dataIPRule(f Family) IPRule {
	return IPRule{
		Priority: netengine.DataRulePriority,
		Family:   f,
		Mark:     netengine.DataMark,
		Mask:     netengine.DataMask,
		Table:    netengine.DataTable,
	}
}

// hotspotBypassRules send tethered traffic and traffic to the hotspot
// subnets to the sing-tun nop rule, past the TUN rules.
func (b *proxyBuilder) hotspotBypassRules() []IPRule {
	var rules []IPRule
	for _, iface := range b.s.Hotspot.Ifaces {
		rules = append(rules, IPRule{Priority: netengine.HotspotBypassIIF4Priority, Family: FamilyIPv4, IIF: iface, Goto: netengine.TunNopPriority})
		if b.kernelIPv6 {
			rules = append(rules, IPRule{Priority: netengine.HotspotBypassIIF6Priority, Family: FamilyIPv6, IIF: iface, Goto: netengine.TunNopPriority})
		}
	}
	for _, cidr := range b.s.Hotspot.CIDRs {
		if cidr.Addr().Is4() {
			rules = append(rules, IPRule{Priority: netengine.HotspotBypassCIDR4Priority, Family: FamilyIPv4, Dst: cidr, Goto: netengine.TunNopPriority})
			continue
		}
		if b.kernelIPv6 {
			rules = append(rules, IPRule{Priority: netengine.HotspotBypassCIDR6Priority, Family: FamilyIPv6, Dst: cidr, Goto: netengine.TunNopPriority})
		}
	}
	return rules
}
