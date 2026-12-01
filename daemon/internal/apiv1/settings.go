package apiv1

// ProxyMode is the requested data plane.
type ProxyMode string

const (
	ModeTProxy   ProxyMode = "tproxy"
	ModeTUN      ProxyMode = "tun"
	ModeRedirect ProxyMode = "redirect"
	ModeMixed    ProxyMode = "mixed"
)

// SplitMode selects which apps are proxied.
type SplitMode string

const (
	SplitAll     SplitMode = "all"
	SplitInclude SplitMode = "include"
	SplitExclude SplitMode = "exclude"
)

// HotspotPolicy decides what happens to traffic of tethered clients.
type HotspotPolicy string

const (
	HotspotBypass HotspotPolicy = "bypass"
	HotspotProxy  HotspotPolicy = "proxy"
)

// TunStack is the Citrus TUN network stack.
type TunStack string

const (
	StackMixed  TunStack = "mixed"
	StackSystem TunStack = "system"
	StackGvisor TunStack = "gvisor"
	StackMips   TunStack = "mips"
)

// CongestionController is the TCP congestion controller of the mips stack.
type CongestionController string

const (
	CongestionBBR   CongestionController = "bbr"
	CongestionBBR3  CongestionController = "bbr3"
	CongestionCubic CongestionController = "cubic"
	CongestionReno  CongestionController = "reno"
)

// LogLevel is the Citrus and daemon log level.
type LogLevel string

const (
	LogDebug   LogLevel = "debug"
	LogInfo    LogLevel = "info"
	LogWarning LogLevel = "warning"
	LogError   LogLevel = "error"
	LogSilent  LogLevel = "silent"
)

// CaRoots is Citrus tls.ca-roots.
type CaRoots string

const (
	CaRootsBoth   CaRoots = "both"
	CaRootsBundle CaRoots = "bundle"
	CaRootsSystem CaRoots = "system"
)

// DesyncMethod is a preset of the Citrus type: desync outbound.
type DesyncMethod string

const (
	DesyncTLSRec   DesyncMethod = "tlsrec"
	DesyncSplit    DesyncMethod = "split"
	DesyncDisorder DesyncMethod = "disorder"
	DesyncFake     DesyncMethod = "fake"
)

// AppRef identifies an app in an Android user.
type AppRef struct {
	Package string `json:"package"`
	UserID  int    `json:"user_id"`
}

// LockedApp is an app under the Anti-Leak Lock.
type LockedApp struct {
	Package          string `json:"package"`
	UserID           int    `json:"user_id"`
	AllowTrustedHome bool   `json:"allow_trusted_home"`
}

// TrustedWifi is a home network: both SSID and BSSID must match.
type TrustedWifi struct {
	SSID  string `json:"ssid"`
	BSSID string `json:"bssid"`
	Label string `json:"label"`
}

type SplitSettings struct {
	Mode SplitMode    `json:"mode"`
	Apps List[AppRef] `json:"apps"`
}

type GuardSettings struct {
	Enabled bool            `json:"enabled"`
	Locked  List[LockedApp] `json:"locked"`
}

type AutomationSettings struct {
	PauseOnTrustedWifi bool `json:"pause_on_trusted_wifi"`
}

type HotspotSettings struct {
	Policy HotspotPolicy `json:"policy"`
}

type DNSSettings struct {
	RejectDoT853 bool `json:"reject_dot_853"`
}

type IPv6Settings struct {
	Proxy          bool         `json:"proxy"`
	LeakPrevention bool         `json:"leak_prevention"`
	ExcludeIfaces  List[string] `json:"exclude_ifaces"`
}

type TunSettings struct {
	Stack                TunStack             `json:"stack"`
	CongestionController CongestionController `json:"congestion_controller"`
}

type DesyncSettings struct {
	Enabled bool         `json:"enabled"`
	Method  DesyncMethod `json:"method"`
	Domains List[string] `json:"domains"`
}

type CoreSettings struct {
	LogLevel         LogLevel       `json:"log_level"`
	CaRoots          CaRoots        `json:"ca_roots"`
	BitTorrentDirect bool           `json:"bittorrent_direct"`
	Desync           DesyncSettings `json:"desync"`
}

// Settings is the whole persisted daemon configuration. settings.update
// replaces it as a unit with compare-and-swap on Revision.
type Settings struct {
	Revision        int64              `json:"revision"`
	Autostart       bool               `json:"autostart"`
	Mode            ProxyMode          `json:"mode"`
	ActiveProfileID string             `json:"active_profile_id"`
	Split           SplitSettings      `json:"split"`
	Guard           GuardSettings      `json:"guard"`
	TrustedWifi     List[TrustedWifi]  `json:"trusted_wifi"`
	Automation      AutomationSettings `json:"automation"`
	Hotspot         HotspotSettings    `json:"hotspot"`
	DNS             DNSSettings        `json:"dns"`
	IPv6            IPv6Settings       `json:"ipv6"`
	Tun             TunSettings        `json:"tun"`
	Core            CoreSettings       `json:"core"`
}

// SettingsUpdateParams are the params of settings.update.
type SettingsUpdateParams struct {
	Settings Settings `json:"settings"`
}

// DefaultSettings are written on the first start of the daemon.
func DefaultSettings() Settings {
	return Settings{
		Revision:    1,
		Mode:        ModeTProxy,
		Split:       SplitSettings{Mode: SplitAll, Apps: List[AppRef]{}},
		Guard:       GuardSettings{Enabled: true, Locked: List[LockedApp]{}},
		Hotspot:     HotspotSettings{Policy: HotspotBypass},
		DNS:         DNSSettings{RejectDoT853: true},
		IPv6:        IPv6Settings{Proxy: true, LeakPrevention: true, ExcludeIfaces: List[string]{}},
		Tun:         TunSettings{Stack: StackMixed, CongestionController: CongestionBBR},
		TrustedWifi: List[TrustedWifi]{},
		Core: CoreSettings{
			LogLevel: LogInfo,
			CaRoots:  CaRootsBoth,
			Desync:   DesyncSettings{Method: DesyncTLSRec, Domains: List[string]{}},
		},
	}
}
