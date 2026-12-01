package iptables

import (
	"fmt"
	"net/netip"
	"strconv"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

const (
	targetReturn = "RETURN"
	targetDrop   = "DROP"
)

// targets returns the "-j ..." part of every iptables rule one plan rule
// needs. A mark with a verdict takes two rules (MARK does not terminate);
// TPROXY carries the mark itself. Accept becomes RETURN: it must end the
// Satsuma chain without skipping netd's rules after the jump, which is what
// accept means for a separate nftables table.
func (x expander) targets(r plan.Rule, base bool) ([][]string, error) {
	if tp, ok := r.Action.(plan.TProxy); ok {
		t, err := x.tproxyTarget(tp, r.MarkOr)
		return [][]string{t}, err
	}
	var out [][]string
	if r.MarkOr != 0 {
		out = append(out, []string{"-j", "MARK", "--or-mark", hexMark(r.MarkOr)})
		if r.Action != nil && r.Action != plan.Accept {
			return nil, fmt.Errorf("mark with %v has no iptables form", r.Action)
		}
	}
	if r.Action == nil {
		return out, nil
	}
	t, err := x.actionTarget(r.Action, base)
	if err != nil {
		return nil, err
	}
	return append(out, t), nil
}

func (x expander) actionTarget(a plan.Action, base bool) ([]string, error) {
	switch a := a.(type) {
	case plan.Verdict:
		return verdictTarget(a, base)
	case plan.Jump:
		return []string{"-j", ChainName(a.Chain)}, nil
	case plan.Redirect:
		return []string{"-j", "REDIRECT", "--to-ports", strconv.FormatUint(uint64(a.Port), 10)}, nil
	case plan.DNAT:
		if !x.fam.matchesAddr(a.Addr.Is4()) {
			return nil, fmt.Errorf("dnat to %v in an %s rule", a.Addr, x.fam)
		}
		return []string{"-j", "DNAT", "--to-destination", netip.AddrPortFrom(a.Addr, a.Port).String()}, nil
	case plan.Reject:
		return []string{"-j", "REJECT", "--reject-with", x.fam.rejectWith(a.With)}, nil
	}
	return nil, fmt.Errorf("unknown action %T", a)
}

func verdictTarget(v plan.Verdict, base bool) ([]string, error) {
	switch v {
	case plan.Accept:
		if !base {
			return nil, fmt.Errorf("accept in a regular chain has no iptables form")
		}
		return []string{"-j", targetReturn}, nil
	case plan.Return:
		return []string{"-j", targetReturn}, nil
	case plan.Drop:
		return []string{"-j", targetDrop}, nil
	}
	return nil, fmt.Errorf("unknown verdict %d", v)
}

// tproxyTarget: xt_TPROXY accepts the packet itself and sets the mark as
// (mark & ~mask) ^ value, which with value == mask is an OR.
func (x expander) tproxyTarget(tp plan.TProxy, markOr uint32) ([]string, error) {
	t := []string{"-j", "TPROXY", "--on-port", strconv.FormatUint(uint64(tp.Port), 10)}
	if tp.Addr.IsValid() {
		if !x.fam.matchesAddr(tp.Addr.Is4()) {
			return nil, fmt.Errorf("tproxy to %v in an %s rule", tp.Addr, x.fam)
		}
		t = append(t, "--on-ip", tp.Addr.String())
	}
	if markOr != 0 {
		t = append(t, "--tproxy-mark", hexMark(markOr)+"/"+hexMark(markOr))
	}
	return t, nil
}

func hexMark(v uint32) string { return fmt.Sprintf("%#x", v) }
