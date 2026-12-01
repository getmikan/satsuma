package route

import (
	"context"

	"github.com/vishvananda/netlink"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Intact reports whether the kernel holds exactly the given rules among
// priorities 7998-8003 and exactly the given routes in tables 2024 and 2025.
// It only reads.
func (r *PolicyRouter) Intact(ctx context.Context, rules []plan.IPRule, routes []plan.LocalRoute) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	have, err := r.ourRules()
	if err != nil {
		return false, err
	}
	if stale, missing := diffRules(have, rules); len(stale) > 0 || len(missing) > 0 {
		return false, nil
	}
	haveRoutes, err := r.ourRoutes()
	if err != nil {
		return false, err
	}
	return sameRoutes(haveRoutes, routes), nil
}

func sameRoutes(have []netlink.Route, want []plan.LocalRoute) bool {
	if len(have) != len(want) {
		return false
	}
	for _, h := range have {
		if !wantedRoute(want, h) {
			return false
		}
	}
	return true
}
