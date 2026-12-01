package plan

// GuardPlan is satsuma_guard: one base chain on filter output and, in the
// iptables flavour, the chain the locked uids jump to.
type GuardPlan struct {
	Table Table
}
