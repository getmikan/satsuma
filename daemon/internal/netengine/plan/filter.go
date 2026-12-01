package plan

import (
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// filterIn keeps the Citrus listeners local: only lo and, with HotspotProxy,
// the tether interfaces reach them.
func (b *proxyBuilder) filterIn() (Chain, bool) {
	ports := []uint16{b.s.Ports.DNS, b.s.Ports.TProxy, b.s.Ports.Redir}
	slices.Sort(ports)
	listeners := []Match{L4Proto{Protos: tcpUDP}, DPort{Ports: slices.Compact(ports)}}
	rules := []Rule{{Matches: append(slices.Clone(listeners), Ifname{Dir: DirIn, Names: loopback}), Action: Accept}}
	if b.hotspotProxy() {
		rules = append(rules, Rule{Matches: append(slices.Clone(listeners), IfnameSet{Dir: DirIn, Set: SetTether}), Action: Accept})
	}
	rules = append(rules, Rule{Matches: listeners, Action: Drop})
	return Chain{
		Name:     ChainFilterIn,
		Hook:     HookInput,
		Type:     ChainFilter,
		Priority: PriorityFilter,
		Rules:    rules,
	}, true
}

// filterOut rejects what must not leave the device: DoT so Private DNS falls
// back to port 53, QUIC of proxied apps in REDIRECT mode so they fall back to
// TCP, and IPv6 of proxied apps when the data plane does not carry it.
func (b *proxyBuilder) filterOut() (Chain, bool) {
	rules := []Rule{selfBypass()}
	if b.s.DNS.RejectDoT853 {
		rules = append(rules, Rule{
			Matches: []Match{L4Proto{Protos: tcpOnly}, DPort{Ports: []uint16{portDoT}}},
			Action:  Reject{With: RejectTCPReset},
		})
	}
	if b.s.Mode == netengine.ModeRedirect && len(b.scope) > 0 {
		rules = append(rules, Rule{
			Family:  b.dataFamily(),
			Matches: []Match{b.scopeMatch(), L4Proto{Protos: udpOnly}, DPort{Ports: []uint16{portQUIC}}},
			Action:  Reject{With: RejectPortUnreachable},
		})
	}
	if b.v6Leak {
		rules = append(rules, Rule{Family: FamilyIPv6, Matches: []Match{b.scopeMatch()}, Action: Jump{Chain: ChainV6Leak}})
	}
	return withEffect(Chain{
		Name:     ChainFilterOut,
		Hook:     HookOutput,
		Type:     ChainFilter,
		Priority: PriorityFilter,
		Rules:    rules,
	})
}

// v6LeakChain rejects IPv6 of the proxied app uids on every interface except
// lo and the excluded ones. Apps outside the scope keep their IPv6, and
// system uids never reach it, so IMS, VoLTE and VoWiFi keep theirs too.
func (b *proxyBuilder) v6LeakChain() (Chain, bool) {
	if !b.v6Leak {
		return Chain{}, false
	}
	allowed := append(slices.Clone(loopback), b.s.IPv6.ExcludeIfaces...)
	if b.s.Mode.UsesTun() && b.s.TunDevice != "" {
		allowed = append(allowed, b.s.TunDevice)
	}
	var rules []Rule
	for _, name := range allowed {
		rules = append(rules, Rule{Matches: []Match{Ifname{Dir: DirOut, Names: []string{name}}}, Action: Return})
	}
	// TCP gets a reset: connect() ignores the dropped SYN and the ICMPv6
	// error is rate-limited, so without it apps would wait for a timeout
	// instead of falling back to IPv4 at once.
	rules = append(rules,
		Rule{Matches: []Match{L4Proto{Protos: tcpOnly}}, Action: Reject{With: RejectTCPReset}},
		Rule{Action: Reject{With: RejectAdminProhibited}})
	return Chain{Name: ChainV6Leak, Rules: rules}, true
}
