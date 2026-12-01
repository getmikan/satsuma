// Package nft renders plan tables into nf_tables over netlink (every change
// is one atomic batch) and into nft text for diagnostics and golden tests.
package nft

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/nftables"
	"github.com/google/nftables/expr"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Backend programs inet tables of nf_tables.
type Backend struct {
	// connect opens the connection of one operation; tests record batches.
	connect func(ctx context.Context) (*nftables.Conn, error)
}

func NewBackend(d Dialer) *Backend { return &Backend{connect: d.conn} }

func inetTable(name string) *nftables.Table {
	return &nftables.Table{Name: name, Family: nftables.TableFamilyINet}
}

// ReplaceTable creates the table or replaces it atomically: one batch
// deletes the old table and builds the new one, so packets see either.
func (b *Backend) ReplaceTable(ctx context.Context, t plan.Table) error {
	conn, err := b.connect(ctx)
	if err != nil {
		return fmt.Errorf("nftables: %w", err)
	}
	w := newTableWriter(conn, t)
	// Adding before deleting makes the deletion valid when the table is new.
	conn.AddTable(w.table)
	conn.DelTable(w.table)
	conn.AddTable(w.table)
	if err := w.writeAll(); err != nil {
		return fmt.Errorf("nftables: table %s: %w", t.Name, err)
	}
	if err := conn.Flush(); err != nil {
		return fmt.Errorf("nftables: replace table %s: %w", t.Name, err)
	}
	return nil
}

// UpdateSets replaces the elements of every set of t in one batch (flush
// and add); chains and rules stay untouched, and so do their counters.
func (b *Backend) UpdateSets(ctx context.Context, t plan.Table) error {
	conn, err := b.connect(ctx)
	if err != nil {
		return fmt.Errorf("nftables: %w", err)
	}
	table := inetTable(t.Name)
	for _, s := range t.Sets {
		set := namedSet(table, s)
		conn.FlushSet(set)
		elems := setElements(s)
		if len(elems) == 0 {
			continue
		}
		if err := conn.SetAddElements(set, elems); err != nil {
			return fmt.Errorf("nftables: set %s: %w", s.Name, err)
		}
	}
	if err := conn.Flush(); err != nil {
		return fmt.Errorf("nftables: update sets of %s: %w", t.Name, err)
	}
	return nil
}

// DeleteTable removes the table if it exists.
func (b *Backend) DeleteTable(ctx context.Context, name string) error {
	conn, err := b.connect(ctx)
	if err != nil {
		return fmt.Errorf("nftables: %w", err)
	}
	table := inetTable(name)
	conn.AddTable(table)
	conn.DelTable(table)
	if err := conn.Flush(); err != nil {
		return fmt.Errorf("nftables: delete table %s: %w", name, err)
	}
	return nil
}

// Available reports whether nf_tables answers at all.
func (b *Backend) Available(ctx context.Context) error {
	_, err := b.inetTables(ctx)
	return err
}

// TableExists reports whether the inet table is in the kernel.
func (b *Backend) TableExists(ctx context.Context, name string) (bool, error) {
	tables, err := b.inetTables(ctx)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(tables, func(t *nftables.Table) bool { return t.Name == name }), nil
}

func (b *Backend) inetTables(ctx context.Context) ([]*nftables.Table, error) {
	conn, err := b.connect(ctx)
	if err != nil {
		return nil, fmt.Errorf("nftables: %w", err)
	}
	tables, err := conn.ListTablesOfFamily(nftables.TableFamilyINet)
	if err != nil {
		return nil, fmt.Errorf("nftables: list tables: %w", err)
	}
	return tables, nil
}

// ShapeMatches reports whether the kernel holds t with the same chains and
// rules (compared through the rule comments) and all of its sets, so that
// UpdateSets is enough to reach t.
func (b *Backend) ShapeMatches(ctx context.Context, t plan.Table) (bool, error) {
	if ok, err := b.TableExists(ctx, t.Name); err != nil || !ok {
		return false, err
	}
	conn, err := b.connect(ctx)
	if err != nil {
		return false, fmt.Errorf("nftables: %w", err)
	}
	if ok, err := setsPresent(conn, t); err != nil || !ok {
		return false, err
	}
	if ok, err := chainsPresent(conn, t); err != nil || !ok {
		return false, err
	}
	for _, c := range t.Chains {
		ok, err := chainMatches(conn, t, c)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// chainsPresent reports whether the table has exactly the planned chains.
func chainsPresent(conn *nftables.Conn, t plan.Table) (bool, error) {
	chains, err := tableChains(conn, t.Name)
	if err != nil {
		return false, err
	}
	var got, want []string
	for _, c := range chains {
		got = append(got, c.Name)
	}
	for _, c := range t.Chains {
		want = append(want, c.Name)
	}
	slices.Sort(got)
	slices.Sort(want)
	return slices.Equal(got, want), nil
}

// tableChains lists the chains of one inet table in creation order.
func tableChains(conn *nftables.Conn, table string) ([]*nftables.Chain, error) {
	all, err := conn.ListChainsOfTableFamily(nftables.TableFamilyINet)
	if err != nil {
		return nil, fmt.Errorf("nftables: list chains: %w", err)
	}
	var out []*nftables.Chain
	for _, c := range all {
		if c.Table != nil && c.Table.Name == table {
			out = append(out, c)
		}
	}
	return out, nil
}

func setsPresent(conn *nftables.Conn, t plan.Table) (bool, error) {
	sets, err := conn.GetSets(inetTable(t.Name))
	if err != nil {
		return false, fmt.Errorf("nftables: list sets of %s: %w", t.Name, err)
	}
	for _, want := range t.Sets {
		kind := namedSet(nil, want).KeyType.GetNFTMagic()
		found := slices.ContainsFunc(sets, func(s *nftables.Set) bool {
			return s.Name == want.Name && s.KeyType.GetNFTMagic() == kind
		})
		if !found {
			return false, nil
		}
	}
	return true, nil
}

func chainMatches(conn *nftables.Conn, t plan.Table, c plan.Chain) (bool, error) {
	rules, err := conn.GetRules(inetTable(t.Name), &nftables.Chain{Name: c.Name})
	if err != nil {
		return false, fmt.Errorf("nftables: rules of %s/%s: %w", t.Name, c.Name, err)
	}
	if len(rules) != len(c.Rules) {
		return false, nil
	}
	for i, r := range c.Rules {
		text, err := RenderRule(t, r)
		if err != nil {
			return false, err
		}
		got, _ := decodeComment(rules[i].UserData)
		if got != truncateComment(text) {
			return false, nil
		}
	}
	return true, nil
}

// ChainCounters sums the counters of every rule of a chain.
func (b *Backend) ChainCounters(ctx context.Context, table, chain string) (packets, bytes uint64, err error) {
	conn, err := b.connect(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("nftables: %w", err)
	}
	rules, err := conn.GetRules(inetTable(table), &nftables.Chain{Name: chain})
	if err != nil {
		return 0, 0, fmt.Errorf("nftables: rules of %s/%s: %w", table, chain, err)
	}
	for _, r := range rules {
		for _, e := range r.Exprs {
			if c, ok := e.(*expr.Counter); ok {
				packets += c.Packets
				bytes += c.Bytes
			}
		}
	}
	return packets, bytes, nil
}
