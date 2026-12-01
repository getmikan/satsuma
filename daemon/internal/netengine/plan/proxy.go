package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

// Proxy plans satsuma_proxy and its policy routing. The mode must already be
// the effective one (netengine.EffectiveMode), so the Citrus config and the
// rules agree; ModeOff has no plan.
func Proxy(s netengine.DesiredState, caps netengine.Capabilities, backend netengine.BackendKind) (NetworkPlan, error) {
	b, err := plannedBuilder(s, caps, backend)
	if err != nil {
		return NetworkPlan{}, err
	}
	rules, routes := b.routing()
	return b.networkPlan(b.chains(), rules, routes), nil
}

// ProxyListeners plans the part of satsuma_proxy that must exist before the
// core binds its listeners: the sets and the INPUT filter that keeps the
// listener ports local. It has no policy routing and no data plane; Proxy of
// the same state replaces it with the whole table, the filter included.
func ProxyListeners(s netengine.DesiredState, caps netengine.Capabilities, backend netengine.BackendKind) (NetworkPlan, error) {
	b, err := plannedBuilder(s, caps, backend)
	if err != nil {
		return NetworkPlan{}, err
	}
	in, _ := b.filterIn()
	return b.networkPlan([]Chain{in}, nil, nil), nil
}

// plannedBuilder checks the mode against the kernel and normalizes the state.
func plannedBuilder(s netengine.DesiredState, caps netengine.Capabilities, backend netengine.BackendKind) (*proxyBuilder, error) {
	if err := checkMode(s.Mode, caps, backend); err != nil {
		return nil, err
	}
	norm, err := normalizeState(s)
	if err != nil {
		return nil, err
	}
	return newProxyBuilder(norm, caps, backend)
}

func (b *proxyBuilder) networkPlan(chains []Chain, rules []IPRule, routes []LocalRoute) NetworkPlan {
	return NetworkPlan{
		Mode:   b.s.Mode,
		IPv6:   b.v6,
		Table:  Table{Name: netengine.ProxyTableName, Sets: b.sets(), Chains: chains},
		Rules:  rules,
		Routes: routes,
	}
}

func checkMode(m netengine.Mode, caps netengine.Capabilities, backend netengine.BackendKind) error {
	if m == netengine.ModeOff {
		return invalidf("mode off has no proxy plan")
	}
	if backend != netengine.BackendNftables && backend != netengine.BackendIptables {
		return unsupportedf("no packet filter backend")
	}
	effective, err := netengine.EffectiveMode(m, caps, backend)
	if err != nil {
		return err
	}
	if effective != m {
		return unsupportedf("mode %s cannot run here, the effective mode is %s", m, effective)
	}
	return nil
}

func (b *proxyBuilder) chains() []Chain {
	builders := []func() (Chain, bool){
		b.routeOut, b.preTProxy, b.natOut, b.natPre, b.filterIn, b.filterOut,
		b.hotspotTProxy, b.hotspotRedirect, b.v6LeakChain,
	}
	var chains []Chain
	for _, build := range builders {
		if c, ok := build(); ok {
			chains = append(chains, c)
		}
	}
	return chains
}
