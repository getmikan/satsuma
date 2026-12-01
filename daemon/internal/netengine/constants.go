package netengine

import (
	"math"
	"net/netip"
)

// Table, set and mark layout. Marks use bits 24 and 25 only and are always
// OR-ed into the existing mark (meta mark set meta mark | X): the lower bits
// carry netd's fwmark (netId, permissions) and must never change.
const (
	ProxyTableName = "satsuma_proxy"
	GuardTableName = "satsuma_guard"

	SetLockedUIDs        = "locked_uids"
	SetHomeOKUIDs        = "locked_uids_home_ok"
	SetTrustedHomeIfaces = "trusted_home_ifaces"
	SetActiveTunIfaces   = "active_tun_ifaces"
	SetLocalIPs4         = "local_ips4"
	SetLocalIPs6         = "local_ips6"

	// DNS control plane: bit 25, table 2025, rule priority 7998,
	// "local default dev lo" in v4 and v6.
	DNSMark         uint32 = 0x02000000
	DNSMask         uint32 = 0x02000000
	DNSTable               = 2025
	DNSRulePriority        = 7998

	// Data plane (TPROXY): bit 24, table 2024, rule priority 7999,
	// "local default dev lo" in v4 (and v6 when IPv6 is proxied).
	DataMark         uint32 = 0x01000000
	DataMask         uint32 = 0x01000000
	DataTable               = 2024
	DataRulePriority        = 7999

	// Hotspot bypass in TUN modes: goto the sing-tun nop rule so tethered
	// traffic skips the TUN rules and continues with netd's rules.
	HotspotBypassIIF4Priority  = 8000
	HotspotBypassIIF6Priority  = 8001
	HotspotBypassCIDR4Priority = 8002
	HotspotBypassCIDR6Priority = 8003
	TunNopPriority             = TunRuleIndex + 10

	// Citrus TUN (sing-tun auto-route).
	TunTable      = 2022
	TunRuleIndex  = 9000
	TunDevice     = "satsuma0"
	TunMTU        = 9000
	TunGSOMaxSize = 65535

	// Process identities. Citrus runs as uid 0 with primary gid CoreGID;
	// the self-bypass of the data and DNS planes matches skuid CoreUID AND
	// skgid CoreGID, so netd and system resolvers (0:0) stay under control.
	CoreUID   = 0
	CoreGID   = 3005
	DaemonGID = 3006

	// Android uid layout.
	PerUserRange = 100000
	AppUIDStart  = 10000
	// MaxUserID is the largest Android user whose app uid range
	// [u*PerUserRange+AppUIDStart, u*PerUserRange+PerUserRange-1] fits a uint32.
	MaxUserID = (math.MaxUint32 - (PerUserRange - 1)) / PerUserRange

	// Citrus listeners the rules point at. They are below 1024 on purpose:
	// apps have no CAP_NET_BIND_SERVICE, so none can bind or share them
	// (SO_REUSEADDR) to read or answer the device's DNS (SAT-001). The filter
	// INPUT rules of the proxy table accept them only from lo and, with
	// HotspotProxy, from the tether interfaces.
	DNSPort    = 953
	TProxyPort = 954
	RedirPort  = 955
)

// UID returns the full Android uid of an app in a user.
func UID(userID, appID uint32) uint32 { return userID*PerUserRange + appID }

// IsAppUID reports whether uid belongs to an app (not a system uid).
func IsAppUID(uid uint32) bool { return uid%PerUserRange >= AppUIDStart }

// ReservedPrefixes4 are IPv4 destinations the data plane never proxies
// (besides @local_ips4 and the hotspot subnets). 198.18.0.0/15 is not here:
// it is the fake-ip range and must reach the proxy.
var ReservedPrefixes4 = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

// ReservedPrefixes6 are IPv6 destinations the data plane never proxies.
// 64:ff9b::/96 (NAT64) is not here: it carries internet traffic.
var ReservedPrefixes6 = []netip.Prefix{
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
}
