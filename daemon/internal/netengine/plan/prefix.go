package plan

import (
	"net/netip"
	"slices"
)

const ipv4InIPv6Bits = 96

// normalizePrefixes validates prefixes, unmaps IPv4-in-IPv6, masks host
// bits, sorts them and drops prefixes covered by another one.
func normalizePrefixes(in []netip.Prefix, what string) ([]netip.Prefix, error) {
	out := make([]netip.Prefix, 0, len(in))
	for _, p := range in {
		if !p.IsValid() {
			return nil, invalidf("%s: invalid prefix %v", what, p)
		}
		p = unmapPrefix(p).Masked()
		if p.Bits() == 0 {
			return nil, invalidf("%s: %v covers every address", what, p)
		}
		out = append(out, p)
	}
	return dropCovered(out), nil
}

func unmapPrefix(p netip.Prefix) netip.Prefix {
	if p.Addr().Is4In6() && p.Bits() >= ipv4InIPv6Bits {
		return netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-ipv4InIPv6Bits)
	}
	return p
}

// dropCovered sorts by address and keeps only prefixes no earlier prefix
// contains. After sorting, a containing prefix always precedes what it
// contains, so comparing with the last kept one is enough.
func dropCovered(in []netip.Prefix) []netip.Prefix {
	sorted := slices.Clone(in)
	slices.SortFunc(sorted, comparePrefixes)
	var out []netip.Prefix
	for _, p := range sorted {
		if n := len(out); n > 0 && out[n-1].Bits() <= p.Bits() && out[n-1].Contains(p.Addr()) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func comparePrefixes(a, b netip.Prefix) int {
	if c := a.Addr().Compare(b.Addr()); c != 0 {
		return c
	}
	return a.Bits() - b.Bits()
}

// splitFamilies splits normalized prefixes into IPv4 and IPv6.
func splitFamilies(in []netip.Prefix) (v4, v6 []netip.Prefix) {
	for _, p := range in {
		if p.Addr().Is4() {
			v4 = append(v4, p)
		} else {
			v6 = append(v6, p)
		}
	}
	return v4, v6
}
