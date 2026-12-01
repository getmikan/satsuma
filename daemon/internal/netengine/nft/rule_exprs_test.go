package nft

import (
	"context"
	"encoding/binary"
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/nftables/expr"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// host is a host-order u32 as meta skuid/skgid/mark and fib results hold it.
func host(v uint32) []byte { return binary.NativeEndian.AppendUint32(nil, v) }

func testWriter(t *testing.T) *tableWriter {
	t.Helper()
	r := &recorder{}
	conn, err := r.conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	table := plan.Table{Name: "t", Sets: []plan.Set{
		{Name: "locked_uids", Kind: plan.SetUID},
		{Name: "local_ips4", Kind: plan.SetIPv4},
	}}
	w := newTableWriter(conn, table)
	for _, s := range table.Sets {
		if err := w.addNamedSet(s); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func TestRuleExprs(t *testing.T) {
	meta := func(k expr.MetaKey) *expr.Meta { return &expr.Meta{Key: k, Register: 1} }
	eq := func(data []byte) *expr.Cmp { return &expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: data} }
	tests := []struct {
		name string
		rule plan.Rule
		want []expr.Any
	}{
		{
			name: "self-bypass compares uid and gid in host order",
			rule: plan.Rule{Matches: []plan.Match{plan.SkUID{Ranges: []plan.UIDRange{{First: 0, Last: 0}}}, plan.SkGID{GID: 3005}}, Action: plan.Return},
			want: []expr.Any{meta(expr.MetaKeySKUID), eq(host(0)), meta(expr.MetaKeySKGID), eq(host(3005)), &expr.Verdict{Kind: expr.VerdictReturn}},
		},
		{
			name: "uid range is compared in network order",
			rule: plan.Rule{Matches: []plan.Match{plan.SkUID{Ranges: []plan.UIDRange{{First: 10000, Last: 99999}}}}},
			want: []expr.Any{
				meta(expr.MetaKeySKUID),
				&expr.Byteorder{SourceRegister: 1, DestRegister: 1, Op: expr.ByteorderHton, Len: 4, Size: 4},
				&expr.Range{Op: expr.CmpOpEq, Register: 1, FromData: []byte{0, 0, 0x27, 0x10}, ToData: []byte{0, 0x01, 0x86, 0x9f}},
			},
		},
		{
			name: "mark is only ever OR-ed",
			rule: plan.Rule{MarkOr: netengine.DataMark},
			want: []expr.Any{
				meta(expr.MetaKeyMARK),
				&expr.Bitwise{SourceRegister: 1, DestRegister: 1, Len: 4, Mask: host(0xfeffffff), Xor: host(0x01000000)},
				&expr.Meta{Key: expr.MetaKeyMARK, SourceRegister: true, Register: 1},
			},
		},
		{
			name: "mark match masks before comparing",
			rule: plan.Rule{Matches: []plan.Match{plan.Mark{Mask: 0x02000000, Value: 0x02000000}}, Action: plan.Accept},
			want: []expr.Any{
				meta(expr.MetaKeyMARK),
				&expr.Bitwise{SourceRegister: 1, DestRegister: 1, Len: 4, Mask: host(0x02000000), Xor: host(0)},
				eq(host(0x02000000)),
				&expr.Verdict{Kind: expr.VerdictAccept},
			},
		},
		{
			name: "ipv4 prefix after the family check",
			rule: plan.Rule{Family: plan.FamilyIPv4, Matches: []plan.Match{plan.Daddr{Prefixes: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}}}},
			want: []expr.Any{
				meta(expr.MetaKeyNFPROTO), eq([]byte{2}),
				&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseNetworkHeader, Offset: 16, Len: 4},
				&expr.Bitwise{SourceRegister: 1, DestRegister: 1, Len: 4, Mask: []byte{0xff, 0, 0, 0}, Xor: []byte{0, 0, 0, 0}},
				eq([]byte{10, 0, 0, 0}),
			},
		},
		{
			name: "ipv6 host needs no mask",
			rule: plan.Rule{Family: plan.FamilyIPv6, Matches: []plan.Match{plan.Daddr{Prefixes: []netip.Prefix{netip.MustParsePrefix("::1/128")}}}},
			want: []expr.Any{
				meta(expr.MetaKeyNFPROTO), eq([]byte{10}),
				&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseNetworkHeader, Offset: 24, Len: 16},
				eq(netip.MustParseAddr("::1").AsSlice()),
			},
		},
		{
			name: "interface name and prefix pattern",
			rule: plan.Rule{Matches: []plan.Match{plan.Ifname{Dir: plan.DirOut, Names: []string{"lo"}}, plan.Ifname{Dir: plan.DirIn, Names: []string{"rndis*"}}}},
			want: []expr.Any{
				meta(expr.MetaKeyOIFNAME), eq(append([]byte("lo"), make([]byte, 14)...)),
				meta(expr.MetaKeyIIFNAME), eq([]byte("rndis")),
			},
		},
		{
			name: "named uid set, negated",
			rule: plan.Rule{Matches: []plan.Match{plan.SkUIDSet{Set: "locked_uids", Invert: true}}, Action: plan.Accept},
			want: []expr.Any{
				meta(expr.MetaKeySKUID),
				&expr.Lookup{SourceRegister: 1, SetName: "locked_uids", SetID: 1, Invert: true},
				&expr.Verdict{Kind: expr.VerdictAccept},
			},
		},
		{
			name: "fib local and transparent socket",
			rule: plan.Rule{Matches: []plan.Match{plan.FibDaddrLocal{}, plan.SocketTransparent{}}},
			want: []expr.Any{
				&expr.Fib{Register: 1, FlagDADDR: true, ResultADDRTYPE: true}, eq(host(2)),
				&expr.Socket{Key: expr.SocketKeyTransparent, Register: 1}, eq([]byte{1}),
			},
		},
		{
			name: "single port in network order",
			rule: plan.Rule{Matches: []plan.Match{plan.L4Proto{Protos: []plan.Proto{plan.ProtoTCP}}, plan.DPort{Ports: []uint16{853}}}, Action: plan.Reject{With: plan.RejectTCPReset}},
			want: []expr.Any{
				meta(expr.MetaKeyL4PROTO), eq([]byte{6}),
				&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseTransportHeader, Offset: 2, Len: 2}, eq([]byte{0x03, 0x55}),
				&expr.Reject{Type: 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testWriter(t).ruleExprs(tt.rule)
			if err != nil {
				t.Fatalf("ruleExprs: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("expressions (-want +got):\n%s", diff)
			}
		})
	}
}

func TestActionExprs(t *testing.T) {
	port := []byte{0x03, 0xba} // netengine.TProxyPort (954) in network order
	tests := []struct {
		name   string
		action plan.Action
		want   []expr.Any
	}{
		{
			name:   "tproxy to an ipv4 listener",
			action: plan.TProxy{Addr: netip.MustParseAddr("127.0.0.1"), Port: netengine.TProxyPort},
			want: []expr.Any{
				&expr.Immediate{Register: 1, Data: []byte{127, 0, 0, 1}},
				&expr.Immediate{Register: 2, Data: port},
				&expr.TProxy{Family: 2, TableFamily: 1, RegAddr: 1, RegPort: 2},
				&expr.Verdict{Kind: expr.VerdictAccept},
			},
		},
		{
			name:   "tproxy to the port only",
			action: plan.TProxy{Port: netengine.TProxyPort},
			want: []expr.Any{
				&expr.Immediate{Register: 2, Data: port},
				&expr.TProxy{Family: 0, TableFamily: 1, RegPort: 2},
				&expr.Verdict{Kind: expr.VerdictAccept},
			},
		},
		{
			name:   "dnat to the ipv6 dns listener",
			action: plan.DNAT{Addr: netip.MustParseAddr("::1"), Port: netengine.DNSPort},
			want: []expr.Any{
				&expr.Immediate{Register: 1, Data: netip.MustParseAddr("::1").AsSlice()},
				&expr.Immediate{Register: 2, Data: []byte{0x03, 0xb9}},
				&expr.NAT{Type: expr.NATTypeDestNAT, Family: 10, RegAddrMin: 1, RegProtoMin: 2, Specified: true},
			},
		},
		{
			name:   "redirect",
			action: plan.Redirect{Port: netengine.RedirPort},
			want: []expr.Any{
				&expr.Immediate{Register: 1, Data: []byte{0x03, 0xbb}},
				&expr.Redir{RegisterProtoMin: 1, Flags: 2},
			},
		},
		{"admin prohibited", plan.Reject{With: plan.RejectAdminProhibited}, []expr.Any{&expr.Reject{Type: 2, Code: 3}}},
		{"port unreachable", plan.Reject{}, []expr.Any{&expr.Reject{Type: 2, Code: 1}}},
		{"jump", plan.Jump{Chain: "v6_leak"}, []expr.Any{&expr.Verdict{Kind: expr.VerdictJump, Chain: "v6_leak"}}},
		{"drop", plan.Drop, []expr.Any{&expr.Verdict{Kind: expr.VerdictDrop}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := actionExprs(tt.action)
			if err != nil {
				t.Fatalf("actionExprs: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("expressions (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRuleExprsErrors(t *testing.T) {
	tests := []struct {
		name string
		rule plan.Rule
	}{
		{"unknown set", plan.Rule{Matches: []plan.Match{plan.SkUIDSet{Set: "nope"}}}},
		{"address match on a uid set", plan.Rule{Matches: []plan.Match{plan.DaddrSet{Set: "locked_uids"}}}},
		{"pattern in a name list", plan.Rule{Matches: []plan.Match{plan.Ifname{Dir: plan.DirOut, Names: []string{"a", "b*"}}}}},
		{"empty uid match", plan.Rule{Matches: []plan.Match{plan.SkUID{}}}},
		{"empty port match", plan.Rule{Matches: []plan.Match{plan.DPort{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := testWriter(t).ruleExprs(tt.rule); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
