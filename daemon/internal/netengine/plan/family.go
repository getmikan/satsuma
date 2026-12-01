package plan

// Family restricts a rule or a set to one address family.
type Family uint8

const (
	// FamilyAny matches IPv4 and IPv6 alike.
	FamilyAny Family = iota
	FamilyIPv4
	FamilyIPv6
)

func (f Family) String() string {
	switch f {
	case FamilyIPv4:
		return "ipv4"
	case FamilyIPv6:
		return "ipv6"
	}
	return "any"
}
