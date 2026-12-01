package plan

// SetKind is the element type of a named set.
type SetKind uint8

const (
	SetUID SetKind = iota + 1
	SetIfname
	SetIPv4
	SetIPv6
)

func (k SetKind) String() string {
	switch k {
	case SetUID:
		return "uid"
	case SetIfname:
		return "ifname"
	case SetIPv4:
		return "ipv4"
	case SetIPv6:
		return "ipv6"
	}
	return "invalid"
}

// Family is the address family of an address set, FamilyAny otherwise.
func (k SetKind) Family() Family {
	switch k {
	case SetIPv4:
		return FamilyIPv4
	case SetIPv6:
		return FamilyIPv6
	}
	return FamilyAny
}
