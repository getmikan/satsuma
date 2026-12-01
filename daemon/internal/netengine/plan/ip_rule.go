package plan

import (
	"fmt"
	"net/netip"
)

// IPRule is one policy routing rule. Exactly one selector is set: Mask
// (fwmark Mark/Mask), IIF or Dst. Exactly one of Table and Goto is set.
type IPRule struct {
	Priority int
	Family   Family
	Mark     uint32
	Mask     uint32
	IIF      string
	Dst      netip.Prefix
	Table    int
	Goto     int
}

// String renders the rule as the ip command that adds it.
func (r IPRule) String() string {
	selector := "all"
	switch {
	case r.Mask != 0:
		selector = fmt.Sprintf("fwmark %#x/%#x", r.Mark, r.Mask)
	case r.IIF != "":
		selector = "iif " + r.IIF
	case r.Dst.IsValid():
		selector = "to " + r.Dst.String()
	}
	action := fmt.Sprintf("lookup %d", r.Table)
	if r.Goto != 0 {
		action = fmt.Sprintf("goto %d", r.Goto)
	}
	return fmt.Sprintf("ip %s rule add pref %d %s %s", ipFlag(r.Family), r.Priority, selector, action)
}

func ipFlag(f Family) string {
	if f == FamilyIPv6 {
		return "-6"
	}
	return "-4"
}
