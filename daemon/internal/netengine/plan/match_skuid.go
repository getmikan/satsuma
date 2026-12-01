package plan

// SkUID matches the uid owning the local socket against inclusive ranges.
// Packets without a local socket never match.
type SkUID struct {
	Ranges []UIDRange
}

func (SkUID) isMatch() {}
