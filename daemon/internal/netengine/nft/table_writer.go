package nft

import (
	"fmt"

	"github.com/google/nftables"
	"github.com/google/nftables/binaryutil"
	"github.com/google/nftables/expr"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// tableWriter queues one plan table into a netlink batch: sets first, then
// every chain, then the rules, so jumps and lookups resolve inside the batch.
type tableWriter struct {
	conn   *nftables.Conn
	table  *nftables.Table
	plan   plan.Table
	sets   map[string]*nftables.Set
	chains map[string]*nftables.Chain
	// nextSetID numbers the sets of the batch; anonymous sets are found by it.
	nextSetID uint32
}

func newTableWriter(conn *nftables.Conn, t plan.Table) *tableWriter {
	return &tableWriter{
		conn:   conn,
		table:  &nftables.Table{Name: t.Name, Family: nftables.TableFamilyINet},
		plan:   t,
		sets:   make(map[string]*nftables.Set),
		chains: make(map[string]*nftables.Chain),
	}
}

func (w *tableWriter) setID() uint32 {
	w.nextSetID++
	return w.nextSetID
}

// writeAll queues the whole table; the caller has already queued the table
// itself (and its deletion when replacing).
func (w *tableWriter) writeAll() error {
	for _, s := range w.plan.Sets {
		if err := w.addNamedSet(s); err != nil {
			return err
		}
	}
	for _, c := range w.plan.Chains {
		w.addChain(c)
	}
	for _, c := range w.plan.Chains {
		for _, r := range c.Rules {
			if err := w.addRule(c, r); err != nil {
				return fmt.Errorf("chain %s: %w", c.Name, err)
			}
		}
	}
	return nil
}

func (w *tableWriter) addNamedSet(s plan.Set) error {
	set := namedSet(w.table, s)
	set.ID = w.setID()
	if err := w.conn.AddSet(set, setElements(s)); err != nil {
		return fmt.Errorf("set %s: %w", s.Name, err)
	}
	w.sets[s.Name] = set
	return nil
}

// namedSet describes a plan set without elements.
func namedSet(t *nftables.Table, s plan.Set) *nftables.Set {
	set := &nftables.Set{Table: t, Name: s.Name}
	switch s.Kind {
	case plan.SetUID:
		set.KeyType = nftables.TypeUID
		set.KeyByteOrder = binaryutil.NativeEndian
	case plan.SetIfname:
		set.KeyType = nftables.TypeIFName
	case plan.SetIPv4:
		set.KeyType = nftables.TypeIPAddr
		set.Interval = true
	case plan.SetIPv6:
		set.KeyType = nftables.TypeIP6Addr
		set.Interval = true
	}
	return set
}

func setElements(s plan.Set) []nftables.SetElement {
	switch s.Kind {
	case plan.SetUID:
		elems := make([]nftables.SetElement, len(s.UIDs))
		for i, uid := range s.UIDs {
			elems[i] = nftables.SetElement{Key: nativeU32(uid)}
		}
		return elems
	case plan.SetIfname:
		elems := make([]nftables.SetElement, len(s.Ifnames))
		for i, name := range s.Ifnames {
			elems[i] = nftables.SetElement{Key: ifnameKey(name)}
		}
		return elems
	}
	return addrIntervalElements(prefixRanges(s.Prefixes))
}

func (w *tableWriter) addChain(c plan.Chain) {
	chain := &nftables.Chain{Name: c.Name, Table: w.table}
	if c.Base() {
		policy := nftables.ChainPolicyAccept
		chain.Hooknum = chainHook(c.Hook)
		chain.Priority = nftables.ChainPriorityRef(nftables.ChainPriority(c.Priority))
		chain.Type = chainType(c.Type)
		chain.Policy = &policy
	}
	w.chains[c.Name] = w.conn.AddChain(chain)
}

func chainHook(h plan.Hook) *nftables.ChainHook {
	switch h {
	case plan.HookPrerouting:
		return nftables.ChainHookPrerouting
	case plan.HookInput:
		return nftables.ChainHookInput
	}
	return nftables.ChainHookOutput
}

func chainType(t plan.ChainType) nftables.ChainType {
	switch t {
	case plan.ChainRoute:
		return nftables.ChainTypeRoute
	case plan.ChainNAT:
		return nftables.ChainTypeNAT
	}
	return nftables.ChainTypeFilter
}

func (w *tableWriter) addRule(c plan.Chain, r plan.Rule) error {
	exprs, err := w.ruleExprs(r)
	if err != nil {
		return err
	}
	text, err := RenderRule(w.plan, r)
	if err != nil {
		return err
	}
	w.conn.AddRule(&nftables.Rule{
		Table:    w.table,
		Chain:    w.chains[c.Name],
		Exprs:    exprs,
		UserData: encodeComment(text),
	})
	return nil
}

// anonymousSetName is the template the kernel numbers anonymous sets from.
// The library only fills it in when it picks the set ID itself, and the
// writer numbers the sets of a batch on its own.
const anonymousSetName = "__set%d"

// anonymousSet queues a constant set private to one rule and returns the
// lookup that matches register 1 against it. The lookup finds the set by its
// ID within the batch, since the kernel renames it.
func (w *tableWriter) anonymousSet(key nftables.SetDatatype, interval bool, elems []nftables.SetElement) (expr.Any, error) {
	set := &nftables.Set{
		Table:     w.table,
		Name:      anonymousSetName,
		Anonymous: true,
		Constant:  true,
		Interval:  interval,
		KeyType:   key,
		ID:        w.setID(),
	}
	if err := w.conn.AddSet(set, elems); err != nil {
		return nil, fmt.Errorf("anonymous set: %w", err)
	}
	return &expr.Lookup{SourceRegister: regData, SetName: set.Name, SetID: set.ID}, nil
}

// lookupNamed matches register 1 against a named set of the table.
func (w *tableWriter) lookupNamed(name string, invert bool) (expr.Any, error) {
	set, ok := w.sets[name]
	if !ok {
		return nil, fmt.Errorf("unknown set %q", name)
	}
	return &expr.Lookup{SourceRegister: regData, SetName: set.Name, SetID: set.ID, Invert: invert}, nil
}
