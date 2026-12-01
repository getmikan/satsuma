package plan

import "net/netip"

// DNAT rewrites the destination to Addr:Port; the rule must be of Addr's
// family.
type DNAT struct {
	Addr netip.Addr
	Port uint16
}

func (DNAT) isAction() {}
