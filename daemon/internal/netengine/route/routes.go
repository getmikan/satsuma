package route

import (
	"net"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// localRoute is "local default dev lo table N".
func localRoute(r plan.LocalRoute, loIndex int) *netlink.Route {
	family := addressFamily(r.Family)
	return &netlink.Route{
		LinkIndex: loIndex,
		Dst:       defaultDst(family),
		Table:     r.Table,
		Type:      unix.RTN_LOCAL,
		Scope:     netlink.SCOPE_HOST,
		Family:    family,
	}
}

func defaultDst(family int) *net.IPNet {
	if family == unix.AF_INET6 {
		return &net.IPNet{IP: net.IPv6zero, Mask: net.CIDRMask(0, 8*net.IPv6len)}
	}
	return &net.IPNet{IP: net.IPv4zero.To4(), Mask: net.CIDRMask(0, 8*net.IPv4len)}
}

// wantedRoute reports whether a kernel route of our tables is one of the
// planned local default routes.
func wantedRoute(want []plan.LocalRoute, have netlink.Route) bool {
	if have.Type != unix.RTN_LOCAL || (have.Dst != nil && !isDefault(have.Dst)) {
		return false
	}
	for _, w := range want {
		if addressFamily(w.Family) == have.Family && w.Table == have.Table {
			return true
		}
	}
	return false
}
