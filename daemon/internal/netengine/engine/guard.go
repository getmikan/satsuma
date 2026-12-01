package engine

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// ApplyGuardOnly creates or updates satsuma_guard and nothing else, without
// a probe: nftables first, iptables-restore when nftables fails.
func (e *Engine) ApplyGuardOnly(ctx context.Context, g netengine.GuardState) error {
	comps, err := e.components()
	if err != nil {
		return err
	}
	return comps.guard.Apply(ctx, g)
}

// TeardownGuard removes satsuma_guard from every backend.
func (e *Engine) TeardownGuard(ctx context.Context) error {
	comps, err := e.components()
	if err != nil {
		return err
	}
	return comps.guard.Teardown(ctx)
}

// GuardCounters reads the reject counters of satsuma_guard.
func (e *Engine) GuardCounters(ctx context.Context) (netengine.GuardCounters, error) {
	comps, err := e.components()
	if err != nil {
		return netengine.GuardCounters{}, err
	}
	return comps.guard.Counters(ctx)
}
