package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

// NetworkPlan is the backend-independent description of satsuma_proxy and
// its policy routing.
type NetworkPlan struct {
	Mode netengine.Mode
	// IPv6 is true when the plan filters IPv6: the iptables backend renders
	// FamilyAny rules into ip6tables as well.
	IPv6   bool
	Table  Table
	Rules  []IPRule
	Routes []LocalRoute
}
