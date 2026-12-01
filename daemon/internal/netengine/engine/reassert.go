package engine

import (
	"context"
	"errors"
	"fmt"
)

// Reassert puts back whatever of the last applied guard and proxy is no
// longer in the kernel: netd flushed its built-in chains, another root tool
// removed a table, a rule or a route. The guard comes first; the proxy
// routing before its table, as in ApplyProxy. It only reads while
// everything is in place, and does nothing when nothing was applied or
// after the teardowns.
func (e *Engine) Reassert(ctx context.Context) (bool, error) {
	if e.comps == nil {
		return false, nil
	}
	guardRestored, guardErr := e.comps.guard.Reassert(ctx)
	proxyRestored, proxyErr := e.reassertProxy(ctx, e.comps)
	return guardRestored || proxyRestored, errors.Join(guardErr, proxyErr)
}

func (e *Engine) reassertProxy(ctx context.Context, comps *components) (bool, error) {
	if e.applied == nil {
		return false, nil
	}
	p := e.applied.plan
	restored := false
	routingIntact, err := comps.router.Intact(ctx, p.Rules, p.Routes)
	if err != nil {
		return false, err
	}
	if !routingIntact {
		if err := comps.router.Apply(ctx, p.Rules, p.Routes); err != nil {
			return false, fmt.Errorf("restore policy routing: %w", err)
		}
		restored = true
	}
	table := comps.proxyTable(e.backend, p.IPv6)
	tableIntact, err := table.Intact(ctx, p.Table)
	if err != nil || tableIntact {
		return restored, err
	}
	if err := table.Replace(ctx, p.Table); err != nil {
		return restored, fmt.Errorf("restore proxy table: %w", err)
	}
	return true, nil
}
