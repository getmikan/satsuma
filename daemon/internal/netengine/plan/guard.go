package plan

import (
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Guard plans satsuma_guard for a backend. For a locked uid only lo, the
// active TUN device, packets already diverted into Citrus and, for home-OK
// uids, the trusted home interface are allowed; everything else is rejected
// and counted.
//
// Accept by mark and by local destination is what lets proxied traffic
// through: every chain of the OUTPUT hook sees the output interface chosen
// before the reroute of the route and nat chains, so a TPROXY or REDIRECT
// packet still shows wlan0 or rmnet as oifname here.
//
// The guard never touches TCP/853. Rejecting DoT only makes sense while the
// proxy's DNS plane captures port 53 (satsuma_proxy does it then); with the
// proxy off it would only push netd from DoT to plain port 53 for the whole
// device without stopping anything.
func Guard(g netengine.GuardState, backend netengine.BackendKind) (GuardPlan, error) {
	norm, err := normalizeGuard(g)
	if err != nil {
		return GuardPlan{}, err
	}
	table := Table{Name: netengine.GuardTableName, Sets: guardSets(norm)}
	switch backend {
	case netengine.BackendNftables:
		table.Chains = []Chain{nftGuardChain()}
	case netengine.BackendIptables:
		table.Chains = iptablesGuardChains()
	default:
		return GuardPlan{}, unsupportedf("no packet filter backend for the guard")
	}
	return GuardPlan{Table: table}, nil
}

func normalizeGuard(g netengine.GuardState) (netengine.GuardState, error) {
	for _, uid := range g.LockedUIDs {
		if !netengine.IsAppUID(uid) {
			return g, invalidf("guard: uid %d is a system uid and cannot be locked", uid)
		}
	}
	locked := sortedUIDs(g.LockedUIDs)
	for _, uid := range g.HomeOKUIDs {
		if _, found := slices.BinarySearch(locked, uid); !found {
			return g, invalidf("guard: home-ok uid %d is not locked", uid)
		}
	}
	var err error
	if g.TrustedHomeIfaces, err = normalizeIfnames(g.TrustedHomeIfaces, false, "guard trusted home"); err != nil {
		return g, err
	}
	for _, name := range g.TrustedHomeIfaces {
		if isCellular(name) {
			return g, invalidf("guard: cellular interface %q cannot be a trusted home network", name)
		}
	}
	if g.ActiveTunIfaces, err = normalizeIfnames(g.ActiveTunIfaces, false, "guard tun"); err != nil {
		return g, err
	}
	g.LockedUIDs = locked
	g.HomeOKUIDs = sortedUIDs(g.HomeOKUIDs)
	return g, nil
}

func sortedUIDs(uids []uint32) []uint32 {
	out := slices.Clone(uids)
	slices.Sort(out)
	return slices.Compact(out)
}

func guardSets(g netengine.GuardState) []Set {
	return []Set{
		{Name: netengine.SetLockedUIDs, Kind: SetUID, UIDs: g.LockedUIDs},
		{Name: netengine.SetHomeOKUIDs, Kind: SetUID, UIDs: g.HomeOKUIDs},
		{Name: netengine.SetTrustedHomeIfaces, Kind: SetIfname, Ifnames: g.TrustedHomeIfaces},
		{Name: netengine.SetActiveTunIfaces, Kind: SetIfname, Ifnames: g.ActiveTunIfaces},
	}
}

// guardAllowRules are the exceptions for a locked uid, ending with pass.
func guardAllowRules(pass Verdict) []Rule {
	return []Rule{
		{Matches: []Match{Ifname{Dir: DirOut, Names: loopback}}, Action: pass},
		{Matches: []Match{IfnameSet{Dir: DirOut, Set: netengine.SetActiveTunIfaces}}, Action: pass},
		{Matches: []Match{Mark{Mask: netengine.DataMask, Value: netengine.DataMark}}, Action: pass},
		{Matches: []Match{FibDaddrLocal{}}, Action: pass},
		{
			Matches: []Match{SkUIDSet{Set: netengine.SetHomeOKUIDs}, IfnameSet{Dir: DirOut, Set: netengine.SetTrustedHomeIfaces}},
			Action:  pass,
		},
	}
}

func guardRejectRules() []Rule {
	return []Rule{
		{Matches: []Match{L4Proto{Protos: tcpOnly}}, Counter: true, Action: Reject{With: RejectTCPReset}},
		{Counter: true, Action: Reject{With: RejectAdminProhibited}},
	}
}

// nftGuardChain first accepts every uid that is not locked.
func nftGuardChain() Chain {
	rules := []Rule{{Matches: []Match{SkUIDSet{Set: netengine.SetLockedUIDs, Invert: true}}, Action: Accept}}
	rules = append(rules, guardAllowRules(Accept)...)
	rules = append(rules, guardRejectRules()...)
	return Chain{
		Name:     ChainGuardOutput,
		Hook:     HookOutput,
		Type:     ChainFilter,
		Priority: PriorityFilter,
		Rules:    rules,
	}
}

// iptablesGuardChains express the negated set lookup of nftables with a
// jump per locked uid: a packet has one uid, so after the locked chain
// returns no other jump matches and the packet leaves the guard. Without a
// locked uid the base chain renders empty and no chain is created.
func iptablesGuardChains() []Chain {
	jump := Rule{Matches: []Match{SkUIDSet{Set: netengine.SetLockedUIDs}}, Action: Jump{Chain: ChainGuardLocked}}
	base := Chain{
		Name:     ChainGuard,
		Hook:     HookOutput,
		Type:     ChainFilter,
		Priority: PriorityFilter,
		Rules:    []Rule{jump},
	}
	locked := Chain{Name: ChainGuardLocked, Rules: append(guardAllowRules(Return), guardRejectRules()...)}
	return []Chain{base, locked}
}
