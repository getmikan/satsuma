// Package route keeps the Satsuma policy routing in the kernel: rules
// 7998-8003 and the "local default dev lo" routes of tables 2024 and 2025.
// Rule 9010 and table 2022 belong to sing-tun and are never touched.
package route

import (
	"fmt"
	"time"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
)

// socketTimeout bounds every netlink request of the router.
const socketTimeout = 5 * time.Second

// Netlink is the part of a vishvananda/netlink Handle the router needs.
type Netlink interface {
	RuleList(family int) ([]netlink.Rule, error)
	RuleAdd(rule *netlink.Rule) error
	RuleDel(rule *netlink.Rule) error
	RouteListFiltered(family int, filter *netlink.Route, filterMask uint64) ([]netlink.Route, error)
	RouteReplace(route *netlink.Route) error
	RouteDel(route *netlink.Route) error
	LinkByName(name string) (netlink.Link, error)
}

// OpenNetlink opens a routing netlink handle in ns (netns.None() for the
// caller's namespace) whose requests time out instead of hanging.
func OpenNetlink(ns netns.NsHandle) (*netlink.Handle, error) {
	var (
		h   *netlink.Handle
		err error
	)
	if ns.IsOpen() {
		h, err = netlink.NewHandleAt(ns)
	} else {
		h, err = netlink.NewHandle()
	}
	if err != nil {
		return nil, fmt.Errorf("open rtnetlink: %w", err)
	}
	if err := h.SetSocketTimeout(socketTimeout); err != nil {
		h.Close()
		return nil, fmt.Errorf("rtnetlink timeout: %w", err)
	}
	return h, nil
}
