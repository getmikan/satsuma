package apiv1

import "time"

// InterfaceKind classifies a network interface.
type InterfaceKind string

const (
	IfaceWifi     InterfaceKind = "wifi"
	IfaceCellular InterfaceKind = "cellular"
	IfaceEthernet InterfaceKind = "ethernet"
	IfaceTether   InterfaceKind = "tether"
	IfaceVPN      InterfaceKind = "vpn"
	IfaceTun      InterfaceKind = "tun"
	IfaceLoopback InterfaceKind = "loopback"
	IfaceOther    InterfaceKind = "other"
)

// PrivateDNSMode is Android's Private DNS mode.
type PrivateDNSMode string

const (
	PrivateDNSOff           PrivateDNSMode = "off"
	PrivateDNSOpportunistic PrivateDNSMode = "opportunistic"
	PrivateDNSHostname      PrivateDNSMode = "hostname"
	PrivateDNSUnknown       PrivateDNSMode = "unknown"
)

type DefaultRoute struct {
	Iface   string `json:"iface"`
	Gateway string `json:"gateway"`
}

type WifiInfo struct {
	Iface        string `json:"iface"`
	SSID         string `json:"ssid"`
	BSSID        string `json:"bssid"`
	DefaultRoute bool   `json:"default_route"`
}

type NetInterface struct {
	Name  string        `json:"name"`
	Index int           `json:"index"`
	Kind  InterfaceKind `json:"kind"`
	Up    bool          `json:"up"`
	MTU   int           `json:"mtu"`
	Addrs List[string]  `json:"addrs"`
}

type HotspotInfo struct {
	Active bool         `json:"active"`
	Ifaces List[string] `json:"ifaces"`
	CIDRs  List[string] `json:"cidrs"`
}

type PrivateDNS struct {
	Mode     PrivateDNSMode `json:"mode"`
	Hostname string         `json:"hostname"`
}

// NetworkSnapshot is the result of network.snapshot and the payload of
// network.changed.
type NetworkSnapshot struct {
	TakenAt    time.Time          `json:"taken_at"`
	DefaultV4  *DefaultRoute      `json:"default_v4"`
	DefaultV6  *DefaultRoute      `json:"default_v6"`
	Wifi       *WifiInfo          `json:"wifi"`
	Interfaces List[NetInterface] `json:"interfaces"`
	Hotspot    HotspotInfo        `json:"hotspot"`
	DNSServers List[string]       `json:"dns_servers"`
	PrivateDNS PrivateDNS         `json:"private_dns"`
}

// NetworkReport carries LinkProperties of the default network from the app.
type NetworkReport struct {
	Interface  string       `json:"interface"`
	DNSServers List[string] `json:"dns_servers"`
	PrivateDNS PrivateDNS   `json:"private_dns"`
}
