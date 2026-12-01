// Package netmon watches the network state of the device: links, addresses
// and routes through rtnetlink, the connected Wi-Fi through the framework's
// shell commands, and the DNS servers of the default network. It publishes an
// apiv1.NetworkSnapshot whenever something that matters changed.
package netmon

import (
	"net/netip"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Interface name prefixes by kind. Android names interfaces by driver and
// role; there is no other way to tell them apart without nl80211 or the
// tethering service.
var (
	cellularPrefixes = []string{"rmnet", "ccmni", "clat", "seth_lte", "ccinet", "pdp"}
	vpnPrefixes      = []string{"ppp", "ipsec"}
	tetherPrefixes   = []string{"ap", "softap", "swlan", "rndis", "usb", "ncm", "bt-pan"}
	// clatPrefix is the 464XLAT interface stacked on its base (v4-rmnet_data0).
	clatPrefix = "v4-"
)

// classifyName returns the kind of an interface from its name alone.
func classifyName(name string) apiv1.InterfaceKind {
	switch {
	case name == "lo":
		return apiv1.IfaceLoopback
	case name == netengine.TunDevice || strings.HasPrefix(name, "tun"):
		return apiv1.IfaceTun
	case strings.HasPrefix(name, clatPrefix):
		if base := classifyName(strings.TrimPrefix(name, clatPrefix)); base != apiv1.IfaceOther {
			return base
		}
		return apiv1.IfaceCellular
	case hasAnyPrefix(name, cellularPrefixes):
		return apiv1.IfaceCellular
	case hasAnyPrefix(name, vpnPrefixes):
		return apiv1.IfaceVPN
	case hasAnyPrefix(name, tetherPrefixes):
		return apiv1.IfaceTether
	case strings.HasPrefix(name, "wlan"):
		return apiv1.IfaceWifi
	case strings.HasPrefix(name, "eth"):
		return apiv1.IfaceEthernet
	}
	return apiv1.IfaceOther
}

// classify refines classifyName with the link state: a secondary wlan
// interface (wlan1, wlan2, ...) that serves an IPv4 subnet and does not
// carry the default route is the soft AP of the hotspot.
func classify(link Link, defaults defaultIfaces) apiv1.InterfaceKind {
	kind := classifyName(link.Name)
	if kind != apiv1.IfaceWifi || !isSecondaryWlan(link.Name) || !link.Up || defaults.has(link.Name) {
		return kind
	}
	for _, addr := range link.Addrs {
		if addr.Addr().Is4() {
			return apiv1.IfaceTether
		}
	}
	return kind
}

func isSecondaryWlan(name string) bool {
	digits, ok := strings.CutPrefix(name, "wlan")
	if !ok || digits == "" || digits == "0" {
		return false
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func hasAnyPrefix(name string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// servedPrefix is an address of the device that names a subnet tethered
// clients use; link-local addresses never do.
func servedPrefix(addr netip.Prefix) bool {
	return !addr.Addr().IsLinkLocalUnicast() && !addr.Addr().IsLoopback()
}
