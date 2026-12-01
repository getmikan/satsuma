package plan

import (
	"fmt"
	"slices"
	"testing"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// everyState is the cross product the invariants are checked on: mode x
// scope x hotspot x IPv6 x DNS x backend x capabilities.
func everyState(yield func(name string, s netengine.DesiredState, caps netengine.Capabilities, backend netengine.BackendKind)) {
	modes := []netengine.Mode{netengine.ModeTProxy, netengine.ModeTUN, netengine.ModeRedirect, netengine.ModeMixed}
	scopes := []netengine.ProxyScope{
		{Kind: netengine.ScopeAllApps, Users: []uint32{0, 10}},
		{Kind: netengine.ScopeInclude, UIDs: []uint32{10123, 1010123}, Users: []uint32{0, 10}},
		{Kind: netengine.ScopeExclude, Users: []uint32{0}, UIDs: []uint32{10123}},
		{Kind: netengine.ScopeInclude, Users: []uint32{0}},
	}
	hotspots := []netengine.HotspotPolicy{netengine.HotspotBypass, netengine.HotspotProxy}
	ipv6 := []netengine.IPv6Policy{{}, {Proxy: true}, {LeakPrevention: true, ExcludeIfaces: []string{"tun*"}}}
	dns := []netengine.DNSPlane{{}, {Enabled: true}, {Enabled: true, RejectDoT853: true}}
	backends := []netengine.BackendKind{netengine.BackendNftables, netengine.BackendIptables}
	capsList := []netengine.Capabilities{capsFull, capsNoIPv6}
	for _, mode := range modes {
		for si, sc := range scopes {
			for _, hp := range hotspots {
				for vi, v6 := range ipv6 {
					for di, d := range dns {
						for _, be := range backends {
							for ci, caps := range capsList {
								s := baseState(mode)
								s.Scope, s.Hotspot.Policy, s.IPv6, s.DNS = sc, hp, v6, d
								name := fmt.Sprintf("%s/scope%d/hotspot%d/v6-%d/dns%d/%s/caps%d", mode, si, hp, vi, di, be, ci)
								yield(name, s, caps, be)
							}
						}
					}
				}
			}
		}
	}
}

func TestProxyInvariants(t *testing.T) {
	count := 0
	everyState(func(name string, s netengine.DesiredState, caps netengine.Capabilities, backend netengine.BackendKind) {
		count++
		p, err := Proxy(s, caps, backend)
		if err != nil {
			t.Errorf("%s: Proxy: %v", name, err)
			return
		}
		for _, check := range []func(NetworkPlan) error{
			checkSelfBypassFirst, checkMarksOnlyOR, checkDNSPlaneCapturesRoot, checkAcceptOnlyInBase,
			checkJumpsAndSets, checkFamilies, checkPortsHaveProtocol, checkScopeHasNoSystemUIDs,
			checkPolicyRouting,
		} {
			if err := check(p); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	})
	if count == 0 {
		t.Fatal("no states generated")
	}
}

// checkSelfBypassFirst: every chain matching socket owners starts with the
// core bypass by uid AND gid.
func checkSelfBypassFirst(p NetworkPlan) error {
	for _, name := range []string{ChainRouteOut, ChainNATOut, ChainFilterOut} {
		c, ok := p.Table.Chain(name)
		if !ok {
			continue
		}
		if !isSelfBypass(c.Rules[0]) {
			return fmt.Errorf("%s: first rule is not the uid+gid self-bypass: %+v", name, c.Rules[0])
		}
		for _, r := range c.Rules[1:] {
			if isSelfBypass(r) {
				return fmt.Errorf("%s: second self-bypass", name)
			}
		}
	}
	return nil
}

func checkMarksOnlyOR(p NetworkPlan) error {
	for _, c := range p.Table.Chains {
		for _, r := range c.Rules {
			if r.MarkOr != 0 && r.MarkOr != netengine.DataMark && r.MarkOr != netengine.DNSMark {
				return fmt.Errorf("%s: mark %#x outside bits 24 and 25", c.Name, r.MarkOr)
			}
		}
	}
	return nil
}

// checkDNSPlaneCapturesRoot: nothing before the DNS mark rule can let a
// uid 0 socket with gid 0 through, and the rule itself has no owner match.
func checkDNSPlaneCapturesRoot(p NetworkPlan) error {
	c, ok := p.Table.Chain(ChainRouteOut)
	if !ok {
		return nil
	}
	dns := slices.IndexFunc(c.Rules, func(r Rule) bool { return r.MarkOr == netengine.DNSMark })
	if dns < 0 {
		return nil
	}
	for _, m := range c.Rules[dns].Matches {
		switch m.(type) {
		case SkUID, SkGID, SkUIDSet:
			return fmt.Errorf("DNS mark rule matches the owner: %+v", c.Rules[dns])
		}
	}
	for _, r := range c.Rules[:dns] {
		if !isSelfBypass(r) {
			return fmt.Errorf("rule before the DNS plane: %+v", r)
		}
	}
	return nil
}

func checkAcceptOnlyInBase(p NetworkPlan) error {
	for _, c := range p.Table.Chains {
		for _, r := range c.Rules {
			if r.Action == Accept && !c.Base() {
				return fmt.Errorf("%s: accept in a regular chain", c.Name)
			}
		}
	}
	return nil
}

func checkJumpsAndSets(p NetworkPlan) error {
	referenced := map[string]bool{}
	for _, c := range p.Table.Chains {
		for _, r := range c.Rules {
			if err := checkRuleRefs(p.Table, c, r); err != nil {
				return err
			}
			if j, ok := r.Action.(Jump); ok {
				referenced[j.Chain] = true
			}
		}
	}
	for _, c := range p.Table.Chains {
		if !c.Base() && !referenced[c.Name] {
			return fmt.Errorf("regular chain %s is never jumped to", c.Name)
		}
	}
	return nil
}

func checkRuleRefs(t Table, c Chain, r Rule) error {
	if j, ok := r.Action.(Jump); ok {
		target, found := t.Chain(j.Chain)
		if !found || target.Base() {
			return fmt.Errorf("%s: jump to missing or base chain %s", c.Name, j.Chain)
		}
	}
	for _, m := range r.Matches {
		name, kind := setRef(m)
		if name == "" {
			continue
		}
		set, found := t.Set(name)
		if !found || set.Kind != kind && !(kind == 0 && set.Kind.Family() != FamilyAny) {
			return fmt.Errorf("%s: bad reference to set %s", c.Name, name)
		}
	}
	return nil
}

// setRef returns the set a match uses and the kind it needs (0: an address
// set of any family).
func setRef(m Match) (string, SetKind) {
	switch m := m.(type) {
	case SkUIDSet:
		return m.Set, SetUID
	case IfnameSet:
		return m.Set, SetIfname
	case DaddrSet:
		return m.Set, 0
	}
	return "", 0
}

func checkFamilies(p NetworkPlan) error {
	for _, c := range p.Table.Chains {
		for _, r := range c.Rules {
			if r.Family == FamilyIPv6 && !p.IPv6 {
				return fmt.Errorf("%s: IPv6 rule in a plan without IPv6", c.Name)
			}
			if err := checkRuleFamily(p.Table, r); err != nil {
				return fmt.Errorf("%s: %w", c.Name, err)
			}
		}
	}
	return nil
}

func checkRuleFamily(t Table, r Rule) error {
	for _, m := range r.Matches {
		switch m := m.(type) {
		case Daddr:
			for _, pfx := range m.Prefixes {
				if familyOf(pfx.Addr().Is4()) != r.Family {
					return fmt.Errorf("prefix %v in a %s rule", pfx, r.Family)
				}
			}
		case DaddrSet:
			set, _ := t.Set(m.Set)
			if set.Kind.Family() != r.Family {
				return fmt.Errorf("set %s in a %s rule", m.Set, r.Family)
			}
		}
	}
	switch a := r.Action.(type) {
	case DNAT:
		if familyOf(a.Addr.Is4()) != r.Family {
			return fmt.Errorf("dnat to %v in a %s rule", a.Addr, r.Family)
		}
	case TProxy:
		if a.Addr.IsValid() && familyOf(a.Addr.Is4()) != r.Family {
			return fmt.Errorf("tproxy to %v in a %s rule", a.Addr, r.Family)
		}
	}
	return nil
}

func familyOf(is4 bool) Family {
	if is4 {
		return FamilyIPv4
	}
	return FamilyIPv6
}

func checkPortsHaveProtocol(p NetworkPlan) error {
	for _, c := range p.Table.Chains {
		for _, r := range c.Rules {
			if err := checkRulePorts(r); err != nil {
				return fmt.Errorf("%s: %w", c.Name, err)
			}
		}
	}
	return nil
}

func checkRulePorts(r Rule) error {
	var proto *L4Proto
	for _, m := range r.Matches {
		switch m := m.(type) {
		case L4Proto:
			proto = &m
		case DPort, SocketTransparent:
			if proto == nil {
				return fmt.Errorf("%T before a protocol match", m)
			}
		}
	}
	if rej, ok := r.Action.(Reject); ok && rej.With == RejectTCPReset {
		if proto == nil || len(proto.Protos) != 1 || proto.Protos[0] != ProtoTCP {
			return fmt.Errorf("tcp reset without a tcp-only match")
		}
	}
	return nil
}

func checkScopeHasNoSystemUIDs(p NetworkPlan) error {
	for _, c := range p.Table.Chains {
		for _, r := range c.Rules {
			if isSelfBypass(r) {
				continue
			}
			for _, m := range r.Matches {
				uid, ok := m.(SkUID)
				if !ok {
					continue
				}
				for _, rg := range uid.Ranges {
					if !netengine.IsAppUID(rg.First) || !netengine.IsAppUID(rg.Last) || rg.First/netengine.PerUserRange != rg.Last/netengine.PerUserRange {
						return fmt.Errorf("%s: range %+v covers system uids", c.Name, rg)
					}
				}
			}
		}
	}
	return nil
}

func checkPolicyRouting(p NetworkPlan) error {
	for _, r := range p.Rules {
		if r.Priority < netengine.DNSRulePriority || r.Priority > netengine.HotspotBypassCIDR6Priority {
			return fmt.Errorf("rule priority %d is not ours", r.Priority)
		}
		if (r.Table == 0) == (r.Goto == 0) {
			return fmt.Errorf("rule %d needs exactly one of table and goto", r.Priority)
		}
		if r.Goto != 0 && r.Goto != netengine.TunNopPriority {
			return fmt.Errorf("rule %d goes to %d", r.Priority, r.Goto)
		}
	}
	for _, rt := range p.Routes {
		if rt.Table != netengine.DataTable && rt.Table != netengine.DNSTable {
			return fmt.Errorf("route in table %d", rt.Table)
		}
	}
	return nil
}
