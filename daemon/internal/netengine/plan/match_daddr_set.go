package plan

// DaddrSet matches the destination address against a named IPv4 or IPv6
// set; the set kind decides the family.
type DaddrSet struct {
	Set string
}

func (DaddrSet) isMatch() {}
