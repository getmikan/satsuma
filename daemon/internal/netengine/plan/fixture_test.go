package plan

import (
	"net/netip"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

var (
	capsFull = netengine.Capabilities{
		Nftables: true, NftTProxy: true, NftSocket: true,
		IptablesRestore: true, Ip6tablesRestore: true, Ip6tablesNat: true, XtTProxy: true, XtTProxy6: true,
		IPv6: true, TunDevice: true, KernelRelease: "6.1.0",
	}
	capsNoIPv6 = netengine.Capabilities{
		Nftables: true, NftTProxy: true, NftSocket: true,
		IptablesRestore: true, XtTProxy: true, TunDevice: true,
	}
	capsNoIp6tables = netengine.Capabilities{
		Nftables: true, NftTProxy: true, NftSocket: true,
		IptablesRestore: true, XtTProxy: true, IPv6: true, TunDevice: true,
	}
)

// baseState is the state most tests start from: every app of users 0 and
// 10, DNS plane with DoT rejection, a bypassed hotspot and IPv6 leak
// prevention.
func baseState(mode netengine.Mode) netengine.DesiredState {
	return netengine.DesiredState{
		Mode:  mode,
		Scope: netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{0, 10}},
		LocalAddrs: []netip.Prefix{
			netip.MustParsePrefix("192.168.1.23/32"),
			netip.MustParsePrefix("2001:db8::23/128"),
		},
		Hotspot: netengine.Hotspot{
			Policy: netengine.HotspotBypass,
			Ifaces: []string{"wlan1"},
			CIDRs:  []netip.Prefix{netip.MustParsePrefix("192.168.43.0/24"), netip.MustParsePrefix("fd00:43::/64")},
		},
		DNS:       netengine.DNSPlane{Enabled: true, RejectDoT853: true},
		IPv6:      netengine.IPv6Policy{LeakPrevention: true, ExcludeIfaces: []string{"rndis*"}},
		TunDevice: netengine.TunDevice,
	}
}

func chainNames(t Table) []string {
	var names []string
	for _, c := range t.Chains {
		names = append(names, c.Name)
	}
	return names
}

func mustChain(t Table, name string) Chain {
	c, ok := t.Chain(name)
	if !ok {
		panic("no chain " + name)
	}
	return c
}

func isSelfBypass(r Rule) bool {
	if len(r.Matches) != 2 || r.Action != Return || r.MarkOr != 0 {
		return false
	}
	uid, ok := r.Matches[0].(SkUID)
	if !ok || len(uid.Ranges) != 1 || uid.Ranges[0] != (UIDRange{First: netengine.CoreUID, Last: netengine.CoreUID}) {
		return false
	}
	gid, ok := r.Matches[1].(SkGID)
	return ok && gid.GID == netengine.CoreGID
}
