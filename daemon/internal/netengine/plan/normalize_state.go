package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

// normalizeState validates the desired state at the engine boundary and
// returns it with sorted, de-duplicated lists and default ports.
func normalizeState(s netengine.DesiredState) (netengine.DesiredState, error) {
	if err := validateScope(s.Scope); err != nil {
		return s, err
	}
	var err error
	if s.LocalAddrs, err = normalizePrefixes(s.LocalAddrs, "local addresses"); err != nil {
		return s, err
	}
	if s.Hotspot, err = normalizeHotspot(s.Hotspot); err != nil {
		return s, err
	}
	if s.IPv6.ExcludeIfaces, err = normalizeIfnames(s.IPv6.ExcludeIfaces, true, "ipv6 exclude"); err != nil {
		return s, err
	}
	if s.TunDevice != "" && !validIfname(s.TunDevice, false) {
		return s, invalidf("tun device: invalid interface name %q", s.TunDevice)
	}
	if s.Hotspot.Policy != netengine.HotspotBypass && s.Hotspot.Policy != netengine.HotspotProxy {
		return s, invalidf("hotspot: unknown policy %d", s.Hotspot.Policy)
	}
	s.Ports = withDefaultPorts(s.Ports)
	return s, nil
}

func normalizeHotspot(h netengine.Hotspot) (netengine.Hotspot, error) {
	var err error
	if h.Ifaces, err = normalizeIfnames(h.Ifaces, false, "hotspot"); err != nil {
		return h, err
	}
	if h.CIDRs, err = normalizePrefixes(h.CIDRs, "hotspot subnets"); err != nil {
		return h, err
	}
	return h, nil
}

// withDefaultPorts fills unset ports with the standard Citrus listeners.
func withDefaultPorts(p netengine.Ports) netengine.Ports {
	if p.TProxy == 0 {
		p.TProxy = netengine.TProxyPort
	}
	if p.Redir == 0 {
		p.Redir = netengine.RedirPort
	}
	if p.DNS == 0 {
		p.DNS = netengine.DNSPort
	}
	return p
}
