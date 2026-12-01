package nft

import (
	"cmp"
	"math"
	"net/netip"
	"slices"

	"github.com/google/nftables"
	"github.com/google/nftables/binaryutil"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// ifnameSize is IFNAMSIZ: interface names are compared as 16 NUL-padded
// bytes, a prefix pattern as its bytes only.
const ifnameSize = 16

// Host-order values (meta skuid/skgid/mark, fib results) are compared in
// native byte order; packet fields and interval set keys in network order.
func nativeU32(v uint32) []byte { return binaryutil.NativeEndian.PutUint32(v) }

func bigU32(v uint32) []byte { return binaryutil.BigEndian.PutUint32(v) }

func bigU16(v uint16) []byte { return binaryutil.BigEndian.PutUint16(v) }

func ifnameKey(name string) []byte {
	key := make([]byte, ifnameSize)
	copy(key, name)
	return key
}

// addrRange is an inclusive address range of one family.
type addrRange struct {
	first netip.Addr
	last  netip.Addr
}

// prefixRanges turns prefixes into sorted ranges, merging overlapping and
// adjacent ones: the kernel rejects intervals that touch.
func prefixRanges(prefixes []netip.Prefix) []addrRange {
	ranges := make([]addrRange, 0, len(prefixes))
	for _, p := range prefixes {
		ranges = append(ranges, addrRange{first: p.Masked().Addr(), last: lastAddr(p)})
	}
	slices.SortFunc(ranges, func(a, b addrRange) int { return a.first.Compare(b.first) })
	var merged []addrRange
	for _, r := range ranges {
		if n := len(merged); n > 0 && touches(merged[n-1], r) {
			if r.last.Compare(merged[n-1].last) > 0 {
				merged[n-1].last = r.last
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
}

// touches reports whether next starts inside prev or right after it.
func touches(prev, next addrRange) bool {
	after := prev.last.Next()
	return !after.IsValid() || next.first.Compare(after) <= 0
}

func lastAddr(p netip.Prefix) netip.Addr {
	b := p.Masked().Addr().AsSlice()
	for i := p.Bits(); i < len(b)*8; i++ {
		b[i/8] |= 0x80 >> (i % 8)
	}
	last, _ := netip.AddrFromSlice(b)
	return last
}

// addrIntervalElements encodes ranges for an interval set: a start key and,
// unless the range reaches the last address, an end key one past it.
func addrIntervalElements(ranges []addrRange) []nftables.SetElement {
	elems := make([]nftables.SetElement, 0, 2*len(ranges))
	for _, r := range ranges {
		elems = append(elems, nftables.SetElement{Key: r.first.AsSlice()})
		if next := r.last.Next(); next.IsValid() {
			elems = append(elems, nftables.SetElement{Key: next.AsSlice(), IntervalEnd: true})
		}
	}
	return elems
}

// uidIntervalElements encodes uid ranges in network order, matching a
// register converted with byteorder hton.
func uidIntervalElements(ranges []plan.UIDRange) []nftables.SetElement {
	sorted := slices.Clone(ranges)
	slices.SortFunc(sorted, func(a, b plan.UIDRange) int { return cmp.Compare(a.First, b.First) })
	elems := make([]nftables.SetElement, 0, 2*len(sorted))
	for _, r := range sorted {
		elems = append(elems, nftables.SetElement{Key: bigU32(r.First)})
		if r.Last < math.MaxUint32 {
			elems = append(elems, nftables.SetElement{Key: bigU32(r.Last + 1), IntervalEnd: true})
		}
	}
	return elems
}

// rangePrefixes splits an inclusive range into the fewest prefixes.
func rangePrefixes(r addrRange) []netip.Prefix {
	var out []netip.Prefix
	for cur := r.first; cur.IsValid() && cur.Compare(r.last) <= 0; {
		bits := cur.BitLen()
		for bits > 0 {
			p := netip.PrefixFrom(cur, bits-1)
			if p.Masked().Addr() != cur || lastAddr(p).Compare(r.last) > 0 {
				break
			}
			bits--
		}
		p := netip.PrefixFrom(cur, bits)
		out = append(out, p)
		cur = lastAddr(p).Next()
	}
	return out
}
