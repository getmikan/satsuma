package plan

// Table is one packet filter table: satsuma_proxy or satsuma_guard in
// nftables, or the SATSUMA_* chains of the iptables fallback.
type Table struct {
	Name   string
	Sets   []Set
	Chains []Chain
}

// Chain returns the chain with the given name.
func (t Table) Chain(name string) (Chain, bool) {
	for _, c := range t.Chains {
		if c.Name == name {
			return c, true
		}
	}
	return Chain{}, false
}

// Set returns the set with the given name.
func (t Table) Set(name string) (Set, bool) {
	for _, s := range t.Sets {
		if s.Name == name {
			return s, true
		}
	}
	return Set{}, false
}

// Shape is the table without set elements: two tables with the same shape
// differ only in what UpdateSets can change in place.
func (t Table) Shape() Table {
	shape := Table{Name: t.Name, Chains: t.Chains, Sets: make([]Set, len(t.Sets))}
	for i, s := range t.Sets {
		shape.Sets[i] = Set{Name: s.Name, Kind: s.Kind}
	}
	return shape
}
