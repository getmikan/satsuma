package plan

// SkUIDSet matches the socket owner uid against a named uid set; Invert
// matches uids outside the set.
type SkUIDSet struct {
	Set    string
	Invert bool
}

func (SkUIDSet) isMatch() {}
