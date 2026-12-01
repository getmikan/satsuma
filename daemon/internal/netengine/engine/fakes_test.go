package engine

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/vishvananda/netns"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter/filtertest"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

type fakeProber struct {
	caps  netengine.Capabilities
	calls int
}

func (p *fakeProber) Probe(context.Context) (netengine.Capabilities, error) {
	p.calls++
	return p.caps, nil
}

type fakeRouter struct {
	log     *filtertest.Log
	rules   []plan.IPRule
	routes  []plan.LocalRoute
	fail    func(rules []plan.IPRule) error
	residue []string
}

func (r *fakeRouter) Apply(_ context.Context, rules []plan.IPRule, routes []plan.LocalRoute) error {
	r.log.Ops = append(r.log.Ops, fmt.Sprintf("router apply %d rules", len(rules)))
	if r.fail != nil {
		if err := r.fail(rules); err != nil {
			return err
		}
	}
	r.rules, r.routes = rules, routes
	return nil
}

func (r *fakeRouter) Intact(_ context.Context, rules []plan.IPRule, routes []plan.LocalRoute) (bool, error) {
	return reflect.DeepEqual(r.rules, rules) && reflect.DeepEqual(r.routes, routes), nil
}

func (r *fakeRouter) Teardown(context.Context) error {
	r.log.Ops = append(r.log.Ops, "router teardown")
	r.rules, r.routes = nil, nil
	return nil
}

func (r *fakeRouter) Residue() ([]string, error) { return r.residue, nil }

func (r *fakeRouter) Describe() (string, error) { return "policy routing: fake\n", nil }

type fakeGuard struct {
	log     *filtertest.Log
	applied []netengine.GuardState
	// lost makes the next Reassert find the guard gone and put it back.
	lost bool
}

func (g *fakeGuard) Apply(_ context.Context, s netengine.GuardState) error {
	g.log.Ops = append(g.log.Ops, "guard apply")
	g.applied = append(g.applied, s)
	return nil
}

func (g *fakeGuard) Reassert(context.Context) (bool, error) {
	if !g.lost {
		return false, nil
	}
	g.log.Ops = append(g.log.Ops, "guard restore")
	g.lost = false
	return true, nil
}

func (g *fakeGuard) Teardown(context.Context) error {
	g.log.Ops = append(g.log.Ops, "guard teardown")
	return nil
}

func (g *fakeGuard) Counters(context.Context) (netengine.GuardCounters, error) {
	return netengine.GuardCounters{Packets: 3, Bytes: 180}, nil
}

func (g *fakeGuard) Describe(context.Context) (string, error) { return "guard: fake\n", nil }

// rig is an engine over fakes that share one operation log.
type rig struct {
	engine *Engine
	log    *filtertest.Log
	prober *fakeProber
	router *fakeRouter
	guard  *fakeGuard
	nft    *filtertest.Table
	ipt    *filtertest.Table
}

func newRig(caps netengine.Capabilities, forced netengine.BackendKind) *rig {
	log := &filtertest.Log{}
	r := &rig{
		log:    log,
		prober: &fakeProber{caps: caps},
		router: &fakeRouter{log: log},
		guard:  &fakeGuard{log: log},
		nft:    &filtertest.Table{Kind: netengine.BackendNftables, Log: log},
		ipt:    &filtertest.Table{Kind: netengine.BackendIptables, Log: log},
	}
	comps := &components{
		prober: r.prober,
		router: r.router,
		guard:  r.guard,
		proxyTable: func(kind netengine.BackendKind, _ bool) filter.Table {
			if kind == netengine.BackendIptables {
				return r.ipt
			}
			return r.nft
		},
		kernelIPv6: func() bool { return true },
	}
	opts := netengine.Options{Backend: forced, Logger: slog.New(slog.DiscardHandler)}
	r.engine = newEngine(opts, target{netns: netns.None()})
	r.engine.comps = comps
	return r
}
