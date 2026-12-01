package plan

// Jump continues in a regular chain of the same table and comes back on
// Return.
type Jump struct {
	Chain string
}

func (Jump) isAction() {}
