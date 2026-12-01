package plan

// Ifname matches the interface name; a trailing '*' matches a name prefix.
type Ifname struct {
	Dir   Direction
	Names []string
}

func (Ifname) isMatch() {}
