package iptables

import "github.com/getmikan/satsuma/daemon/internal/netengine/plan"

// family is the address family one iptables-restore run applies to.
type family uint8

const (
	ipv4 family = iota + 1
	ipv6
)

// families lists IPv4 and, when asked for, IPv6.
func families(withIPv6 bool) []family {
	if withIPv6 {
		return []family{ipv4, ipv6}
	}
	return []family{ipv4}
}

func (f family) String() string {
	if f == ipv6 {
		return ip6tablesBase
	}
	return iptablesBase
}

func (f family) restore(b Binaries) string {
	if f == ipv6 {
		return b.Restore6
	}
	return b.Restore4
}

func (f family) save(b Binaries) string {
	if f == ipv6 {
		return b.Save6
	}
	return b.Save4
}

// includes reports whether a rule of the given plan family belongs here.
func (f family) includes(pf plan.Family) bool {
	switch pf {
	case plan.FamilyIPv4:
		return f == ipv4
	case plan.FamilyIPv6:
		return f == ipv6
	}
	return true
}

func (f family) matchesAddr(is4 bool) bool { return is4 == (f == ipv4) }

func (f family) rejectWith(k plan.RejectKind) string {
	switch {
	case k == plan.RejectTCPReset:
		return "tcp-reset"
	case k == plan.RejectAdminProhibited && f == ipv6:
		return "icmp6-adm-prohibited"
	case k == plan.RejectAdminProhibited:
		return "icmp-admin-prohibited"
	case f == ipv6:
		return "icmp6-port-unreachable"
	}
	return "icmp-port-unreachable"
}
