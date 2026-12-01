package route

import (
	"errors"
	"fmt"
	"slices"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

const loIndex = 1

// fakeNetlink keeps rule and route lists like the kernel does and records
// every change in order.
type fakeNetlink struct {
	rules   []netlink.Rule
	routes  []netlink.Route
	ops     []string
	noIPv6  bool
	failAdd error
}

func (f *fakeNetlink) RuleList(family int) ([]netlink.Rule, error) {
	if family == unix.AF_INET6 && f.noIPv6 {
		return nil, unix.EAFNOSUPPORT
	}
	var out []netlink.Rule
	for _, r := range f.rules {
		if r.Family == family {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeNetlink) RuleAdd(rule *netlink.Rule) error {
	if f.failAdd != nil {
		return f.failAdd
	}
	f.ops = append(f.ops, fmt.Sprintf("rule add %d", rule.Priority))
	f.rules = append(f.rules, *rule)
	return nil
}

func (f *fakeNetlink) RuleDel(rule *netlink.Rule) error {
	f.ops = append(f.ops, fmt.Sprintf("rule del %d", rule.Priority))
	i := slices.IndexFunc(f.rules, func(r netlink.Rule) bool {
		return r.Priority == rule.Priority && r.Family == rule.Family && r.Table == rule.Table &&
			r.Goto == rule.Goto && r.IifName == rule.IifName && r.Mark == rule.Mark
	})
	if i < 0 {
		return errors.New("no such rule")
	}
	f.rules = slices.Delete(f.rules, i, i+1)
	return nil
}

func (f *fakeNetlink) RouteListFiltered(family int, filter *netlink.Route, _ uint64) ([]netlink.Route, error) {
	if family == unix.AF_INET6 && f.noIPv6 {
		return nil, unix.EAFNOSUPPORT
	}
	var out []netlink.Route
	for _, r := range f.routes {
		if r.Family == family && r.Table == filter.Table {
			// The kernel reports a default destination as no destination.
			r.Dst = nil
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeNetlink) RouteReplace(route *netlink.Route) error {
	f.ops = append(f.ops, fmt.Sprintf("route replace %d", route.Table))
	i := slices.IndexFunc(f.routes, func(r netlink.Route) bool { return r.Family == route.Family && r.Table == route.Table })
	if i >= 0 {
		f.routes[i] = *route
		return nil
	}
	f.routes = append(f.routes, *route)
	return nil
}

func (f *fakeNetlink) RouteDel(route *netlink.Route) error {
	if route.Dst == nil {
		return errors.New("either Dst.IP, Src.IP or Gw must be set")
	}
	f.ops = append(f.ops, fmt.Sprintf("route del %d", route.Table))
	i := slices.IndexFunc(f.routes, func(r netlink.Route) bool { return r.Family == route.Family && r.Table == route.Table })
	if i < 0 {
		return errors.New("no such route")
	}
	f.routes = slices.Delete(f.routes, i, i+1)
	return nil
}

func (f *fakeNetlink) LinkByName(name string) (netlink.Link, error) {
	if name != "lo" {
		return nil, errors.New("no such link")
	}
	return &netlink.Dummy{LinkAttrs: netlink.LinkAttrs{Name: name, Index: loIndex}}, nil
}
