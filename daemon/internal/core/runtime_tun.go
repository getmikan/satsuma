package core

import (
	"fmt"
	"net/netip"
	"slices"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Tuning keys of the profile's tun section that are kept; everything else of
// it (routes, interfaces, packages, auto-redirect) is the daemon's.
var keptTunKeys = []string{"endpoint-independent-nat", "udp-timeout", "icmp-timeout", "disable-icmp-forwarding"}

// applyTun builds the tun section: off in TPROXY and REDIRECT, the satsuma0
// device with policy routing for the proxied uids in TUN and MIXED. DNS stays
// with the DNS plane, so the device neither hijacks nor serves DNS.
func applyTun(root *yaml.Node, in RuntimeInput) {
	if !in.Mode.UsesTun() {
		mapSet(root, "tun", mapNode(
			strNode("enable"), boolNode(false),
			strNode("auto-redirect"), boolNode(false),
		))
		return
	}
	tun := keptTunTuning(mapGet(root, "tun"))
	setTunDevice(tun, in)
	mapSet(tun, "route-exclude-address", strSeq(routeExcludes(in)))
	applyTunScope(tun, in.Scope)
	mapSet(root, "tun", tun)
}

// keptTunTuning returns a new tun section with the kept tuning keys of the
// profile's one.
func keptTunTuning(profileTun *yaml.Node) *yaml.Node {
	tun := mapNode()
	if profileTun == nil || profileTun.Kind != yaml.MappingNode {
		return tun
	}
	flattenMerge(profileTun)
	for _, key := range keptTunKeys {
		if value := mapGet(profileTun, key); value != nil {
			mapSet(tun, key, value)
		}
	}
	return tun
}

func setTunDevice(tun *yaml.Node, in RuntimeInput) {
	settings := in.Settings.Tun
	mapSet(tun, "enable", boolNode(true))
	mapSet(tun, "device", strNode(netengine.TunDevice))
	mapSet(tun, "stack", strNode(string(settings.Stack)))
	mapSet(tun, "congestion-controller", strNode(string(settings.CongestionController)))
	mapSet(tun, "mtu", intNode(netengine.TunMTU))
	mapSet(tun, "gso", boolNode(true))
	mapSet(tun, "gso-max-size", intNode(netengine.TunGSOMaxSize))
	mapSet(tun, "auto-route", boolNode(true))
	mapSet(tun, "auto-detect-interface", boolNode(true))
	mapSet(tun, "auto-redirect", boolNode(false))
	mapSet(tun, "strict-route", boolNode(false))
	mapSet(tun, "iproute2-table-index", intNode(netengine.TunTable))
	mapSet(tun, "iproute2-rule-index", intNode(netengine.TunRuleIndex))
	mapSet(tun, "dns-hijack", seqNode())
	mapSet(tun, "dns-mode", strNode("disabled"))
}

// routeExcludes keeps LAN, multicast, reserved ranges and the hotspot subnets
// off the TUN routes.
func routeExcludes(in RuntimeInput) []string {
	prefixes := slices.Clone(netengine.ReservedPrefixes4)
	if in.ipv6() {
		prefixes = append(prefixes, netengine.ReservedPrefixes6...)
	}
	for _, cidr := range in.HotspotCIDRs {
		if cidr.Addr().Is4() || in.ipv6() {
			prefixes = append(prefixes, cidr.Masked())
		}
	}
	out := make([]string, 0, len(prefixes))
	seen := make(map[netip.Prefix]bool, len(prefixes))
	for _, p := range prefixes {
		if !seen[p] {
			seen[p] = true
			out = append(out, p.String())
		}
	}
	return out
}

// applyTunScope routes only the proxied uids into the device. App ranges are
// listed per user, so system uids (and the core itself, uid 0) never enter.
func applyTunScope(tun *yaml.Node, scope netengine.ProxyScope) {
	uids := sortedUIDs(scope.UIDs)
	switch scope.Kind {
	case netengine.ScopeInclude:
		if len(uids) == 0 {
			// sing-tun reads an empty include list as "every uid"; including
			// and excluding uid 0 is the exact empty set.
			mapSet(tun, "include-uid", uidSeq([]uint32{netengine.CoreUID}))
			mapSet(tun, "exclude-uid", uidSeq([]uint32{netengine.CoreUID}))
			return
		}
		mapSet(tun, "include-uid", uidSeq(uids))
	case netengine.ScopeExclude:
		mapSet(tun, "include-uid-range", strSeq(appUIDRanges(scope.Users)))
		if len(uids) > 0 {
			mapSet(tun, "exclude-uid", uidSeq(uids))
		}
	default:
		mapSet(tun, "include-uid-range", strSeq(appUIDRanges(scope.Users)))
	}
}

// appUIDRanges lists the app uid range of every user as "first:last".
func appUIDRanges(users []uint32) []string {
	if len(users) == 0 {
		users = []uint32{0}
	}
	users = sortedUIDs(users)
	out := make([]string, 0, len(users))
	for _, user := range users {
		first := netengine.UID(user, netengine.AppUIDStart)
		last := netengine.UID(user, netengine.PerUserRange-1)
		out = append(out, fmt.Sprintf("%d:%d", first, last))
	}
	return out
}

func uidSeq(uids []uint32) *yaml.Node {
	items := make([]*yaml.Node, len(uids))
	for i, uid := range uids {
		items[i] = &yaml.Node{Kind: yaml.ScalarNode, Tag: tagInt, Value: strconv.FormatUint(uint64(uid), 10)}
	}
	return seqNode(items...)
}

func sortedUIDs(uids []uint32) []uint32 {
	out := slices.Clone(uids)
	slices.Sort(out)
	return slices.Compact(out)
}
