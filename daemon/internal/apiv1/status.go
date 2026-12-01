package apiv1

import "time"

// DaemonState is the state of the daemon's proxy lifecycle.
type DaemonState string

const (
	StateStopped    DaemonState = "stopped"
	StateStarting   DaemonState = "starting"
	StateRunning    DaemonState = "running"
	StateRestarting DaemonState = "restarting"
	StatePaused     DaemonState = "paused"
	StateFailsafe   DaemonState = "failsafe"
	StateStopping   DaemonState = "stopping"
)

// NetBackend is the packet filter in use.
type NetBackend string

const (
	BackendNone     NetBackend = "none"
	BackendNftables NetBackend = "nftables"
	BackendIptables NetBackend = "iptables"
)

// Capabilities are the kernel features found by the runtime probe.
type Capabilities struct {
	Nftables         bool   `json:"nftables"`
	NftTProxy        bool   `json:"nft_tproxy"`
	NftSocket        bool   `json:"nft_socket"`
	IptablesRestore  bool   `json:"iptables_restore"`
	Ip6tablesRestore bool   `json:"ip6tables_restore"`
	XtTProxy         bool   `json:"xt_tproxy"`
	IPv6             bool   `json:"ipv6"`
	TunDevice        bool   `json:"tun_device"`
	KernelRelease    string `json:"kernel_release"`
}

type DaemonInfo struct {
	Version    string    `json:"version"`
	Commit     string    `json:"commit"`
	APIVersion int       `json:"api_version"`
	PID        int       `json:"pid"`
	StartedAt  time.Time `json:"started_at"`
	// AgeKeyConfigured reports a stored age identity (secrets.set_age_key).
	AgeKeyConfigured bool `json:"age_key_configured"`
}

type CitrusInfo struct {
	Running        bool   `json:"running"`
	Ready          bool   `json:"ready"`
	PID            int    `json:"pid"`
	Version        string `json:"version"`
	Core           string `json:"core"`
	Restarts       int    `json:"restarts"`
	LastExit       string `json:"last_exit"`
	ControllerAddr string `json:"controller_addr"`
}

type EngineInfo struct {
	Backend      NetBackend   `json:"backend"`
	Capabilities Capabilities `json:"capabilities"`
}

type LockedAppStatus struct {
	Package          string `json:"package"`
	UserID           int    `json:"user_id"`
	UID              int64  `json:"uid"`
	AllowTrustedHome bool   `json:"allow_trusted_home"`
	Resolved         bool   `json:"resolved"`
}

// GuardStatus is the live state of the Anti-Leak Lock.
type GuardStatus struct {
	Enabled           bool                  `json:"enabled"`
	Active            bool                  `json:"active"`
	Locked            List[LockedAppStatus] `json:"locked"`
	TrustedHomeActive bool                  `json:"trusted_home_active"`
	ActiveTunIfaces   List[string]          `json:"active_tun_ifaces"`
	BlockedPackets    int64                 `json:"blocked_packets"`
	BlockedBytes      int64                 `json:"blocked_bytes"`
	UpdatedAt         time.Time             `json:"updated_at"`
}

type NetworkSummary struct {
	DefaultIface  string `json:"default_iface"`
	WifiSSID      string `json:"wifi_ssid"`
	OnTrustedWifi bool   `json:"on_trusted_wifi"`
	HotspotActive bool   `json:"hotspot_active"`
}

type ProfileRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DaemonStatus is the result of daemon.status and proxy.* and the payload
// of status.changed.
type DaemonStatus struct {
	State         DaemonState    `json:"state"`
	StateSince    time.Time      `json:"state_since"`
	Mode          ProxyMode      `json:"mode"`
	EffectiveMode *ProxyMode     `json:"effective_mode"`
	Reason        string         `json:"reason"`
	Daemon        DaemonInfo     `json:"daemon"`
	Citrus        CitrusInfo     `json:"citrus"`
	Engine        EngineInfo     `json:"engine"`
	Guard         GuardStatus    `json:"guard"`
	Network       NetworkSummary `json:"network"`
	ActiveProfile *ProfileRef    `json:"active_profile"`
}
