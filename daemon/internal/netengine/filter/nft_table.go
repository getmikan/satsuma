package filter

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/nft"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// NftTable is an inet table of nf_tables.
type NftTable struct {
	nft  *nft.Backend
	name string
	// counterChain is the chain whose rule counters Counters sums.
	counterChain string
}

func NewNftTable(b *nft.Backend, name, counterChain string) *NftTable {
	return &NftTable{nft: b, name: name, counterChain: counterChain}
}

func (t *NftTable) Backend() netengine.BackendKind { return netengine.BackendNftables }

func (t *NftTable) Available(ctx context.Context) error { return t.nft.Available(ctx) }

func (t *NftTable) Replace(ctx context.Context, p plan.Table) error {
	return t.nft.ReplaceTable(ctx, p)
}

func (t *NftTable) Update(ctx context.Context, p plan.Table) error { return t.nft.UpdateSets(ctx, p) }

func (t *NftTable) Matches(ctx context.Context, p plan.Table) (bool, error) {
	return t.nft.ShapeMatches(ctx, p)
}

func (t *NftTable) Intact(ctx context.Context, p plan.Table) (bool, error) {
	return t.nft.Intact(ctx, p)
}

func (t *NftTable) Remove(ctx context.Context) error { return t.nft.DeleteTable(ctx, t.name) }

func (t *NftTable) Residue(ctx context.Context) ([]string, error) {
	exists, err := t.nft.TableExists(ctx, t.name)
	if err != nil || !exists {
		return nil, err
	}
	return []string{"nftables table inet " + t.name}, nil
}

func (t *NftTable) Counters(ctx context.Context) (netengine.GuardCounters, error) {
	exists, err := t.nft.TableExists(ctx, t.name)
	if err != nil || !exists {
		return netengine.GuardCounters{}, err
	}
	packets, bytes, err := t.nft.ChainCounters(ctx, t.name, t.counterChain)
	return netengine.GuardCounters{Packets: packets, Bytes: bytes}, err
}

func (t *NftTable) Describe(ctx context.Context) (string, error) { return t.nft.Describe(ctx, t.name) }
