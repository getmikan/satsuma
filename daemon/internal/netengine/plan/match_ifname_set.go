package plan

// IfnameSet matches the interface name against a named set of exact names.
type IfnameSet struct {
	Dir Direction
	Set string
}

func (IfnameSet) isMatch() {}
