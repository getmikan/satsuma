// Package filter puts one Satsuma table (satsuma_proxy or satsuma_guard) on
// a packet filter backend behind one interface, so the engine and the guard
// treat nftables and the iptables fallback alike.
package filter

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Table is one Satsuma table on one backend.
type Table interface {
	Backend() netengine.BackendKind
	// Available reports whether the backend works on this kernel at all.
	Available(ctx context.Context) error
	// Replace creates the table or replaces it as one transaction.
	Replace(ctx context.Context, t plan.Table) error
	// Update reaches t when only set elements changed: nftables refills the
	// sets in one batch, iptables regenerates the chains.
	Update(ctx context.Context, t plan.Table) error
	// Matches reports whether the kernel already holds t's chains and rules,
	// so Update is enough.
	Matches(ctx context.Context, t plan.Table) (bool, error)
	// Intact reports whether the kernel holds t exactly, hooks included (for
	// iptables the jumps from the built-in chains). It only reads.
	Intact(ctx context.Context, t plan.Table) (bool, error)
	// Remove deletes the table; removing an absent table is not an error.
	Remove(ctx context.Context) error
	// Residue lists what of the table is in the kernel, one item each.
	Residue(ctx context.Context) ([]string, error)
	// Counters sums the counters of the table's counting chain.
	Counters(ctx context.Context) (netengine.GuardCounters, error)
	// Describe renders the table with its name, or nothing when it is
	// absent: diagnostics grep for the name to tell whether it exists.
	Describe(ctx context.Context) (string, error)
}
