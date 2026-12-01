package plan

// natOut DNATs the DNS plane to the DNS listener and, in REDIRECT and mixed
// modes, redirects proxied TCP to the redir listener.
func (b *proxyBuilder) natOut() (Chain, bool) {
	rules := []Rule{selfBypass()}
	if b.s.DNS.Enabled {
		rules = append(rules, b.dnsDNATRules()...)
	}
	if b.redirects() && len(b.scope) > 0 {
		rules = append(rules, b.destinationReturns()...)
		rules = append(rules, Rule{
			Family:  b.dataFamily(),
			Matches: []Match{b.scopeMatch(), L4Proto{Protos: tcpOnly}},
			Action:  Redirect{Port: b.s.Ports.Redir},
		})
	}
	return withEffect(Chain{
		Name:     ChainNATOut,
		Hook:     HookOutput,
		Type:     ChainNAT,
		Priority: PriorityDstNAT,
		Rules:    b.natRules(rules),
	})
}

// natPre redirects tethered DNS and, in REDIRECT and mixed modes, tethered
// TCP when the hotspot is proxied.
func (b *proxyBuilder) natPre() (Chain, bool) {
	if !b.hotspotProxy() {
		return Chain{}, false
	}
	var rules []Rule
	if b.s.DNS.Enabled {
		rules = append(rules, b.dnsHotspotRedirect())
	}
	if b.redirects() {
		rules = append(rules, Rule{Matches: []Match{IfnameSet{Dir: DirIn, Set: SetTether}}, Action: Jump{Chain: ChainHotspotRedirect}})
	}
	rules = b.natRules(rules)
	if len(rules) == 0 {
		return Chain{}, false
	}
	return Chain{
		Name:     ChainNATPre,
		Hook:     HookPrerouting,
		Type:     ChainNAT,
		Priority: PriorityDstNAT,
		Rules:    rules,
	}, true
}

func (b *proxyBuilder) hotspotRedirect() (Chain, bool) {
	if !b.hotspotProxy() || !b.redirects() {
		return Chain{}, false
	}
	rules := b.destinationReturns()
	rules = append(rules, Rule{
		Family:  b.dataFamily(),
		Matches: []Match{L4Proto{Protos: tcpOnly}},
		Action:  Redirect{Port: b.s.Ports.Redir},
	})
	return Chain{Name: ChainHotspotRedirect, Rules: b.natRules(rules)}, true
}
