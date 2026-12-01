package core

import (
	"errors"
	"net/netip"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Pinned zashboard release that POST /upgrade/ui installs. The module ships
// the same archive in citrus/ui/zashboard (scripts/package-module.sh).
const (
	ZashboardURL    = "https://github.com/Zephyruso/zashboard/releases/download/v3.30.0/dist-no-fonts.zip"
	ZashboardSHA256 = "ec794e7c4daf4c839ecbc0a1292fdaf7bc7a6e3e4a4ce284db2b32379145c278"
	// ZashboardDir is the dashboard directory relative to the Citrus home.
	ZashboardDir = "ui/zashboard"
)

var (
	// ErrNoUpstreamDNS means the profile needs the system DNS servers (a
	// "system" nameserver or no nameserver at all) and the current network
	// has none, not even a usable gateway.
	ErrNoUpstreamDNS = errors.New("no upstream DNS server is known for the current network")
	// ErrProfileNotMapping means the profile is not a YAML mapping.
	ErrProfileNotMapping = errors.New("the profile is not a YAML mapping")
)

// RuntimeInput is everything the runtime config depends on. GenerateRuntime
// is a pure function of it.
type RuntimeInput struct {
	// Profile is the decrypted profile YAML; empty means an empty mapping.
	Profile  []byte
	Settings apiv1.Settings
	// Mode is the effective mode (never ModeOff).
	Mode netengine.Mode
	// Scope is the proxied uid set, the same the engine gets.
	Scope netengine.ProxyScope
	// HotspotCIDRs are the tethered subnets kept off the TUN routes.
	HotspotCIDRs []netip.Prefix
	// UpstreamDNS are the DNS servers of the current network.
	UpstreamDNS []netip.Addr
	// Gateway is the fallback upstream when UpstreamDNS is empty.
	Gateway netip.Addr
	// KernelIPv6 is false when the kernel has no IPv6: listeners then bind
	// 0.0.0.0 instead of the dual-stack "::".
	KernelIPv6 bool
	// ControllerSocket is the absolute path of the unix controller.
	ControllerSocket string
}

// upstreams returns the servers that replace "system": the network's DNS
// servers, else the default gateway when it is usable without a zone.
func (in RuntimeInput) upstreams() []string {
	var out []string
	for _, addr := range in.UpstreamDNS {
		if in.usableUpstream(addr) {
			out = append(out, addr.Unmap().String())
		}
	}
	if len(out) == 0 && in.usableUpstream(in.Gateway) {
		out = append(out, in.Gateway.Unmap().String())
	}
	return out
}

// usableUpstream refuses addresses Citrus cannot reach: link-local ones need
// a zone the config cannot carry, IPv6 ones need an IPv6 kernel.
func (in RuntimeInput) usableUpstream(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsUnspecified() || addr.IsLinkLocalUnicast() || addr.Zone() != "" {
		return false
	}
	return addr.Is4() || in.KernelIPv6
}

func (in RuntimeInput) ipv6() bool {
	return in.KernelIPv6 && in.Settings.IPv6.Proxy
}

// wildcard is the listen address of the dual-stack listeners.
func (in RuntimeInput) wildcard() string {
	if in.KernelIPv6 {
		return "::"
	}
	return "0.0.0.0"
}
