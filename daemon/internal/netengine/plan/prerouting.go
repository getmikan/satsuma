package plan

import (
	"net/netip"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// preTProxy diverts the data-marked packets coming back on lo, established
// transparent sockets and, with HotspotProxy, tethered traffic to the TPROXY
// listener.
func (b *proxyBuilder) preTProxy() (Chain, bool) {
	if b.s.Mode != netengine.ModeTProxy {
		return Chain{}, false
	}
	rules := []Rule{{Matches: []Match{Mark{Mask: netengine.DNSMask, Value: netengine.DNSMark}}, Action: Return}}
	if b.divert {
		rules = append(rules, Rule{
			Family:  b.dataFamily(),
			Matches: []Match{L4Proto{Protos: tcpOnly}, SocketTransparent{}},
			MarkOr:  netengine.DataMark,
			Action:  Accept,
		})
	}
	rules = append(rules, b.loopbackTProxy(FamilyIPv4, loopback4))
	if b.v6Proxy {
		rules = append(rules, b.loopbackTProxy(FamilyIPv6, loopback6))
	}
	if b.hotspotProxy() {
		rules = append(rules, Rule{Matches: []Match{IfnameSet{Dir: DirIn, Set: SetTether}}, Action: Jump{Chain: ChainHotspotTProxy}})
	}
	return Chain{
		Name:     ChainPreTProxy,
		Hook:     HookPrerouting,
		Type:     ChainFilter,
		Priority: PriorityMangle,
		Rules:    rules,
	}, true
}

func (b *proxyBuilder) loopbackTProxy(f Family, addr netip.Addr) Rule {
	return Rule{
		Family: f,
		Matches: []Match{
			Ifname{Dir: DirIn, Names: loopback},
			Mark{Mask: netengine.DataMask, Value: netengine.DataMark},
			L4Proto{Protos: tcpUDP},
		},
		Action: TProxy{Addr: addr, Port: b.s.Ports.TProxy},
	}
}

// hotspotTProxy proxies tethered TCP and UDP that is not for this host, a
// reserved range or the hotspot subnets. The mark routes the packet to the
// local listener instead of forwarding it.
func (b *proxyBuilder) hotspotTProxy() (Chain, bool) {
	if b.s.Mode != netengine.ModeTProxy || !b.hotspotProxy() {
		return Chain{}, false
	}
	var rules []Rule
	if b.s.DNS.Enabled {
		rules = append(rules, b.dnsHotspotReturn())
	}
	rules = append(rules, b.destinationReturns()...)
	rules = append(rules, Rule{
		Family:  b.dataFamily(),
		Matches: []Match{L4Proto{Protos: tcpUDP}},
		MarkOr:  netengine.DataMark,
		Action:  TProxy{Port: b.s.Ports.TProxy},
	})
	return Chain{Name: ChainHotspotTProxy, Rules: rules}, true
}
