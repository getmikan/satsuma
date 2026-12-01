package nft

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func matchText(t plan.Table, m plan.Match) (string, error) {
	switch m := m.(type) {
	case plan.SkUID:
		return "meta skuid " + braced(uidRangesText(m.Ranges)), nil
	case plan.SkUIDSet:
		return "meta skuid " + negation(m.Invert) + "@" + m.Set, nil
	case plan.SkGID:
		return fmt.Sprintf("meta skgid %d", m.GID), nil
	case plan.L4Proto:
		return "meta l4proto " + braced(protoNames(m.Protos)), nil
	case plan.DPort:
		return "th dport " + braced(portsText(m.Ports)), nil
	case plan.Ifname:
		return m.Dir.String() + " " + braced(quoteAll(m.Names)), nil
	case plan.IfnameSet:
		return m.Dir.String() + " @" + m.Set, nil
	case plan.Daddr:
		return daddrText(m.Prefixes)
	case plan.DaddrSet:
		return daddrSetText(t, m.Set)
	case plan.FibDaddrLocal:
		return "fib daddr type local", nil
	case plan.Mark:
		return fmt.Sprintf("meta mark & %s == %s", hex32(m.Mask), hex32(m.Value)), nil
	case plan.SocketTransparent:
		return "socket transparent 1", nil
	}
	return "", fmt.Errorf("unknown match %T", m)
}

func actionText(a plan.Action) (string, error) {
	switch a := a.(type) {
	case plan.Verdict:
		return a.String(), nil
	case plan.Jump:
		return "jump " + a.Chain, nil
	case plan.TProxy:
		if !a.Addr.IsValid() {
			return fmt.Sprintf("tproxy to :%d accept", a.Port), nil
		}
		return fmt.Sprintf("tproxy %s to %s accept", ipKeyword(a.Addr), netip.AddrPortFrom(a.Addr, a.Port)), nil
	case plan.Redirect:
		return fmt.Sprintf("redirect to :%d", a.Port), nil
	case plan.DNAT:
		return fmt.Sprintf("dnat %s to %s", ipKeyword(a.Addr), netip.AddrPortFrom(a.Addr, a.Port)), nil
	case plan.Reject:
		return rejectText(a.With), nil
	}
	return "", fmt.Errorf("unknown action %T", a)
}

func rejectText(k plan.RejectKind) string {
	switch k {
	case plan.RejectTCPReset:
		return "reject with tcp reset"
	case plan.RejectAdminProhibited:
		return "reject with icmpx admin-prohibited"
	}
	return "reject"
}

func negation(invert bool) string {
	if invert {
		return "!= "
	}
	return ""
}

func uidRangesText(ranges []plan.UIDRange) []string {
	out := make([]string, len(ranges))
	for i, r := range ranges {
		if r.Single() {
			out[i] = fmt.Sprint(r.First)
		} else {
			out[i] = fmt.Sprintf("%d-%d", r.First, r.Last)
		}
	}
	return out
}

func protoNames(protos []plan.Proto) []string {
	out := make([]string, len(protos))
	for i, p := range protos {
		out[i] = p.String()
	}
	return out
}

func portsText(ports []uint16) []string {
	out := make([]string, len(ports))
	for i, p := range ports {
		out[i] = fmt.Sprint(p)
	}
	return out
}

func quoteAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = quote(n)
	}
	return out
}

func daddrText(prefixes []netip.Prefix) (string, error) {
	if len(prefixes) == 0 {
		return "", fmt.Errorf("daddr match without prefixes")
	}
	texts := make([]string, len(prefixes))
	for i, p := range prefixes {
		texts[i] = prefixText(p)
	}
	return ipKeyword(prefixes[0].Addr()) + " daddr " + braced(texts), nil
}

func daddrSetText(t plan.Table, name string) (string, error) {
	set, ok := t.Set(name)
	if !ok || set.Kind.Family() == plan.FamilyAny {
		return "", fmt.Errorf("daddr match on unknown address set %q", name)
	}
	keyword := "ip"
	if set.Kind == plan.SetIPv6 {
		keyword = "ip6"
	}
	return keyword + " daddr @" + name, nil
}

func ipKeyword(a netip.Addr) string {
	if a.Is4() {
		return "ip"
	}
	return "ip6"
}

// prefixText prints host prefixes as bare addresses, as nft does.
func prefixText(p netip.Prefix) string {
	if p.IsSingleIP() {
		return p.Addr().String()
	}
	return strings.ToLower(p.String())
}
