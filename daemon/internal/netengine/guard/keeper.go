// Package guard keeps the Anti-Leak Lock (satsuma_guard) in the kernel. It
// never touches satsuma_proxy and needs no full probe, so "satsumad
// early-guard" can raise it in post-fs-data, before Zygote.
package guard

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Keeper applies the guard to nftables, falling back to iptables-restore,
// or to the one backend the options force.
type Keeper struct {
	// tables are the backends in order of preference.
	tables []filter.Table
	log    *slog.Logger
	// active is where this process put the guard last; nil until then.
	active filter.Table
	// want is the guard last requested; nil when it is off. It is kept even
	// when applying it failed, so Reassert retries it.
	want *netengine.GuardState
	// applied is true once want is fully in the kernel on active. A failure,
	// even a half one (the iptables IPv4 run succeeded and the IPv6 run did
	// not), leaves it false.
	applied bool
}

// NewKeeper uses tables in the given order: the first that works holds the
// guard.
func NewKeeper(log *slog.Logger, tables ...filter.Table) *Keeper {
	return &Keeper{tables: tables, log: log}
}

// Apply creates or updates the guard; Enabled=false removes it. When only
// the sets changed, nftables refills them in one batch and keeps the rules
// and their counters. An invalid state changes nothing.
func (k *Keeper) Apply(ctx context.Context, g netengine.GuardState) error {
	if !g.Enabled {
		return k.Teardown(ctx)
	}
	// Validate before replacing the request; the checks are the same for
	// every backend.
	if _, err := plan.Guard(g, netengine.BackendNftables); err != nil {
		return err
	}
	want := cloneGuard(g)
	k.want, k.applied = &want, false
	return k.applyWanted(ctx)
}

func (k *Keeper) applyWanted(ctx context.Context) error {
	var errs []error
	for _, t := range k.tables {
		p, err := plan.Guard(*k.want, t.Backend())
		if err != nil {
			return err
		}
		if err := applyTo(ctx, t, p.Table); err != nil {
			k.log.Warn("guard backend failed", "backend", t.Backend(), "err", err)
			errs = append(errs, err)
			continue
		}
		k.settle(ctx, t)
		k.applied = true
		return nil
	}
	return fmt.Errorf("guard: no backend could apply it: %w", errors.Join(errs...))
}

// Reassert puts the requested guard back when it is not fully in the kernel:
// an apply that failed or half failed, a table, chain or set changed by
// someone else, a jump flushed by netd. It only reads while the guard is
// intact and reports whether it applied anything.
func (k *Keeper) Reassert(ctx context.Context) (bool, error) {
	if k.want == nil {
		return false, nil
	}
	if k.applied {
		p, err := plan.Guard(*k.want, k.active.Backend())
		if err != nil {
			return false, err
		}
		intact, err := k.active.Intact(ctx, p.Table)
		if err != nil || intact {
			return false, err
		}
	}
	if err := k.applyWanted(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// cloneGuard copies the lists, so the request kept for Reassert cannot change
// under it.
func cloneGuard(g netengine.GuardState) netengine.GuardState {
	g.LockedUIDs = slices.Clone(g.LockedUIDs)
	g.HomeOKUIDs = slices.Clone(g.HomeOKUIDs)
	g.TrustedHomeIfaces = slices.Clone(g.TrustedHomeIfaces)
	g.ActiveTunIfaces = slices.Clone(g.ActiveTunIfaces)
	return g
}

func applyTo(ctx context.Context, t filter.Table, table plan.Table) error {
	same, err := t.Matches(ctx, table)
	if err != nil {
		return err
	}
	if same {
		return t.Update(ctx, table)
	}
	return t.Replace(ctx, table)
}

// settle records the backend holding the guard. The first time, and after a
// switch, it removes a guard another backend still holds, e.g. one raised by
// early-guard while nftables was unusable: two guards would keep stale uids
// locked.
func (k *Keeper) settle(ctx context.Context, t filter.Table) {
	if k.active == t {
		return
	}
	k.active = t
	for _, other := range k.tables {
		if other == t || other.Available(ctx) != nil {
			continue
		}
		if err := other.Remove(ctx); err != nil {
			k.log.Warn("guard: removing the guard of the other backend failed", "backend", other.Backend(), "err", err)
		}
	}
}

// Teardown removes the guard from every backend that works here. A backend
// that stopped working while holding the guard is an error: the guard may
// still be in the kernel. Reassert does nothing afterwards.
func (k *Keeper) Teardown(ctx context.Context) error {
	k.want, k.applied = nil, false
	var errs []error
	for _, t := range k.tables {
		if err := t.Available(ctx); err != nil {
			if t == k.active {
				errs = append(errs, err)
			}
			continue
		}
		if err := t.Remove(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	k.active = nil
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("guard: teardown: %w", err)
	}
	return nil
}

// Counters reads the reject counters of the backend holding the guard.
func (k *Keeper) Counters(ctx context.Context) (netengine.GuardCounters, error) {
	t, err := k.holder(ctx)
	if err != nil || t == nil {
		return netengine.GuardCounters{}, err
	}
	return t.Counters(ctx)
}

// holder is the backend this process applied the guard to or, in a fresh
// process, the first one that has guard residue.
func (k *Keeper) holder(ctx context.Context) (filter.Table, error) {
	if k.active != nil {
		return k.active, nil
	}
	for _, t := range k.tables {
		if t.Available(ctx) != nil {
			continue
		}
		residue, err := t.Residue(ctx)
		if err != nil {
			return nil, err
		}
		if len(residue) > 0 {
			return t, nil
		}
	}
	return nil, nil
}

// Describe renders the guard of every backend that holds it, or "guard
// table: none".
func (k *Keeper) Describe(ctx context.Context) (string, error) {
	return filter.DescribeAll(ctx, "guard", k.tables)
}
