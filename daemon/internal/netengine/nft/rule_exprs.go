package nft

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/google/nftables"
	"github.com/google/nftables/expr"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

const (
	regData uint32 = unix.NFT_REG_1
	regPort uint32 = unix.NFT_REG_2

	ipv4DaddrOffset = 16
	ipv6DaddrOffset = 24
	thDportOffset   = 2
	portLen         = 2
	u32Len          = 4
	socketTrue      = 1
)

// ruleExprs compiles a rule: family check, matches, counter, mark, action.
func (w *tableWriter) ruleExprs(r plan.Rule) ([]expr.Any, error) {
	exprs := familyExprs(r.Family)
	for _, m := range r.Matches {
		me, err := w.matchExprs(m)
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, me...)
	}
	if r.Counter {
		exprs = append(exprs, &expr.Counter{})
	}
	if r.MarkOr != 0 {
		exprs = append(exprs, markOrExprs(r.MarkOr)...)
	}
	if r.Action != nil {
		ae, err := actionExprs(r.Action)
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, ae...)
	}
	return exprs, nil
}

func familyExprs(f plan.Family) []expr.Any {
	var proto byte
	switch f {
	case plan.FamilyIPv4:
		proto = unix.NFPROTO_IPV4
	case plan.FamilyIPv6:
		proto = unix.NFPROTO_IPV6
	default:
		return nil
	}
	return []expr.Any{
		&expr.Meta{Key: expr.MetaKeyNFPROTO, Register: regData},
		&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: []byte{proto}},
	}
}

func (w *tableWriter) matchExprs(m plan.Match) ([]expr.Any, error) {
	switch m := m.(type) {
	case plan.SkUID:
		return w.skuidExprs(m.Ranges)
	case plan.SkUIDSet:
		return w.loadAndLookup(&expr.Meta{Key: expr.MetaKeySKUID, Register: regData}, m.Set, m.Invert)
	case plan.SkGID:
		return metaEq(expr.MetaKeySKGID, nativeU32(m.GID)), nil
	case plan.L4Proto:
		return w.l4protoExprs(m.Protos)
	case plan.DPort:
		return w.dportExprs(m.Ports)
	case plan.Ifname:
		return w.ifnameExprs(m)
	case plan.IfnameSet:
		return w.loadAndLookup(&expr.Meta{Key: ifnameKeyOf(m.Dir), Register: regData}, m.Set, false)
	case plan.Daddr:
		return w.daddrExprs(m.Prefixes)
	case plan.DaddrSet:
		return w.daddrSetExprs(m.Set)
	case plan.FibDaddrLocal:
		return []expr.Any{
			&expr.Fib{Register: regData, FlagDADDR: true, ResultADDRTYPE: true},
			&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: nativeU32(unix.RTN_LOCAL)},
		}, nil
	case plan.Mark:
		return markMatchExprs(m), nil
	case plan.SocketTransparent:
		return []expr.Any{
			&expr.Socket{Key: expr.SocketKeyTransparent, Register: regData},
			&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: []byte{socketTrue}},
		}, nil
	}
	return nil, fmt.Errorf("unknown match %T", m)
}

func metaEq(key expr.MetaKey, value []byte) []expr.Any {
	return []expr.Any{
		&expr.Meta{Key: key, Register: regData},
		&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: value},
	}
}

func (w *tableWriter) loadAndLookup(load expr.Any, set string, invert bool) ([]expr.Any, error) {
	lookup, err := w.lookupNamed(set, invert)
	if err != nil {
		return nil, err
	}
	return []expr.Any{load, lookup}, nil
}

// skuidExprs compares one uid in host order; ranges are converted to network
// order first so that range and interval lookups compare numerically.
func (w *tableWriter) skuidExprs(ranges []plan.UIDRange) ([]expr.Any, error) {
	if len(ranges) == 0 {
		return nil, fmt.Errorf("uid match without ranges")
	}
	if len(ranges) == 1 && ranges[0].Single() {
		return metaEq(expr.MetaKeySKUID, nativeU32(ranges[0].First)), nil
	}
	exprs := []expr.Any{
		&expr.Meta{Key: expr.MetaKeySKUID, Register: regData},
		&expr.Byteorder{SourceRegister: regData, DestRegister: regData, Op: expr.ByteorderHton, Len: u32Len, Size: u32Len},
	}
	if len(ranges) == 1 {
		return append(exprs, &expr.Range{Op: expr.CmpOpEq, Register: regData, FromData: bigU32(ranges[0].First), ToData: bigU32(ranges[0].Last)}), nil
	}
	lookup, err := w.anonymousSet(nftables.TypeUID, true, uidIntervalElements(ranges))
	if err != nil {
		return nil, err
	}
	return append(exprs, lookup), nil
}

func (w *tableWriter) l4protoExprs(protos []plan.Proto) ([]expr.Any, error) {
	switch len(protos) {
	case 0:
		return nil, fmt.Errorf("protocol match without protocols")
	case 1:
		return metaEq(expr.MetaKeyL4PROTO, []byte{byte(protos[0])}), nil
	}
	elems := make([]nftables.SetElement, len(protos))
	for i, p := range protos {
		elems[i] = nftables.SetElement{Key: []byte{byte(p)}}
	}
	lookup, err := w.anonymousSet(nftables.TypeInetProto, false, elems)
	if err != nil {
		return nil, err
	}
	return []expr.Any{&expr.Meta{Key: expr.MetaKeyL4PROTO, Register: regData}, lookup}, nil
}

func (w *tableWriter) dportExprs(ports []uint16) ([]expr.Any, error) {
	load := &expr.Payload{DestRegister: regData, Base: expr.PayloadBaseTransportHeader, Offset: thDportOffset, Len: portLen}
	switch len(ports) {
	case 0:
		return nil, fmt.Errorf("port match without ports")
	case 1:
		return []expr.Any{load, &expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: bigU16(ports[0])}}, nil
	}
	elems := make([]nftables.SetElement, len(ports))
	for i, p := range ports {
		elems[i] = nftables.SetElement{Key: bigU16(p)}
	}
	lookup, err := w.anonymousSet(nftables.TypeInetService, false, elems)
	if err != nil {
		return nil, err
	}
	return []expr.Any{load, lookup}, nil
}

func ifnameKeyOf(d plan.Direction) expr.MetaKey {
	if d == plan.DirIn {
		return expr.MetaKeyIIFNAME
	}
	return expr.MetaKeyOIFNAME
}

// ifnameExprs compares a name as 16 padded bytes, a prefix pattern as its
// prefix bytes only; several exact names become an anonymous set.
func (w *tableWriter) ifnameExprs(m plan.Ifname) ([]expr.Any, error) {
	load := &expr.Meta{Key: ifnameKeyOf(m.Dir), Register: regData}
	if len(m.Names) == 1 {
		key := ifnameKey(m.Names[0])
		if prefix, ok := plan.IfnamePrefix(m.Names[0]); ok {
			key = []byte(prefix)
		}
		return []expr.Any{load, &expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: key}}, nil
	}
	elems := make([]nftables.SetElement, len(m.Names))
	for i, name := range m.Names {
		if strings.HasSuffix(name, plan.IfnameWildcard) {
			return nil, fmt.Errorf("interface pattern %q in a list", name)
		}
		elems[i] = nftables.SetElement{Key: ifnameKey(name)}
	}
	lookup, err := w.anonymousSet(nftables.TypeIFName, false, elems)
	if err != nil {
		return nil, err
	}
	return []expr.Any{load, lookup}, nil
}

func daddrLoad(v4 bool) *expr.Payload {
	if v4 {
		return &expr.Payload{DestRegister: regData, Base: expr.PayloadBaseNetworkHeader, Offset: ipv4DaddrOffset, Len: net4Len}
	}
	return &expr.Payload{DestRegister: regData, Base: expr.PayloadBaseNetworkHeader, Offset: ipv6DaddrOffset, Len: net6Len}
}

const (
	net4Len = 4
	net6Len = 16
)

func (w *tableWriter) daddrExprs(prefixes []netip.Prefix) ([]expr.Any, error) {
	if len(prefixes) == 0 {
		return nil, fmt.Errorf("daddr match without prefixes")
	}
	v4 := prefixes[0].Addr().Is4()
	load := daddrLoad(v4)
	if len(prefixes) == 1 {
		return append([]expr.Any{load}, prefixCmp(prefixes[0])...), nil
	}
	key := nftables.TypeIP6Addr
	if v4 {
		key = nftables.TypeIPAddr
	}
	lookup, err := w.anonymousSet(key, true, addrIntervalElements(prefixRanges(prefixes)))
	if err != nil {
		return nil, err
	}
	return []expr.Any{load, lookup}, nil
}

// prefixCmp masks the loaded address to the prefix length and compares it.
func prefixCmp(p netip.Prefix) []expr.Any {
	network := p.Masked().Addr().AsSlice()
	if p.IsSingleIP() {
		return []expr.Any{&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: network}}
	}
	return []expr.Any{
		&expr.Bitwise{SourceRegister: regData, DestRegister: regData, Len: uint32(len(network)), Mask: maskBytes(p), Xor: make([]byte, len(network))},
		&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: network},
	}
}

func maskBytes(p netip.Prefix) []byte {
	b := make([]byte, p.Addr().BitLen()/8)
	for i := 0; i < p.Bits(); i++ {
		b[i/8] |= 0x80 >> (i % 8)
	}
	return b
}

func (w *tableWriter) daddrSetExprs(name string) ([]expr.Any, error) {
	set, ok := w.plan.Set(name)
	if !ok || set.Kind.Family() == plan.FamilyAny {
		return nil, fmt.Errorf("daddr match on unknown address set %q", name)
	}
	return w.loadAndLookup(daddrLoad(set.Kind == plan.SetIPv4), name, false)
}

func markMatchExprs(m plan.Mark) []expr.Any {
	return []expr.Any{
		&expr.Meta{Key: expr.MetaKeyMARK, Register: regData},
		&expr.Bitwise{SourceRegister: regData, DestRegister: regData, Len: u32Len, Mask: nativeU32(m.Mask), Xor: nativeU32(0)},
		&expr.Cmp{Op: expr.CmpOpEq, Register: regData, Data: nativeU32(m.Value)},
	}
}

// markOrExprs is "meta mark set meta mark | bits": (mark & ^bits) ^ bits
// sets the bits and keeps every other bit of netd's fwmark.
func markOrExprs(bits uint32) []expr.Any {
	return []expr.Any{
		&expr.Meta{Key: expr.MetaKeyMARK, Register: regData},
		&expr.Bitwise{SourceRegister: regData, DestRegister: regData, Len: u32Len, Mask: nativeU32(^bits), Xor: nativeU32(bits)},
		&expr.Meta{Key: expr.MetaKeyMARK, SourceRegister: true, Register: regData},
	}
}
