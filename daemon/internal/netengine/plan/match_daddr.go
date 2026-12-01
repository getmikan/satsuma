package plan

import "net/netip"

// Daddr matches the destination address against prefixes of the rule's
// family.
type Daddr struct {
	Prefixes []netip.Prefix
}

func (Daddr) isMatch() {}
