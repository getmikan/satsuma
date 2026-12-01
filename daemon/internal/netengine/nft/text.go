package nft

import (
	"fmt"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

const indent = "\t"

// RenderTable renders a plan table in nft syntax, as "nft list table" would
// show what ReplaceTable programs.
func RenderTable(t plan.Table) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s {\n", t.Name)
	for _, s := range t.Sets {
		b.WriteString(renderSet(s))
	}
	for _, c := range t.Chains {
		text, err := renderChain(t, c)
		if err != nil {
			return "", err
		}
		b.WriteString(text)
	}
	b.WriteString("}\n")
	return b.String(), nil
}

func renderSet(s plan.Set) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%sset %s {\n", indent, s.Name)
	fmt.Fprintf(&b, "%s%stype %s\n", indent, indent, setTypeName(s.Kind))
	if s.Kind == plan.SetIPv4 || s.Kind == plan.SetIPv6 {
		fmt.Fprintf(&b, "%s%sflags interval\n", indent, indent)
	}
	if elems := setElementsText(s); len(elems) > 0 {
		fmt.Fprintf(&b, "%s%selements = { %s }\n", indent, indent, strings.Join(elems, ", "))
	}
	fmt.Fprintf(&b, "%s}\n", indent)
	return b.String()
}

func setTypeName(k plan.SetKind) string {
	switch k {
	case plan.SetUID:
		return "uid"
	case plan.SetIfname:
		return "ifname"
	case plan.SetIPv4:
		return "ipv4_addr"
	}
	return "ipv6_addr"
}

func setElementsText(s plan.Set) []string {
	var out []string
	switch s.Kind {
	case plan.SetUID:
		for _, uid := range s.UIDs {
			out = append(out, fmt.Sprint(uid))
		}
	case plan.SetIfname:
		for _, name := range s.Ifnames {
			out = append(out, quote(name))
		}
	default:
		for _, p := range s.Prefixes {
			out = append(out, prefixText(p))
		}
	}
	return out
}

func renderChain(t plan.Table, c plan.Chain) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "%schain %s {\n", indent, c.Name)
	if c.Base() {
		fmt.Fprintf(&b, "%s%stype %s hook %s priority %s; policy accept;\n",
			indent, indent, c.Type, c.Hook, priorityText(c.Priority))
	}
	for _, r := range c.Rules {
		text, err := RenderRule(t, r)
		if err != nil {
			return "", fmt.Errorf("chain %s: %w", c.Name, err)
		}
		fmt.Fprintf(&b, "%s%s%s\n", indent, indent, text)
	}
	fmt.Fprintf(&b, "%s}\n", indent)
	return b.String(), nil
}

func priorityText(p int32) string {
	switch p {
	case plan.PriorityMangle:
		return "mangle"
	case plan.PriorityDstNAT:
		return "dstnat"
	case plan.PriorityFilter:
		return "filter"
	}
	return fmt.Sprint(p)
}

// RenderRule renders one rule in nft syntax. The table resolves the sets the
// rule refers to.
func RenderRule(t plan.Table, r plan.Rule) (string, error) {
	var parts []string
	switch r.Family {
	case plan.FamilyIPv4:
		parts = append(parts, "meta nfproto ipv4")
	case plan.FamilyIPv6:
		parts = append(parts, "meta nfproto ipv6")
	}
	for _, m := range r.Matches {
		text, err := matchText(t, m)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	if r.Counter {
		parts = append(parts, "counter")
	}
	if r.MarkOr != 0 {
		parts = append(parts, fmt.Sprintf("meta mark set meta mark | %s", hex32(r.MarkOr)))
	}
	if r.Action != nil {
		text, err := actionText(r.Action)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " "), nil
}

func hex32(v uint32) string { return fmt.Sprintf("0x%08x", v) }

func quote(s string) string { return `"` + s + `"` }

// braced renders one value bare and several as an anonymous set.
func braced(values []string) string {
	if len(values) == 1 {
		return values[0]
	}
	return "{ " + strings.Join(values, ", ") + " }"
}
