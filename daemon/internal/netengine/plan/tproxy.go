package plan

import "net/netip"

// TProxy assigns the packet to the transparent listener on Port and accepts
// it. An invalid Addr means the address of the incoming interface, for both
// families; a valid one restricts the rule to its family.
type TProxy struct {
	Addr netip.Addr
	Port uint16
}

func (TProxy) isAction() {}
