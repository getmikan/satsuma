package iptables

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Intact reports whether the kernel holds the owner's chains of t: every
// chain with as many rules as planned, exactly one plain jump into each base
// chain from its built-in chain, and no other chain of the owner. netd
// flushes its built-in chains when it restarts, which drops the jumps but
// keeps the chains. It only reads: one iptables-save per family.
func (b *Backend) Intact(ctx context.Context, t plan.Table, owner Owner, withIPv6 bool) (bool, error) {
	for _, fam := range families(withIPv6) {
		chains, err := b.render(ctx, t, owner, fam)
		if err != nil {
			return false, err
		}
		current, err := b.save(ctx, fam, false)
		if err != nil {
			return false, err
		}
		for _, table := range owner.tables() {
			if !tableIntact(chainsIn(chains, table), current[table], owner) {
				return false, nil
			}
		}
	}
	return true, nil
}

func tableIntact(want []renderedChain, cur *saveTable, owner Owner) bool {
	if cur == nil {
		cur = &saveTable{}
	}
	if !sameChains(want, cur, owner) {
		return false
	}
	deletions, present := jumpChanges(want, cur.jumpsInto(owner))
	if len(deletions) > 0 {
		return false
	}
	for _, c := range want {
		if c.hook != "" && !present[c.name] {
			return false
		}
	}
	return true
}

// sameChains reports whether the owner has exactly the wanted chains, each
// with its number of rules.
func sameChains(want []renderedChain, cur *saveTable, owner Owner) bool {
	owned := cur.ownedChains(owner)
	if len(owned) != len(want) {
		return false
	}
	declared := make(map[string]bool, len(owned))
	for _, name := range owned {
		declared[name] = true
	}
	counts := cur.ruleCounts()
	for _, c := range want {
		if !declared[c.name] || counts[c.name] != len(c.lines) {
			return false
		}
	}
	return true
}
