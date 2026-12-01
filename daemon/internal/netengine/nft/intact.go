package nft

import (
	"bytes"
	"context"
	"fmt"
	"slices"

	"github.com/google/nftables"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Intact reports whether the kernel holds t exactly: the table, its chains
// and rules (ShapeMatches) and the elements of every set. It only reads.
func (b *Backend) Intact(ctx context.Context, t plan.Table) (bool, error) {
	same, err := b.ShapeMatches(ctx, t)
	if err != nil || !same {
		return false, err
	}
	conn, err := b.connect(ctx)
	if err != nil {
		return false, fmt.Errorf("nftables: %w", err)
	}
	table := inetTable(t.Name)
	for _, s := range t.Sets {
		got, err := conn.GetSetElements(namedSet(table, s))
		if err != nil {
			return false, fmt.Errorf("nftables: elements of %s: %w", s.Name, err)
		}
		if !sameElements(got, setElements(s)) {
			return false, nil
		}
	}
	return true, nil
}

// sameElements compares element lists whatever order the kernel dumps them
// in.
func sameElements(a, b []nftables.SetElement) bool {
	return slices.Equal(elementKeys(a), elementKeys(b))
}

func elementKeys(elems []nftables.SetElement) []string {
	keys := make([]string, len(elems))
	for i, e := range elems {
		end := byte(0)
		if e.IntervalEnd {
			end = 1
		}
		keys[i] = string(append(bytes.Clone(e.Key), end))
	}
	slices.Sort(keys)
	return keys
}
