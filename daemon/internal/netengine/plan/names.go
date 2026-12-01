package plan

// Chains and sets of satsuma_proxy and satsuma_guard. The iptables backend
// derives its SATSUMA_* chain names from these.
const (
	ChainRouteOut        = "route_out"
	ChainPreTProxy       = "pre_tproxy"
	ChainNATOut          = "nat_out"
	ChainNATPre          = "nat_pre"
	ChainFilterIn        = "filter_in"
	ChainFilterOut       = "filter_out"
	ChainHotspotTProxy   = "hotspot_tproxy"
	ChainHotspotRedirect = "hotspot_redirect"
	ChainV6Leak          = "v6_leak"

	// ChainGuardOutput is the only chain of the nftables guard.
	ChainGuardOutput = "output"
	// ChainGuard and ChainGuardLocked are the iptables guard: every locked
	// uid jumps from the first to the second, which holds the guard rules.
	ChainGuard       = "guard"
	ChainGuardLocked = "guard_locked"

	SetTether        = "tether"
	SetHotspotCIDRs4 = "hotspot_cidrs4"
	SetHotspotCIDRs6 = "hotspot_cidrs6"

	LoopbackIface = "lo"
)

const (
	portDNS  uint16 = 53
	portQUIC uint16 = 443
	portDoT  uint16 = 853
)
