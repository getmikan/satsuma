package nft

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/nftables"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func prefixes(ss ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(ss))
	for i, s := range ss {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

func TestIntervalElements(t *testing.T) {
	tests := []struct {
		name string
		in   []netip.Prefix
		want []nftables.SetElement
	}{
		{
			name: "host and subnet",
			in:   prefixes("192.168.1.0/24", "10.0.0.1/32"),
			want: []nftables.SetElement{
				{Key: []byte{10, 0, 0, 1}},
				{Key: []byte{10, 0, 0, 2}, IntervalEnd: true},
				{Key: []byte{192, 168, 1, 0}},
				{Key: []byte{192, 168, 2, 0}, IntervalEnd: true},
			},
		},
		{
			name: "adjacent and overlapping prefixes merge",
			in:   prefixes("10.0.0.0/25", "10.0.0.128/25", "10.0.0.7/32"),
			want: []nftables.SetElement{
				{Key: []byte{10, 0, 0, 0}},
				{Key: []byte{10, 0, 1, 0}, IntervalEnd: true},
			},
		},
		{
			name: "a range up to the last address has no end",
			in:   prefixes("240.0.0.0/4"),
			want: []nftables.SetElement{{Key: []byte{240, 0, 0, 0}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addrIntervalElements(prefixRanges(tt.in))
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("elements (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUIDIntervalElements(t *testing.T) {
	got := uidIntervalElements([]plan.UIDRange{{First: 1010000, Last: 1099999}, {First: 10000, Last: 10000}})
	want := []nftables.SetElement{
		{Key: []byte{0, 0, 0x27, 0x10}},
		{Key: []byte{0, 0, 0x27, 0x11}, IntervalEnd: true},
		{Key: []byte{0, 0x0f, 0x69, 0x50}},
		{Key: []byte{0, 0x10, 0xc8, 0xe0}, IntervalEnd: true},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("elements (-want +got):\n%s", diff)
	}
}

func TestRangePrefixesRoundTrip(t *testing.T) {
	for _, in := range [][]netip.Prefix{
		prefixes("10.0.0.0/8"),
		prefixes("192.168.0.0/16", "192.169.0.0/16"),
		prefixes("0.0.0.0/0"),
		prefixes("fe80::/10"),
		prefixes("ff00::/8"),
	} {
		var got []netip.Prefix
		for _, r := range prefixRanges(in) {
			got = append(got, rangePrefixes(r)...)
		}
		want := in
		if len(in) == 2 {
			want = prefixes("192.168.0.0/15")
		}
		if diff := cmp.Diff(want, got, cmp.Comparer(func(a, b netip.Prefix) bool { return a == b })); diff != "" {
			t.Errorf("%v (-want +got):\n%s", in, diff)
		}
	}
}

func TestIntervalTextsDecodeKernelOrder(t *testing.T) {
	// The kernel dumps rbtree elements in reverse order.
	elems := addrIntervalElements(prefixRanges(prefixes("192.168.43.0/24", "10.0.0.1/32", "240.0.0.0/4")))
	reversed := make([]nftables.SetElement, len(elems))
	for i, e := range elems {
		reversed[len(elems)-1-i] = e
	}
	want := []string{"10.0.0.1", "192.168.43.0/24", "240.0.0.0/4"}
	if diff := cmp.Diff(want, intervalTexts(reversed)); diff != "" {
		t.Fatalf("texts (-want +got):\n%s", diff)
	}
}

func TestComment(t *testing.T) {
	short := "meta skuid 0 meta skgid 3005 return"
	if got, ok := decodeComment(encodeComment(short)); !ok || got != short {
		t.Fatalf("round trip = %q, %v", got, ok)
	}
	long := strings.Repeat("x", 400)
	got, ok := decodeComment(encodeComment(long))
	if !ok || len(got) != maxCommentLen || !strings.HasSuffix(got, truncationMarker) {
		t.Fatalf("long comment = %d bytes %q..., %v", len(got), got[:10], ok)
	}
	if len(encodeComment(long)) > 256 {
		t.Fatalf("userdata of %d bytes exceeds the kernel limit", len(encodeComment(long)))
	}
	for _, bad := range [][]byte{nil, {0}, {0, 200, 'a'}, {7, 1, 'a'}} {
		if _, ok := decodeComment(bad); ok {
			t.Errorf("decoded a comment from %v", bad)
		}
	}
}
