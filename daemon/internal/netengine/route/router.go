package route

import (
	"context"
	"errors"
	"fmt"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// ourTables hold nothing but Satsuma routes.
var ourTables = []int{netengine.DataTable, netengine.DNSTable}

// PolicyRouter makes the kernel hold exactly the planned rules and routes.
// It owns every rule with a priority from 7998 to 8003 and every route of
// tables 2024 and 2025; anything else there is removed as stale.
type PolicyRouter struct {
	nl Netlink
}

func NewPolicyRouter(nl Netlink) *PolicyRouter { return &PolicyRouter{nl: nl} }

// Apply adds the routes first and the rules next, so a rule never points at
// an empty table, then removes stale rules and routes. Repeating it with the
// same input changes nothing.
func (r *PolicyRouter) Apply(ctx context.Context, rules []plan.IPRule, routes []plan.LocalRoute) error {
	if err := r.ensureRoutes(ctx, routes); err != nil {
		return err
	}
	if err := r.syncRules(ctx, rules); err != nil {
		return err
	}
	return r.removeStaleRoutes(ctx, routes)
}

// Teardown removes every Satsuma rule, then every Satsuma route.
func (r *PolicyRouter) Teardown(ctx context.Context) error {
	return r.Apply(ctx, nil, nil)
}

func (r *PolicyRouter) ensureRoutes(ctx context.Context, routes []plan.LocalRoute) error {
	if len(routes) == 0 {
		return nil
	}
	lo, err := r.nl.LinkByName(plan.LoopbackIface)
	if err != nil {
		return fmt.Errorf("find lo: %w", err)
	}
	for _, rt := range routes {
		if err := ctx.Err(); err != nil {
			return err
		}
		nr := localRoute(rt, lo.Attrs().Index)
		if err := r.nl.RouteReplace(nr); err != nil {
			return fmt.Errorf("add %s: %w", rt, err)
		}
	}
	return nil
}

// syncRules adds the missing rules before deleting stale ones, so changing a
// rule never leaves a gap.
func (r *PolicyRouter) syncRules(ctx context.Context, want []plan.IPRule) error {
	have, err := r.ourRules()
	if err != nil {
		return err
	}
	stale, missing := diffRules(have, want)
	for _, w := range missing {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := r.nl.RuleAdd(netlinkRule(w)); err != nil {
			return fmt.Errorf("add %s: %w", w, err)
		}
	}
	for _, s := range stale {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := r.nl.RuleDel(&s); err != nil {
			return fmt.Errorf("delete rule %d: %w", s.Priority, err)
		}
	}
	return nil
}

func (r *PolicyRouter) removeStaleRoutes(ctx context.Context, want []plan.LocalRoute) error {
	have, err := r.ourRoutes()
	if err != nil {
		return err
	}
	for _, rt := range have {
		if err := ctx.Err(); err != nil {
			return err
		}
		if wantedRoute(want, rt) {
			continue
		}
		del := rt
		if del.Dst == nil {
			del.Dst = defaultDst(del.Family)
		}
		if err := r.nl.RouteDel(&del); err != nil {
			return fmt.Errorf("delete route in table %d: %w", rt.Table, err)
		}
	}
	return nil
}

// ourRules lists the rules in the Satsuma priority range of both families.
func (r *PolicyRouter) ourRules() ([]netlink.Rule, error) {
	var out []netlink.Rule
	for _, fam := range []int{unix.AF_INET, unix.AF_INET6} {
		rules, err := r.nl.RuleList(fam)
		if err = withoutFamily(fam, err); err != nil {
			return nil, fmt.Errorf("list rules: %w", err)
		}
		for _, rule := range rules {
			if ours(rule.Priority) {
				out = append(out, rule)
			}
		}
	}
	return out, nil
}

// ourRoutes lists the routes of tables 2024 and 2025 of both families.
func (r *PolicyRouter) ourRoutes() ([]netlink.Route, error) {
	var out []netlink.Route
	for _, fam := range []int{unix.AF_INET, unix.AF_INET6} {
		for _, table := range ourTables {
			routes, err := r.nl.RouteListFiltered(fam, &netlink.Route{Table: table}, netlink.RT_FILTER_TABLE)
			if err = withoutFamily(fam, err); err != nil {
				return nil, fmt.Errorf("list routes of table %d: %w", table, err)
			}
			out = append(out, routes...)
		}
	}
	return out, nil
}

// withoutFamily drops the error of listing IPv6 on a kernel without IPv6:
// such a kernel cannot hold IPv6 rules or routes either.
func withoutFamily(fam int, err error) error {
	if fam == unix.AF_INET6 && errors.Is(err, unix.EAFNOSUPPORT) {
		return nil
	}
	return err
}

func ours(priority int) bool {
	return priority >= netengine.DNSRulePriority && priority <= netengine.HotspotBypassCIDR6Priority
}
