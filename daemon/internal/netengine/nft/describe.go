package nft

import (
	"bytes"
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/google/nftables"
	"github.com/google/nftables/binaryutil"
	"github.com/google/nftables/expr"
	"golang.org/x/sys/unix"
)

var hookNames = map[nftables.ChainHook]string{
	unix.NF_INET_PRE_ROUTING:  "prerouting",
	unix.NF_INET_LOCAL_IN:     "input",
	unix.NF_INET_FORWARD:      "forward",
	unix.NF_INET_LOCAL_OUT:    "output",
	unix.NF_INET_POST_ROUTING: "postrouting",
}

// Describe renders the table as it is in the kernel: chains with their
// hooks, rules through their comments and live counters, and named sets with
// their elements. An absent table renders as nothing, so its name appears in
// the output exactly when it is in the kernel.
func (b *Backend) Describe(ctx context.Context, table string) (string, error) {
	exists, err := b.TableExists(ctx, table)
	if err != nil || !exists {
		return "", err
	}
	conn, err := b.connect(ctx)
	if err != nil {
		return "", fmt.Errorf("nftables: %w", err)
	}
	sets, err := describeSets(conn, table)
	if err != nil {
		return "", err
	}
	chains, err := describeChains(conn, table)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("table inet %s {\n%s%s}\n", table, sets, chains), nil
}

func describeSets(conn *nftables.Conn, table string) (string, error) {
	sets, err := conn.GetSets(inetTable(table))
	if err != nil {
		return "", fmt.Errorf("nftables: list sets of %s: %w", table, err)
	}
	var b strings.Builder
	for _, s := range sets {
		if s.Anonymous {
			continue
		}
		elems, err := conn.GetSetElements(s)
		if err != nil {
			return "", fmt.Errorf("nftables: elements of %s: %w", s.Name, err)
		}
		fmt.Fprintf(&b, "%sset %s { type %s; elements = { %s } }\n",
			indent, s.Name, s.KeyType.Name, strings.Join(elementTexts(s, elems), ", "))
	}
	return b.String(), nil
}

func elementTexts(s *nftables.Set, elems []nftables.SetElement) []string {
	switch s.KeyType.GetNFTMagic() {
	case nftables.TypeUID.GetNFTMagic():
		return uidTexts(elems)
	case nftables.TypeIFName.GetNFTMagic():
		return ifnameTexts(elems)
	case nftables.TypeIPAddr.GetNFTMagic(), nftables.TypeIP6Addr.GetNFTMagic():
		return intervalTexts(elems)
	}
	return []string{fmt.Sprintf("%d elements", len(elems))}
}

func uidTexts(elems []nftables.SetElement) []string {
	uids := make([]uint32, 0, len(elems))
	for _, e := range elems {
		if len(e.Key) == u32Len {
			uids = append(uids, binaryutil.NativeEndian.Uint32(e.Key))
		}
	}
	slices.Sort(uids)
	out := make([]string, len(uids))
	for i, uid := range uids {
		out[i] = fmt.Sprint(uid)
	}
	return out
}

func ifnameTexts(elems []nftables.SetElement) []string {
	out := make([]string, 0, len(elems))
	for _, e := range elems {
		out = append(out, quote(string(bytes.TrimRight(e.Key, "\x00"))))
	}
	slices.Sort(out)
	return out
}

// intervalTexts pairs interval start and end keys back into prefixes.
func intervalTexts(elems []nftables.SetElement) []string {
	sorted := slices.Clone(elems)
	slices.SortFunc(sorted, func(a, b nftables.SetElement) int { return bytes.Compare(a.Key, b.Key) })
	var (
		out   []string
		start netip.Addr
	)
	for _, e := range sorted {
		addr, ok := netip.AddrFromSlice(e.Key)
		if !ok {
			continue
		}
		if !e.IntervalEnd {
			start = addr
			continue
		}
		if start.IsValid() {
			out = append(out, rangeTexts(addrRange{first: start, last: addr.Prev()})...)
			start = netip.Addr{}
		}
	}
	if start.IsValid() {
		out = append(out, rangeTexts(addrRange{first: start, last: maxAddr(start)})...)
	}
	return out
}

func rangeTexts(r addrRange) []string {
	var out []string
	for _, p := range rangePrefixes(r) {
		out = append(out, prefixText(p))
	}
	return out
}

func maxAddr(a netip.Addr) netip.Addr {
	return lastAddr(netip.PrefixFrom(a, 0))
}

func describeChains(conn *nftables.Conn, table string) (string, error) {
	chains, err := tableChains(conn, table)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, c := range chains {
		fmt.Fprintf(&b, "%schain %s {\n", indent, c.Name)
		if c.Hooknum != nil && c.Priority != nil {
			fmt.Fprintf(&b, "%s%stype %s hook %s priority %d; policy %s;\n",
				indent, indent, c.Type, hookNames[*c.Hooknum], *c.Priority, policyText(c.Policy))
		}
		rules, err := conn.GetRules(inetTable(table), c)
		if err != nil {
			return "", fmt.Errorf("nftables: rules of %s/%s: %w", table, c.Name, err)
		}
		for _, r := range rules {
			fmt.Fprintf(&b, "%s%s%s\n", indent, indent, ruleText(r))
		}
		fmt.Fprintf(&b, "%s}\n", indent)
	}
	return b.String(), nil
}

func policyText(p *nftables.ChainPolicy) string {
	if p != nil && *p == nftables.ChainPolicyDrop {
		return "drop"
	}
	return "accept"
}

// ruleText shows the comment Satsuma stored with the rule and the live
// counter values; rules without a comment were not written by Satsuma.
func ruleText(r *nftables.Rule) string {
	text, ok := decodeComment(r.UserData)
	if !ok {
		text = fmt.Sprintf("handle %d: %d expressions without a comment", r.Handle, len(r.Exprs))
	}
	for _, e := range r.Exprs {
		if c, ok := e.(*expr.Counter); ok {
			text += fmt.Sprintf(" # packets %d bytes %d", c.Packets, c.Bytes)
		}
	}
	return text
}
