package netmon

import (
	"context"
	"net/netip"
	"slices"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Destinations whose routes define the default network: the lookup follows
// netd's rules exactly as a socket of this process would.
var (
	probeV4 = netip.MustParseAddr("8.8.8.8")
	probeV6 = netip.MustParseAddr("2001:4860:4860::8888")
)

// Framework commands, by absolute path: the daemon's PATH is not trusted.
var (
	cmdWifiStatus     = []string{"/system/bin/cmd", "wifi", "status"}
	cmdDumpsysWifi    = []string{"/system/bin/dumpsys", "wifi"}
	cmdDumpsysConnect = []string{"/system/bin/dumpsys", "connectivity"}
	cmdPrivateDNSMode = []string{"/system/bin/cmd", "settings", "get", "global", "private_dns_mode"}
	cmdPrivateDNSHost = []string{"/system/bin/cmd", "settings", "get", "global", "private_dns_specifier"}
)

const wifiConnectedMark = "Wifi is connected"

// defaultIfaces are the interfaces of the IPv4 and IPv6 default routes.
type defaultIfaces []string

func (d defaultIfaces) has(name string) bool { return name != "" && slices.Contains(d, name) }

func defaultsOf(snap apiv1.NetworkSnapshot) defaultIfaces {
	var defaults defaultIfaces
	for _, route := range []*apiv1.DefaultRoute{snap.DefaultV4, snap.DefaultV6} {
		if route != nil {
			defaults = append(defaults, route.Iface)
		}
	}
	return defaults
}

// build takes a full snapshot.
func (m *Monitor) build(ctx context.Context) apiv1.NetworkSnapshot {
	links, err := m.kernel.Links()
	if err != nil {
		m.logger.Warn("cannot list interfaces", "error", err)
	}
	byIndex := make(map[int]Link, len(links))
	for _, link := range links {
		byIndex[link.Index] = link
	}
	snap := apiv1.NetworkSnapshot{TakenAt: m.now().UTC()}
	snap.DefaultV4 = m.defaultRoute(probeV4, byIndex)
	snap.DefaultV6 = m.defaultRoute(probeV6, byIndex)
	defaults := defaultsOf(snap)
	snap.Interfaces, snap.Hotspot = describeLinks(links, defaults)
	if identity, ok := m.queryWifi(ctx); ok {
		snap.Wifi = wifiInfo(identity, snap.Interfaces, defaults)
	}
	snap.DNSServers, snap.PrivateDNS = m.dnsInfo(ctx, defaults)
	return snap
}

func (m *Monitor) defaultRoute(dst netip.Addr, links map[int]Link) *apiv1.DefaultRoute {
	route, ok, err := m.kernel.RouteTo(dst)
	if err != nil {
		m.logger.Debug("no route", "dst", dst, "error", err)
		return nil
	}
	link, known := links[route.LinkIndex]
	if !ok || !known {
		return nil
	}
	out := &apiv1.DefaultRoute{Iface: link.Name}
	if route.Gateway.IsValid() && !route.Gateway.IsUnspecified() {
		out.Gateway = route.Gateway.String()
	}
	return out
}

// describeLinks renders the interfaces and finds the hotspot: tether
// interfaces that are up and serve a subnet.
func describeLinks(links []Link, defaults defaultIfaces) (apiv1.List[apiv1.NetInterface], apiv1.HotspotInfo) {
	sorted := slices.Clone(links)
	slices.SortFunc(sorted, func(a, b Link) int { return a.Index - b.Index })
	ifaces := make(apiv1.List[apiv1.NetInterface], 0, len(sorted))
	hotspot := apiv1.HotspotInfo{Ifaces: apiv1.List[string]{}, CIDRs: apiv1.List[string]{}}
	for _, link := range sorted {
		kind := classify(link, defaults)
		addrs := make(apiv1.List[string], 0, len(link.Addrs))
		for _, addr := range link.Addrs {
			addrs = append(addrs, addr.String())
		}
		ifaces = append(ifaces, apiv1.NetInterface{Name: link.Name, Index: link.Index, Kind: kind, Up: link.Up, MTU: link.MTU, Addrs: addrs})
		if kind == apiv1.IfaceTether && link.Up {
			addHotspot(&hotspot, link)
		}
	}
	hotspot.Active = len(hotspot.Ifaces) > 0
	return ifaces, hotspot
}

func addHotspot(hotspot *apiv1.HotspotInfo, link Link) {
	served := false
	for _, addr := range link.Addrs {
		if !servedPrefix(addr) {
			continue
		}
		served = true
		if cidr := addr.Masked().String(); !slices.Contains(hotspot.CIDRs, cidr) {
			hotspot.CIDRs = append(hotspot.CIDRs, cidr)
		}
	}
	if served {
		hotspot.Ifaces = append(hotspot.Ifaces, link.Name)
	}
}

// wifiInfo places the connected network on the station interface: the
// default interface when it is Wi-Fi, else the first Wi-Fi interface that is
// up with an address.
func wifiInfo(identity WifiIdentity, ifaces []apiv1.NetInterface, defaults defaultIfaces) *apiv1.WifiInfo {
	station := ""
	for _, iface := range ifaces {
		if iface.Kind != apiv1.IfaceWifi || !iface.Up || len(iface.Addrs) == 0 {
			continue
		}
		if defaults.has(iface.Name) {
			station = iface.Name
			break
		}
		if station == "" {
			station = iface.Name
		}
	}
	if station == "" {
		return nil
	}
	return &apiv1.WifiInfo{Iface: station, SSID: identity.SSID, BSSID: identity.BSSID, DefaultRoute: defaults.has(station)}
}

// queryWifi asks "cmd wifi status" and falls back to "dumpsys wifi" when the
// command fails or says connected without a readable WifiInfo.
func (m *Monitor) queryWifi(ctx context.Context) (WifiIdentity, bool) {
	out, err := m.runner.Run(ctx, cmdWifiStatus...)
	if err == nil {
		if identity, ok := parseWifiStatus(out); ok || !strings.Contains(out, wifiConnectedMark) {
			return identity, ok
		}
	} else {
		m.logger.Debug("cmd wifi status failed", "error", err)
	}
	out, err = m.runner.Run(ctx, cmdDumpsysWifi...)
	if err != nil {
		m.logger.Debug("dumpsys wifi failed", "error", err)
		return WifiIdentity{}, false
	}
	return parseDumpsysWifi(out)
}

// dnsInfo prefers a fresh report of the app for the default interface, then
// the LinkProperties in dumpsys connectivity.
func (m *Monitor) dnsInfo(ctx context.Context, defaults defaultIfaces) (apiv1.List[string], apiv1.PrivateDNS) {
	if report, ok := m.freshReport(defaults); ok {
		private := report.PrivateDNS
		if private.Mode == apiv1.PrivateDNSUnknown {
			// LinkProperties cannot tell "off" from "automatic but not
			// active"; the global setting can.
			private = m.privateDNS(ctx)
		}
		return dedupe(report.DNSServers), private
	}
	servers := apiv1.List[string]{}
	if out, err := m.runner.Run(ctx, cmdDumpsysConnect...); err != nil {
		m.logger.Debug("dumpsys connectivity failed", "error", err)
	} else {
		servers = dnsOfDefault(parseConnectivity(out), defaults)
	}
	return servers, m.privateDNS(ctx)
}

// dnsOfDefault picks the servers of the network the daemon's own traffic
// uses; with a VPN app as Android's default network that is the underlying
// network, not the VPN.
func dnsOfDefault(state connectivityState, defaults defaultIfaces) apiv1.List[string] {
	for _, iface := range defaults {
		if servers, ok := state.Networks[iface]; ok {
			return addrStrings(servers)
		}
	}
	return addrStrings(state.Networks[state.DefaultIface])
}

func (m *Monitor) privateDNS(ctx context.Context) apiv1.PrivateDNS {
	mode, err := m.runner.Run(ctx, cmdPrivateDNSMode...)
	if err != nil {
		m.logger.Debug("cannot read private_dns_mode", "error", err)
		return apiv1.PrivateDNS{Mode: apiv1.PrivateDNSUnknown}
	}
	host := ""
	if strings.TrimSpace(mode) == string(apiv1.PrivateDNSHostname) {
		if host, err = m.runner.Run(ctx, cmdPrivateDNSHost...); err != nil {
			m.logger.Debug("cannot read private_dns_specifier", "error", err)
		}
	}
	return parsePrivateDNS(mode, host)
}

func addrStrings(addrs []netip.Addr) apiv1.List[string] {
	out := make(apiv1.List[string], 0, len(addrs))
	for _, addr := range addrs {
		if s := addr.String(); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func dedupe(values []string) apiv1.List[string] {
	out := make(apiv1.List[string], 0, len(values))
	for _, v := range values {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
