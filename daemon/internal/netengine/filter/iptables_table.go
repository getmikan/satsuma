package filter

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// IptablesTable is the SATSUMA_* chains of one owner in iptables and, when
// ipv6 is set, ip6tables.
type IptablesTable struct {
	ipt *iptables.Backend
	// name is the nftables table these chains stand in for, so diagnostics
	// name satsuma_proxy and satsuma_guard on either backend.
	name  string
	owner iptables.Owner
	ipv6  bool
}

func NewIptablesTable(b *iptables.Backend, name string, owner iptables.Owner, ipv6 bool) *IptablesTable {
	return &IptablesTable{ipt: b, name: name, owner: owner, ipv6: ipv6}
}

func (t *IptablesTable) Backend() netengine.BackendKind { return netengine.BackendIptables }

func (t *IptablesTable) Available(context.Context) error { return t.ipt.Available() }

func (t *IptablesTable) Replace(ctx context.Context, p plan.Table) error {
	return t.ipt.ApplyTable(ctx, p, t.owner, t.ipv6)
}

// Update regenerates the chains: iptables has no sets, their elements are
// expanded into rules.
func (t *IptablesTable) Update(ctx context.Context, p plan.Table) error { return t.Replace(ctx, p) }

// Matches is always false: comparing would cost the same iptables-save runs
// as regenerating the chains.
func (t *IptablesTable) Matches(context.Context, plan.Table) (bool, error) { return false, nil }

func (t *IptablesTable) Intact(ctx context.Context, p plan.Table) (bool, error) {
	return t.ipt.Intact(ctx, p, t.owner, t.ipv6)
}

func (t *IptablesTable) Remove(ctx context.Context) error {
	return t.ipt.RemoveChains(ctx, t.owner, t.ipv6)
}

func (t *IptablesTable) Residue(ctx context.Context) ([]string, error) {
	return t.ipt.Residue(ctx, t.owner, t.ipv6)
}

// Counters sums the REJECT counters of every chain of the owner.
func (t *IptablesTable) Counters(ctx context.Context) (netengine.GuardCounters, error) {
	packets, bytes, err := t.ipt.RejectCounters(ctx, t.owner, t.ipv6)
	return netengine.GuardCounters{Packets: packets, Bytes: bytes}, err
}

// Describe names the table only when some of its chains exist.
func (t *IptablesTable) Describe(ctx context.Context) (string, error) {
	text, err := t.ipt.Describe(ctx, t.owner, t.ipv6)
	if err != nil || text == "" {
		return "", err
	}
	return t.name + " (iptables chains):\n" + text, nil
}
