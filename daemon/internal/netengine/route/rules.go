package route

import (
	"net"
	"net/netip"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func addressFamily(f plan.Family) int {
	if f == plan.FamilyIPv6 {
		return unix.AF_INET6
	}
	return unix.AF_INET
}

func netlinkRule(r plan.IPRule) *netlink.Rule {
	nr := netlink.NewRule()
	nr.Priority = r.Priority
	nr.Family = addressFamily(r.Family)
	if r.Mask != 0 {
		mask := r.Mask
		nr.Mark = r.Mark
		nr.Mask = &mask
	}
	nr.IifName = r.IIF
	if r.Dst.IsValid() {
		nr.Dst = ipNet(r.Dst)
	}
	if r.Goto != 0 {
		nr.Goto = r.Goto
	} else {
		nr.Table = r.Table
	}
	return nr
}

func ipNet(p netip.Prefix) *net.IPNet {
	return &net.IPNet{IP: p.Masked().Addr().AsSlice(), Mask: net.CIDRMask(p.Bits(), p.Addr().BitLen())}
}

// diffRules pairs every wanted rule with one identical kernel rule. Kernel
// rules left over are stale (including duplicates); wanted rules left over
// are missing.
func diffRules(have []netlink.Rule, want []plan.IPRule) (stale []netlink.Rule, missing []plan.IPRule) {
	used := make([]bool, len(have))
	for _, w := range want {
		found := false
		for i, h := range have {
			if !used[i] && sameRule(h, w) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			missing = append(missing, w)
		}
	}
	for i, h := range have {
		if !used[i] {
			stale = append(stale, h)
		}
	}
	return stale, missing
}

// sameRule compares the priority, family, action and every selector, so a
// foreign rule at a Satsuma priority never passes for ours.
func sameRule(h netlink.Rule, w plan.IPRule) bool {
	if h.Priority != w.Priority || h.Family != addressFamily(w.Family) || h.Invert {
		return false
	}
	if h.Src != nil || h.OifName != "" || h.UIDRange != nil || h.IPProto != 0 || h.Dport != nil || h.Sport != nil {
		return false
	}
	return sameAction(h, w) && sameMark(h, w) && h.IifName == w.IIF && sameDst(h.Dst, w.Dst)
}

func sameAction(h netlink.Rule, w plan.IPRule) bool {
	if w.Goto != 0 {
		return h.Goto == w.Goto
	}
	return h.Goto <= 0 && h.Table == w.Table
}

func sameMark(h netlink.Rule, w plan.IPRule) bool {
	if w.Mask == 0 {
		return h.Mark == 0 && (h.Mask == nil || *h.Mask == 0)
	}
	return h.Mark == w.Mark && h.Mask != nil && *h.Mask == w.Mask
}

func sameDst(h *net.IPNet, w netip.Prefix) bool {
	if !w.IsValid() {
		return h == nil || isDefault(h)
	}
	if h == nil {
		return false
	}
	addr, ok := netip.AddrFromSlice(h.IP)
	if !ok {
		return false
	}
	ones, _ := h.Mask.Size()
	return netip.PrefixFrom(addr.Unmap(), ones) == w.Masked()
}

func isDefault(n *net.IPNet) bool {
	ones, _ := n.Mask.Size()
	return ones == 0
}
