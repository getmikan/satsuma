package iptables

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// iptablesWildcard is how iptables spells a trailing interface prefix match.
const iptablesWildcard = "+"

// expander renders the rules of one plan table for one family. Lists and
// sets become one iptables rule per combination of values, since ipset is not
// reliable on Android.
type expander struct {
	table plan.Table
	fam   family
	feats Features
}

// alternative applies one value of a match to a rule spec.
type alternative func(*ruleSpec) error

// specs expands the matches of a rule into every combination of values. An
// empty set yields no spec: the rule can never match.
func (x expander) specs(r plan.Rule) ([]ruleSpec, error) {
	specs := []ruleSpec{{}}
	for _, m := range r.Matches {
		alts, err := x.alternatives(m)
		if err != nil {
			return nil, err
		}
		if specs, err = combine(specs, alts); err != nil {
			return nil, err
		}
	}
	return specs, nil
}

// combine applies every alternative to every spec.
func combine(specs []ruleSpec, alts []alternative) ([]ruleSpec, error) {
	out := make([]ruleSpec, 0, len(specs)*len(alts))
	for _, s := range specs {
		for _, alt := range alts {
			spec := s
			if err := alt(&spec); err != nil {
				return nil, err
			}
			out = append(out, spec)
		}
	}
	return out, nil
}

func (x expander) alternatives(m plan.Match) ([]alternative, error) {
	switch m := m.(type) {
	case plan.SkUID:
		return each(uidValues(m.Ranges), func(s *ruleSpec, v string) error { return set(&s.uidOwner, v, "uid") }), nil
	case plan.SkUIDSet:
		return x.uidSetAlternatives(m)
	case plan.SkGID:
		return one(func(s *ruleSpec) error { return set(&s.gidOwner, strconv.FormatUint(uint64(m.GID), 10), "gid") }), nil
	case plan.L4Proto:
		return each(protoValues(m.Protos), func(s *ruleSpec, v string) error { return set(&s.proto, v, "protocol") }), nil
	case plan.DPort:
		return each(portValues(m.Ports), dportAlternative), nil
	case plan.Ifname:
		return ifnameAlternatives(m.Dir, m.Names), nil
	case plan.IfnameSet:
		return x.ifnameSetAlternatives(m)
	case plan.Daddr:
		return x.daddrAlternatives(m.Prefixes)
	case plan.DaddrSet:
		return x.daddrSetAlternatives(m.Set)
	case plan.FibDaddrLocal:
		if !x.feats.Addrtype {
			return x.daddrAlternatives([]netip.Prefix{x.fam.loopbackPrefix()})
		}
		return one(func(s *ruleSpec) error { s.dstLocal = true; return nil }), nil
	case plan.Mark:
		mark := fmt.Sprintf("%#x/%#x", m.Value, m.Mask)
		return one(func(s *ruleSpec) error { return set(&s.mark, mark, "mark") }), nil
	case plan.SocketTransparent:
		return one(func(s *ruleSpec) error { s.transparent = true; return nil }), nil
	}
	return nil, fmt.Errorf("unknown match %T", m)
}

func one(apply alternative) []alternative { return []alternative{apply} }

func each(values []string, apply func(*ruleSpec, string) error) []alternative {
	alts := make([]alternative, len(values))
	for i, v := range values {
		alts[i] = func(s *ruleSpec) error { return apply(s, v) }
	}
	return alts
}

func dportAlternative(s *ruleSpec, port string) error {
	if s.proto == "" {
		return fmt.Errorf("port match before a protocol match")
	}
	return set(&s.dport, port, "port")
}

func uidValues(ranges []plan.UIDRange) []string {
	out := make([]string, len(ranges))
	for i, r := range ranges {
		out[i] = strconv.FormatUint(uint64(r.First), 10)
		if !r.Single() {
			out[i] += "-" + strconv.FormatUint(uint64(r.Last), 10)
		}
	}
	return out
}

func protoValues(protos []plan.Proto) []string {
	out := make([]string, len(protos))
	for i, p := range protos {
		out[i] = p.String()
	}
	return out
}

func portValues(ports []uint16) []string {
	out := make([]string, len(ports))
	for i, p := range ports {
		out[i] = strconv.FormatUint(uint64(p), 10)
	}
	return out
}

func ifnameAlternatives(dir plan.Direction, names []string) []alternative {
	values := make([]string, len(names))
	for i, n := range names {
		if prefix, ok := plan.IfnamePrefix(n); ok {
			n = prefix + iptablesWildcard
		}
		values[i] = n
	}
	if dir == plan.DirIn {
		return each(values, func(s *ruleSpec, v string) error { return set(&s.in, v, "input interface") })
	}
	return each(values, func(s *ruleSpec, v string) error { return set(&s.out, v, "output interface") })
}

func (x expander) namedSet(name string, kind plan.SetKind) (plan.Set, error) {
	s, ok := x.table.Set(name)
	if !ok || s.Kind != kind {
		return plan.Set{}, fmt.Errorf("unknown %s set %q", kind, name)
	}
	return s, nil
}

func (x expander) uidSetAlternatives(m plan.SkUIDSet) ([]alternative, error) {
	if m.Invert {
		return nil, fmt.Errorf("negated uid set %q has no iptables form", m.Set)
	}
	s, err := x.namedSet(m.Set, plan.SetUID)
	if err != nil {
		return nil, err
	}
	ranges := make([]plan.UIDRange, len(s.UIDs))
	for i, uid := range s.UIDs {
		ranges[i] = plan.UIDRange{First: uid, Last: uid}
	}
	return x.alternatives(plan.SkUID{Ranges: ranges})
}

func (x expander) ifnameSetAlternatives(m plan.IfnameSet) ([]alternative, error) {
	s, err := x.namedSet(m.Set, plan.SetIfname)
	if err != nil {
		return nil, err
	}
	for _, name := range s.Ifnames {
		if strings.ContainsAny(name, plan.IfnameWildcard+iptablesWildcard) {
			return nil, fmt.Errorf("set %s: pattern %q in a name set", m.Set, name)
		}
	}
	return ifnameAlternatives(m.Dir, s.Ifnames), nil
}

func (x expander) daddrAlternatives(prefixes []netip.Prefix) ([]alternative, error) {
	values := make([]string, len(prefixes))
	for i, p := range prefixes {
		if !x.fam.matchesAddr(p.Addr().Is4()) {
			return nil, fmt.Errorf("prefix %v in an %s rule", p, x.fam)
		}
		values[i] = p.Masked().String()
	}
	return each(values, func(s *ruleSpec, v string) error { return set(&s.dst, v, "destination") }), nil
}

func (x expander) daddrSetAlternatives(name string) ([]alternative, error) {
	s, ok := x.table.Set(name)
	if !ok || s.Kind.Family() == plan.FamilyAny {
		return nil, fmt.Errorf("unknown address set %q", name)
	}
	return x.daddrAlternatives(s.Prefixes)
}
