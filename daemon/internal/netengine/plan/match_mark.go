package plan

// Mark matches mark & Mask == Value.
type Mark struct {
	Mask  uint32
	Value uint32
}

func (Mark) isMatch() {}
