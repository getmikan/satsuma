package plan

import (
	"cmp"
	"slices"
)

// UIDRange is an inclusive range of uids.
type UIDRange struct {
	First uint32
	Last  uint32
}

// Single reports whether the range holds exactly one uid.
func (r UIDRange) Single() bool { return r.First == r.Last }

// normalizeUIDRanges sorts the ranges and merges overlapping or adjacent ones.
func normalizeUIDRanges(ranges []UIDRange) []UIDRange {
	if len(ranges) == 0 {
		return nil
	}
	sorted := slices.Clone(ranges)
	slices.SortFunc(sorted, func(a, b UIDRange) int { return cmp.Compare(a.First, b.First) })
	merged := []UIDRange{sorted[0]}
	for _, r := range sorted[1:] {
		last := &merged[len(merged)-1]
		if uint64(r.First) <= uint64(last.Last)+1 {
			last.Last = max(last.Last, r.Last)
			continue
		}
		merged = append(merged, r)
	}
	return merged
}

// uidRangesOf turns single uids into normalized ranges.
func uidRangesOf(uids []uint32) []UIDRange {
	ranges := make([]UIDRange, len(uids))
	for i, uid := range uids {
		ranges[i] = UIDRange{First: uid, Last: uid}
	}
	return normalizeUIDRanges(ranges)
}

// subtractUIDs removes uids from normalized ranges.
func subtractUIDs(ranges []UIDRange, uids []uint32) []UIDRange {
	out := slices.Clone(ranges)
	for _, uid := range uids {
		out = subtractUID(out, uid)
	}
	return out
}

func subtractUID(ranges []UIDRange, uid uint32) []UIDRange {
	out := make([]UIDRange, 0, len(ranges)+1)
	for _, r := range ranges {
		if uid < r.First || uid > r.Last {
			out = append(out, r)
			continue
		}
		if uid > r.First {
			out = append(out, UIDRange{First: r.First, Last: uid - 1})
		}
		if uid < r.Last {
			out = append(out, UIDRange{First: uid + 1, Last: r.Last})
		}
	}
	return out
}
