package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

// routeOut is the mangle-priority route chain of OUTPUT: the DNS plane mark
// and, in TPROXY mode, the data mark that reroutes proxied sockets to lo.
func (b *proxyBuilder) routeOut() (Chain, bool) {
	rules := []Rule{selfBypass()}
	if b.s.DNS.Enabled {
		rules = append(rules, b.dnsMarkRule())
	}
	if b.s.Mode == netengine.ModeTProxy && len(b.scope) > 0 {
		rules = append(rules, Rule{Matches: []Match{Ifname{Dir: DirOut, Names: loopback}}, Action: Return})
		rules = append(rules, b.destinationReturns()...)
		rules = append(rules, Rule{
			Family:  b.dataFamily(),
			Matches: []Match{b.scopeMatch(), L4Proto{Protos: tcpUDP}},
			MarkOr:  netengine.DataMark,
		})
	}
	return withEffect(Chain{
		Name:     ChainRouteOut,
		Hook:     HookOutput,
		Type:     ChainRoute,
		Priority: PriorityMangle,
		Rules:    rules,
	})
}
