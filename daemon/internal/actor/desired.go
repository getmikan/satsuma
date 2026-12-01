package actor

import (
	"net/netip"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// engineMode maps the contract's mode to the engine's.
func engineMode(mode apiv1.ProxyMode) netengine.Mode {
	switch mode {
	case apiv1.ModeTProxy:
		return netengine.ModeTProxy
	case apiv1.ModeTUN:
		return netengine.ModeTUN
	case apiv1.ModeRedirect:
		return netengine.ModeRedirect
	case apiv1.ModeMixed:
		return netengine.ModeMixed
	}
	return netengine.ModeOff
}

// contractMode maps the engine's mode back for status.effective_mode.
func contractMode(mode netengine.Mode) apiv1.ProxyMode {
	switch mode {
	case netengine.ModeTUN:
		return apiv1.ModeTUN
	case netengine.ModeRedirect:
		return apiv1.ModeRedirect
	case netengine.ModeMixed:
		return apiv1.ModeMixed
	}
	return apiv1.ModeTProxy
}

// computeScope resolves the split settings to uids, the same set the engine
// and the TUN routes of Citrus use.
func computeScope(split apiv1.SplitSettings, packages Packages) netengine.ProxyScope {
	scope := netengine.ProxyScope{Users: []uint32{0}}
	if packages != nil && len(packages.Users()) > 0 {
		scope.Users = sortedUnique(packages.Users())
	}
	switch split.Mode {
	case apiv1.SplitInclude:
		scope.Kind = netengine.ScopeInclude
	case apiv1.SplitExclude:
		scope.Kind = netengine.ScopeExclude
	default:
		scope.Kind = netengine.ScopeAllApps
		return scope
	}
	for _, app := range split.Apps {
		if uid, ok := resolveUID(packages, app.Package, app.UserID); ok {
			scope.UIDs = append(scope.UIDs, withSDKRuntime(uid)...)
		}
	}
	scope.UIDs = sortedUnique(scope.UIDs)
	return scope
}

// buildDesired renders what the engine applies for a mode.
func buildDesired(mode netengine.Mode, scope netengine.ProxyScope, snap apiv1.NetworkSnapshot,
	settings apiv1.Settings, caps netengine.Capabilities) netengine.DesiredState {
	desired := netengine.DesiredState{
		Mode:       mode,
		Scope:      scope,
		LocalAddrs: localAddrs(snap),
		Hotspot:    hotspotOf(snap, settings.Hotspot.Policy),
		DNS:        netengine.DNSPlane{Enabled: true, RejectDoT853: rejectDoT(settings, snap)},
		IPv6: netengine.IPv6Policy{
			Proxy:          settings.IPv6.Proxy && caps.IPv6,
			LeakPrevention: settings.IPv6.LeakPrevention && caps.IPv6,
			ExcludeIfaces:  []string(settings.IPv6.ExcludeIfaces),
		},
		Ports: netengine.Ports{TProxy: netengine.TProxyPort, Redir: netengine.RedirPort, DNS: netengine.DNSPort},
	}
	if mode.UsesTun() {
		desired.TunDevice = netengine.TunDevice
	}
	return desired
}

// rejectDoT applies the DoT reject of the running proxy only while Private
// DNS is off or automatic: lookups then fall back to port 53, which the DNS
// plane captures. In hostname mode DoT has no fallback, and rejecting it
// would end DNS. The lock never rejects DoT: with the proxy off nothing
// captures port 53, so the reject would only push netd to plain DNS.
func rejectDoT(settings apiv1.Settings, snap apiv1.NetworkSnapshot) bool {
	return settings.DNS.RejectDoT853 && snap.PrivateDNS.Mode != apiv1.PrivateDNSHostname
}

// dynamicOf is the part of the desired state that follows the network.
func dynamicOf(d netengine.DesiredState) netengine.ProxyDynamic {
	return netengine.ProxyDynamic{LocalAddrs: d.LocalAddrs, Hotspot: d.Hotspot}
}

// localAddrs are the device's own addresses as host prefixes.
func localAddrs(snap apiv1.NetworkSnapshot) []netip.Prefix {
	var out []netip.Prefix
	seen := map[netip.Addr]bool{}
	for _, iface := range snap.Interfaces {
		for _, raw := range iface.Addrs {
			prefix, err := netip.ParsePrefix(raw)
			if err != nil || seen[prefix.Addr()] {
				continue
			}
			seen[prefix.Addr()] = true
			out = append(out, netip.PrefixFrom(prefix.Addr(), prefix.Addr().BitLen()))
		}
	}
	return out
}

func hotspotOf(snap apiv1.NetworkSnapshot, policy apiv1.HotspotPolicy) netengine.Hotspot {
	hotspot := netengine.Hotspot{Policy: netengine.HotspotBypass, Ifaces: []string(snap.Hotspot.Ifaces)}
	if policy == apiv1.HotspotProxy {
		hotspot.Policy = netengine.HotspotProxy
	}
	for _, raw := range snap.Hotspot.CIDRs {
		if prefix, err := netip.ParsePrefix(raw); err == nil {
			hotspot.CIDRs = append(hotspot.CIDRs, prefix)
		}
	}
	return hotspot
}

// upstreamDNS returns the network's DNS servers and the default gateway.
func upstreamDNS(snap apiv1.NetworkSnapshot) ([]netip.Addr, netip.Addr) {
	var servers []netip.Addr
	for _, raw := range snap.DNSServers {
		if addr, err := netip.ParseAddr(raw); err == nil {
			servers = append(servers, addr)
		}
	}
	var gateway netip.Addr
	if snap.DefaultV4 != nil {
		if gw, err := netip.ParseAddr(snap.DefaultV4.Gateway); err == nil {
			gateway = gw
		}
	}
	return servers, gateway
}

// summarize renders the status' network summary.
func summarize(snap apiv1.NetworkSnapshot, trusted []apiv1.TrustedWifi) apiv1.NetworkSummary {
	summary := apiv1.NetworkSummary{HotspotActive: snap.Hotspot.Active}
	switch {
	case snap.DefaultV4 != nil:
		summary.DefaultIface = snap.DefaultV4.Iface
	case snap.DefaultV6 != nil:
		summary.DefaultIface = snap.DefaultV6.Iface
	}
	if snap.Wifi != nil {
		summary.WifiSSID = snap.Wifi.SSID
	}
	_, summary.OnTrustedWifi = trustedHomeIface(snap, trusted)
	return summary
}
