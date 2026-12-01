package plan

// DPort matches the transport destination port. A rule using it must match
// L4Proto first.
type DPort struct {
	Ports []uint16
}

func (DPort) isMatch() {}
