package plan

import "fmt"

// LocalRoute is "local default dev lo" in a routing table: marked packets
// that look it up are delivered to this host.
type LocalRoute struct {
	Family Family
	Table  int
}

// String renders the route as the ip command that adds it.
func (r LocalRoute) String() string {
	dst := "0.0.0.0/0"
	if r.Family == FamilyIPv6 {
		dst = "::/0"
	}
	return fmt.Sprintf("ip %s route add local %s dev %s table %d", ipFlag(r.Family), dst, LoopbackIface, r.Table)
}
