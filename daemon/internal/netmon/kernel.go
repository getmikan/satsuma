package netmon

import (
	"context"
	"net/netip"
)

// Link is a network interface with its addresses.
type Link struct {
	Name  string
	Index int
	Up    bool
	MTU   int
	Addrs []netip.Prefix
}

// Route is the kernel's choice for a destination.
type Route struct {
	LinkIndex int
	Gateway   netip.Addr
}

// Kernel reads and watches the kernel's network state.
type Kernel interface {
	// Links lists every interface with its addresses.
	Links() ([]Link, error)
	// RouteTo asks the kernel which route a packet of this process to dst
	// takes; ok is false when dst is unreachable. On Android the default
	// network lives in netd's policy rules, not in the main table, so the
	// lookup is the only reliable way to find it.
	RouteTo(dst netip.Addr) (route Route, ok bool, err error)
	// Watch reports changes of links, addresses and routes; the channel is
	// closed when the subscription fails, and the caller watches again.
	Watch(ctx context.Context) (<-chan struct{}, error)
}
