package plan

// Rule is a list of matches, optional statements and at most one action.
// Matches are AND-ed; a match holding several values (ranges, protocols,
// ports, names, prefixes) matches any of them.
type Rule struct {
	Family  Family
	Matches []Match
	// MarkOr is OR-ed into the packet mark (meta mark set meta mark | MarkOr).
	// The mark can never be assigned: its lower 16 bits are netd's fwmark.
	MarkOr uint32
	// Counter counts the packets that matched, after the matches.
	Counter bool
	// Action is nil when evaluation continues with the next rule.
	Action Action
}
