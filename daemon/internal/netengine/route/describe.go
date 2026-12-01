package route

import (
	"fmt"
	"strings"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// Residue lists every Satsuma rule and route still in the kernel.
func (r *PolicyRouter) Residue() ([]string, error) {
	rules, err := r.ourRules()
	if err != nil {
		return nil, err
	}
	routes, err := r.ourRoutes()
	if err != nil {
		return nil, err
	}
	items := make([]string, 0, len(rules)+len(routes))
	for _, rule := range rules {
		items = append(items, ruleText(rule))
	}
	for _, rt := range routes {
		items = append(items, routeText(rt))
	}
	return items, nil
}

// Describe renders the Satsuma rules and routes, one per line.
func (r *PolicyRouter) Describe() (string, error) {
	items, err := r.Residue()
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "policy routing: none\n", nil
	}
	return "policy routing:\n  " + strings.Join(items, "\n  ") + "\n", nil
}

func familyFlag(family int) string {
	if family == unix.AF_INET6 {
		return "-6"
	}
	return "-4"
}

func ruleText(rule netlink.Rule) string {
	var sel []string
	if rule.Mask != nil || rule.Mark != 0 {
		mask := uint32(0)
		if rule.Mask != nil {
			mask = *rule.Mask
		}
		sel = append(sel, fmt.Sprintf("fwmark %#x/%#x", rule.Mark, mask))
	}
	if rule.IifName != "" {
		sel = append(sel, "iif "+rule.IifName)
	}
	if rule.Dst != nil {
		sel = append(sel, "to "+rule.Dst.String())
	}
	if len(sel) == 0 {
		sel = append(sel, "all")
	}
	action := fmt.Sprintf("lookup %d", rule.Table)
	if rule.Goto > 0 {
		action = fmt.Sprintf("goto %d", rule.Goto)
	}
	return fmt.Sprintf("ip %s rule %d: %s %s", familyFlag(rule.Family), rule.Priority, strings.Join(sel, " "), action)
}

func routeText(rt netlink.Route) string {
	dst := "default"
	if rt.Dst != nil && !isDefault(rt.Dst) {
		dst = rt.Dst.String()
	}
	kind := "unicast"
	if rt.Type == unix.RTN_LOCAL {
		kind = "local"
	}
	return fmt.Sprintf("ip %s route table %d: %s %s ifindex %d", familyFlag(rt.Family), rt.Table, kind, dst, rt.LinkIndex)
}
