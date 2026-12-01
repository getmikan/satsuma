package plan

import "net/netip"

// Set is a named set whose elements can change without rebuilding the
// chains. Only the field of its Kind is used; elements are sorted and, for
// address sets, merged into non-overlapping prefixes.
type Set struct {
	Name     string
	Kind     SetKind
	UIDs     []uint32
	Ifnames  []string
	Prefixes []netip.Prefix
}
