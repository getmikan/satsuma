package iptables

import (
	"fmt"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

const (
	tableMangle = "mangle"
	tableNAT    = "nat"
	tableFilter = "filter"
)

// builtin is the iptables table and built-in chain a plan base chain maps to:
// the mangle table is the filter type at mangle priority, the route type is
// mangle OUTPUT (it reroutes on a mark change by itself).
type builtin struct {
	table string
	chain string
}

func builtinOf(c plan.Chain) (builtin, error) {
	hook := map[plan.Hook]string{plan.HookPrerouting: "PREROUTING", plan.HookInput: "INPUT", plan.HookOutput: "OUTPUT"}[c.Hook]
	switch {
	case hook == "":
		return builtin{}, fmt.Errorf("chain %s: no hook", c.Name)
	case c.Type == plan.ChainNAT && c.Hook != plan.HookInput:
		return builtin{table: tableNAT, chain: hook}, nil
	case c.Type == plan.ChainRoute && c.Hook == plan.HookOutput:
		return builtin{table: tableMangle, chain: hook}, nil
	case c.Type == plan.ChainFilter && c.Priority == plan.PriorityMangle:
		return builtin{table: tableMangle, chain: hook}, nil
	case c.Type == plan.ChainFilter && c.Priority == plan.PriorityFilter:
		return builtin{table: tableFilter, chain: hook}, nil
	}
	return builtin{}, fmt.Errorf("chain %s: %s %s at priority %d has no iptables equivalent", c.Name, c.Type, c.Hook, c.Priority)
}
