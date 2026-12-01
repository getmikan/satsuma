// Package netengine is the contract between the daemon (actor, cmd/satsumad)
// and the network engine that owns the packet filter (nftables, or
// iptables-restore as the fallback), policy routing and the Anti-Leak Lock.
//
// This package holds only the contract: types, constants and the pure
// EffectiveMode rule. Implementations live in sub-packages (planner, nft,
// iptables, route, guard, probe) and are composed by netengine/engine.New.
// Changing an exported name here is a contract change for the coordinator.
package netengine

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
)

// Mode is the data plane the proxy table implements.
type Mode uint8

const (
	// ModeOff means no satsuma_proxy table and no data or DNS routing rules.
	// The guard is independent and may still be active.
	ModeOff Mode = iota
	// ModeTProxy marks proxied TCP and UDP in mangle OUTPUT, routes them to
	// loopback through table 2024 and diverts them in PREROUTING with TPROXY.
	ModeTProxy
	// ModeTUN leaves the data plane to the Citrus TUN device (sing-tun
	// auto-route, table 2022); the engine adds only the DNS plane, hotspot
	// bypass rules and IPv6 leak prevention.
	ModeTUN
	// ModeRedirect sends proxied TCP to the redir port with NAT REDIRECT and
	// rejects UDP/443 (QUIC) of proxied uids so apps fall back to TCP.
	ModeRedirect
	// ModeMixed is REDIRECT for TCP plus the TUN device for UDP.
	ModeMixed
)

func (m Mode) String() string {
	switch m {
	case ModeOff:
		return "off"
	case ModeTProxy:
		return "tproxy"
	case ModeTUN:
		return "tun"
	case ModeRedirect:
		return "redirect"
	case ModeMixed:
		return "mixed"
	}
	return "unknown"
}

// UsesTun reports whether Citrus must run its TUN device for the mode.
func (m Mode) UsesTun() bool { return m == ModeTUN || m == ModeMixed }

// ScopeKind selects how ProxyScope.UIDs is read.
type ScopeKind uint8

const (
	// ScopeAllApps proxies every app uid: uid % PerUserRange >= AppUIDStart.
	// System uids (0..9999 of every user) are never proxied.
	ScopeAllApps ScopeKind = iota
	// ScopeInclude proxies only the listed uids.
	ScopeInclude
	// ScopeExclude proxies every app uid except the listed ones.
	ScopeExclude
)

// ProxyScope selects the local sockets the data plane proxies, by owner uid.
// UIDs are full Android uids (userID*PerUserRange + appID).
type ProxyScope struct {
	Kind ScopeKind
	UIDs []uint32
	// Users are the Android users on the device (0, 10, ...). ScopeAllApps
	// and ScopeExclude expand to the app uid range
	// [u*PerUserRange+AppUIDStart, u*PerUserRange+PerUserRange-1] of each.
	Users []uint32
}

// HotspotPolicy decides what happens to traffic of tethered clients.
type HotspotPolicy uint8

const (
	// HotspotBypass keeps tethered traffic away from the proxy: no PREROUTING
	// interception, and in TUN modes rules 8000-8003 goto the sing-tun nop rule.
	HotspotBypass HotspotPolicy = iota
	// HotspotProxy intercepts tethered TCP/UDP and DNS like local traffic.
	HotspotProxy
)

// Hotspot is the live tethering state reported by netmon.
type Hotspot struct {
	Policy HotspotPolicy
	// Ifaces are the tether interfaces that are up (wlan1, ap0, swlan0,
	// rndis0, ncm0, bt-pan, ...).
	Ifaces []string
	// CIDRs are the subnets served on those interfaces (IPv4 and IPv6).
	CIDRs []netip.Prefix
}

// DNSPlane is the independent DNS control plane: TCP+UDP/53 of every uid
// except the core (skuid CoreUID && skgid CoreGID) is marked with DNSMark,
// routed through DNSTable and DNATed to the Citrus DNS listener on DNSPort.
type DNSPlane struct {
	Enabled bool
	// RejectDoT853 rejects TCP/853 so Android Private DNS in automatic mode
	// falls back to port 53. It never edits settings global private_dns_mode.
	RejectDoT853 bool
}

// IPv6Policy controls the IPv6 side of the data plane.
type IPv6Policy struct {
	// Proxy carries IPv6 through the data plane (dual-stack TPROXY/REDIRECT).
	Proxy bool
	// LeakPrevention rejects non-loopback IPv6 of the app uids in Scope
	// (uid % PerUserRange >= AppUIDStart) while the data plane does not carry
	// IPv6. Apps outside the scope keep their IPv6, and system uids 0..9999
	// (IMS, VoLTE, VoWiFi) are never touched.
	LeakPrevention bool
	// ExcludeIfaces are output interfaces leak prevention never rejects on;
	// a trailing '*' matches a name prefix.
	ExcludeIfaces []string
}

// Ports are the Citrus listeners the rules point at.
type Ports struct {
	TProxy uint16
	Redir  uint16
	DNS    uint16
}

// DesiredState is everything ApplyProxy needs to build satsuma_proxy, the
// policy routing for the data and DNS planes, and the hotspot bypass rules.
type DesiredState struct {
	Mode  Mode
	Scope ProxyScope
	// LocalAddrs are the device's own addresses (@local_ips4 / @local_ips6):
	// traffic to them is never proxied.
	LocalAddrs []netip.Prefix
	Hotspot    Hotspot
	DNS        DNSPlane
	IPv6       IPv6Policy
	Ports      Ports
	// TunDevice is the Citrus TUN device name in TUN and mixed modes.
	TunDevice string
}

// ProxyDynamic is the part of DesiredState that changes with the network and
// is updated in place, without rebuilding satsuma_proxy: elements of
// @local_ips4/@local_ips6 are added and stale ones removed, hotspot sets and
// rules 8000-8003 follow the tether interfaces.
type ProxyDynamic struct {
	LocalAddrs []netip.Prefix
	Hotspot    Hotspot
}

// GuardState is the Anti-Leak Lock, table inet satsuma_guard (filter OUTPUT,
// priority 0). It is independent of the proxy: it is raised by
// "satsumad early-guard" in post-fs-data before Zygote and survives stop,
// restart, mode changes and Citrus crashes.
//
// For a uid in LockedUIDs only these packets pass: oifname "lo", oifname in
// ActiveTunIfaces, packets already diverted into Citrus (DataMark set, or
// destination rewritten to a local address by REDIRECT/DNAT), and, for uids
// in HomeOKUIDs, oifname in TrustedHomeIfaces. Everything else, IPv4 and
// IPv6, TCP, UDP/QUIC, DoT/853 and DoH alike, is rejected (tcp reset or
// icmpx admin-prohibited) and counted.
type GuardState struct {
	Enabled bool
	// LockedUIDs are full uids (userID*PerUserRange + appID).
	LockedUIDs []uint32
	// HomeOKUIDs is the subset of LockedUIDs allowed on a trusted home Wi-Fi.
	HomeOKUIDs []uint32
	// TrustedHomeIfaces holds the Wi-Fi interface only while the connected
	// SSID and BSSID match a trusted network and Wi-Fi is the default route.
	// Cellular interfaces (rmnet*, ccmni*, ...) are never allowed here.
	TrustedHomeIfaces []string
	// ActiveTunIfaces holds the TUN device only while Citrus is ready in TUN
	// or mixed mode; the daemon clears it the moment Citrus exits.
	ActiveTunIfaces []string
}

// BackendKind is the packet filter implementation in use.
type BackendKind uint8

const (
	BackendNone BackendKind = iota
	BackendNftables
	BackendIptables
)

func (b BackendKind) String() string {
	switch b {
	case BackendNftables:
		return "nftables"
	case BackendIptables:
		return "iptables"
	}
	return "none"
}

// Capabilities are probed at runtime by trying the feature (a throwaway
// table or chain that is removed right after), never from /proc/config.gz.
type Capabilities struct {
	Nftables  bool
	NftTProxy bool
	NftSocket bool
	// IptablesRestore: iptables-restore runs *mangle, *nat and *filter.
	IptablesRestore bool
	// Ip6tablesRestore: ip6tables-restore runs *filter and *mangle, all the
	// guard, IPv6 leak prevention and IPv6 TPROXY need.
	Ip6tablesRestore bool
	// Ip6tablesNat: ip6tables also runs *nat (ip6table_nat, often missing on
	// GKI kernels). Without it the iptables backend leaves out IPv6 REDIRECT
	// and the IPv6 DNS DNAT, and nothing else.
	Ip6tablesNat bool
	XtTProxy     bool
	// XtTProxy6 is XtTProxy for ip6tables: without it the iptables backend
	// runs TPROXY on IPv4 only and leak prevention covers the IPv6 of the
	// proxied apps.
	XtTProxy6 bool
	// XtAddrtype and XtAddrtype6: -m addrtype works in iptables and
	// ip6tables. Without it the iptables backend renders "the destination is
	// local" as the loopback prefix (the backend finds this out by itself as
	// well, since the guard is applied without a probe).
	XtAddrtype    bool
	XtAddrtype6   bool
	IPv6          bool
	TunDevice     bool
	KernelRelease string
}

// GuardCounters are the reject counters of satsuma_guard.
type GuardCounters struct {
	Packets uint64
	Bytes   uint64
}

// Residue lists what TeardownProxy left behind (tables, chains, ip rules,
// routes), one human-readable item each. Empty means clean.
type Residue struct {
	Items []string
}

// Clean reports whether nothing was left behind.
func (r Residue) Clean() bool { return len(r.Items) == 0 }

// Options configure engine.New.
type Options struct {
	// Backend forces a backend; BackendNone selects automatically: nftables
	// when the probe succeeds, otherwise iptables-restore.
	Backend BackendKind
	// IptablesRestore and Ip6tablesRestore are binary paths; empty means
	// looking them up in PATH and then /system/bin.
	IptablesRestore  string
	Ip6tablesRestore string
	Logger           *slog.Logger
}

// Engine applies network state. Every method is idempotent and atomic from
// the kernel's point of view: a failed call leaves the previous state in
// place. Methods may be called from one goroutine at a time (the actor).
type Engine interface {
	// Probe tests the kernel features at runtime and caches the result.
	Probe(ctx context.Context) (Capabilities, error)
	// Backend reports the packet filter chosen after Probe.
	Backend() BackendKind
	// PrepareProxy puts in place, before the core binds its listeners, the
	// part of satsuma_proxy that keeps the DNS, TPROXY and REDIRECT ports
	// local: the INPUT filter of s (lo, and the tether interfaces with
	// HotspotProxy), without policy routing or a data plane. ApplyProxy then
	// replaces the table atomically, the filter included, so the listeners
	// never answer the network; TeardownProxy and recover-clean remove it like
	// the full table. With a proxy already applied it does nothing.
	PrepareProxy(ctx context.Context, s DesiredState) error
	// ApplyProxy creates or atomically replaces satsuma_proxy, the DNS plane
	// and the policy routing (rules 7998/7999, tables 2024/2025, hotspot
	// rules 8000-8003). ModeOff is the same as TeardownProxy.
	ApplyProxy(ctx context.Context, s DesiredState) error
	// UpdateProxyDynamic updates local addresses and hotspot state in place.
	UpdateProxyDynamic(ctx context.Context, d ProxyDynamic) error
	// TeardownProxy removes satsuma_proxy, the DNS plane, rules and routes
	// atomically (fail-open for ordinary apps). It never touches the guard.
	TeardownProxy(ctx context.Context) error
	// ApplyGuardOnly creates or updates satsuma_guard and nothing else; sets
	// are replaced atomically. Used by early-guard before Zygote and by the
	// daemon on every guard change. Enabled=false removes the guard.
	ApplyGuardOnly(ctx context.Context, g GuardState) error
	// TeardownGuard removes satsuma_guard (uninstall or guard disabled).
	TeardownGuard(ctx context.Context) error
	// GuardCounters reads the reject counters of satsuma_guard.
	GuardCounters(ctx context.Context) (GuardCounters, error)
	// VerifyClean reports anything of satsuma_proxy, its rules and routes
	// that is still in the kernel.
	VerifyClean(ctx context.Context) (Residue, error)
	// Describe renders the Satsuma tables, chains, rules, sets, ip rules and
	// routes for diagnostics (satsumad diag, device-verify.sh).
	Describe(ctx context.Context) (string, error)
	// Reassert checks that the state last applied by ApplyProxy and
	// ApplyGuardOnly is still in the kernel (tables, chains, jumps from the
	// built-in chains, ip rules and routes) and re-applies whatever is
	// missing, e.g. after netd flushed its built-in chains or another root
	// tool removed a table. It reports whether anything was restored. It
	// only reads when nothing is missing; the daemon calls it from its poll.
	Reassert(ctx context.Context) (restored bool, err error)
}

var (
	// ErrUnsupported means a kernel capability needed for the request is missing.
	ErrUnsupported = errors.New("netengine: unsupported by the kernel")
	// ErrInvalidState means the DesiredState or GuardState is inconsistent.
	ErrInvalidState = errors.New("netengine: invalid state")
)
