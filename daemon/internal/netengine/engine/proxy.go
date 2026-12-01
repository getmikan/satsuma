package engine

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// rollbackTimeout bounds restoring the previous state after a failed
// change, even when the caller's context has already expired.
const rollbackTimeout = 10 * time.Second

// PrepareProxy puts only the listener filter of satsuma_proxy in place, so
// the core's DNS, TPROXY and REDIRECT ports stay local from the moment it
// binds them (see netengine.Engine). A proxy already applied in full carries
// the filter and is left as it is; an earlier preparation is replaced.
func (e *Engine) PrepareProxy(ctx context.Context, s netengine.DesiredState) error {
	if s.Mode == netengine.ModeOff {
		return fmt.Errorf("%w: mode off has no listeners to keep local", netengine.ErrInvalidState)
	}
	if e.applied != nil && !e.applied.listenersOnly {
		return nil
	}
	return e.applyState(ctx, s, true)
}

// ApplyProxy builds satsuma_proxy and its policy routing. The order is
// fail-open: rules and routes first (they only act on marked packets), the
// atomic table last. ModeOff is TeardownProxy.
func (e *Engine) ApplyProxy(ctx context.Context, s netengine.DesiredState) error {
	if s.Mode == netengine.ModeOff {
		return e.TeardownProxy(ctx)
	}
	return e.applyState(ctx, s, false)
}

func (e *Engine) applyState(ctx context.Context, s netengine.DesiredState, listenersOnly bool) error {
	if err := e.ensureProbed(ctx); err != nil {
		return err
	}
	p, err := e.planFor(s, listenersOnly)
	if err != nil {
		return err
	}
	comps, err := e.components()
	if err != nil {
		return err
	}
	if e.applied == nil {
		e.removeForeignProxy(ctx, comps)
	}
	return e.applyPlan(ctx, comps, appliedProxy{desired: s, plan: p, listenersOnly: listenersOnly})
}

// removeForeignProxy clears a proxy table the other backend may hold from an
// earlier run (another forced backend, an older build): two data planes
// would both mark and redirect.
func (e *Engine) removeForeignProxy(ctx context.Context, comps *components) {
	for _, t := range e.allProxyTables(comps) {
		if t.Backend() == e.backend || t.Available(ctx) != nil {
			continue
		}
		if err := t.Remove(ctx); err != nil {
			e.log.Warn("netengine: removing the proxy of the other backend failed", "backend", t.Backend(), "err", err)
		}
	}
}

func (e *Engine) applyPlan(ctx context.Context, comps *components, next appliedProxy) error {
	p := next.plan
	if err := comps.router.Apply(ctx, p.Rules, p.Routes); err != nil {
		return e.rollback(ctx, comps, fmt.Errorf("policy routing: %w", err))
	}
	if err := comps.proxyTable(e.backend, p.IPv6).Replace(ctx, p.Table); err != nil {
		return e.rollback(ctx, comps, fmt.Errorf("proxy table: %w", err))
	}
	e.applied = &next
	return nil
}

// rollback restores the last applied proxy, or no proxy at all, and returns
// cause together with any rollback failure. The previous state stays the
// engine's record even when restoring it fails: Reassert keeps putting it
// back, and the caller's retry of the new state replaces it.
func (e *Engine) rollback(ctx context.Context, comps *components, cause error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()
	var err error
	if prev := e.applied; prev != nil {
		err = comps.router.Apply(ctx, prev.plan.Rules, prev.plan.Routes)
		if err == nil {
			err = comps.proxyTable(e.backend, prev.plan.IPv6).Replace(ctx, prev.plan.Table)
		}
	} else {
		err = e.teardown(ctx, comps)
	}
	if err != nil {
		return errors.Join(cause, fmt.Errorf("rollback: %w", err))
	}
	return cause
}

// UpdateProxyDynamic follows the local addresses and the hotspot. When the
// rules stay the same, only the sets change (one nftables batch) and rules
// 8000-8003 are synced; otherwise the table is replaced. Without a proxy
// there is nothing to update: the next ApplyProxy carries the state.
func (e *Engine) UpdateProxyDynamic(ctx context.Context, d netengine.ProxyDynamic) error {
	if e.applied == nil {
		return nil
	}
	comps, err := e.components()
	if err != nil {
		return err
	}
	next := e.applied.desired
	next.LocalAddrs = d.LocalAddrs
	next.Hotspot = d.Hotspot
	listenersOnly := e.applied.listenersOnly
	p, err := e.planFor(next, listenersOnly)
	if err != nil {
		return err
	}
	record := appliedProxy{desired: next, plan: p, listenersOnly: listenersOnly}
	if !sameShape(e.applied.plan, p) {
		return e.applyPlan(ctx, comps, record)
	}
	if err := comps.router.Apply(ctx, p.Rules, p.Routes); err != nil {
		return e.rollback(ctx, comps, fmt.Errorf("policy routing: %w", err))
	}
	if err := comps.proxyTable(e.backend, p.IPv6).Update(ctx, p.Table); err != nil {
		return e.rollback(ctx, comps, fmt.Errorf("proxy sets: %w", err))
	}
	e.applied = &record
	return nil
}

// sameShape reports whether two plans differ in set elements and policy
// rules only.
func sameShape(a, b plan.NetworkPlan) bool {
	return a.Mode == b.Mode && a.IPv6 == b.IPv6 && reflect.DeepEqual(a.Table.Shape(), b.Table.Shape())
}

// TeardownProxy removes satsuma_proxy from every backend first, so marking
// and redirection stop, then the rules and routes. The guard stays.
func (e *Engine) TeardownProxy(ctx context.Context) error {
	comps, err := e.components()
	if err != nil {
		return err
	}
	err = e.teardown(ctx, comps)
	e.applied = nil
	return err
}

func (e *Engine) teardown(ctx context.Context, comps *components) error {
	tables, errs := e.proxyTables(ctx, comps)
	for _, t := range tables {
		if err := t.Remove(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	if err := comps.router.Teardown(ctx); err != nil {
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("teardown proxy: %w", err)
	}
	return nil
}

// allProxyTables is satsuma_proxy on both backends. Before a probe the
// iptables flavour covers ip6tables whenever the kernel has IPv6.
func (e *Engine) allProxyTables(comps *components) []filter.Table {
	ipv6 := comps.kernelIPv6()
	if e.probed {
		ipv6 = e.caps.IPv6 && e.caps.Ip6tablesRestore
	}
	return []filter.Table{
		comps.proxyTable(netengine.BackendNftables, ipv6),
		comps.proxyTable(netengine.BackendIptables, ipv6),
	}
}

// proxyTables are satsuma_proxy on every backend that works here: a
// teardown must also clear what another backend left behind. The backend
// holding the applied proxy failing its availability check is an error,
// since its table may still be in the kernel.
func (e *Engine) proxyTables(ctx context.Context, comps *components) ([]filter.Table, []error) {
	var (
		out  []filter.Table
		errs []error
	)
	for _, t := range e.allProxyTables(comps) {
		if err := t.Available(ctx); err != nil {
			if e.applied != nil && t.Backend() == e.backend {
				errs = append(errs, err)
			}
			continue
		}
		out = append(out, t)
	}
	return out, errs
}
