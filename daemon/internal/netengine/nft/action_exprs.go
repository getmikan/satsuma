package nft

import (
	"fmt"
	"net/netip"

	"github.com/google/nftables/expr"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

const (
	// regAddr holds a TPROXY or DNAT address; the port then goes to regPort.
	regAddr = regData
	// natProtoSpecified is NF_NAT_RANGE_PROTO_SPECIFIED: the port is part of
	// the NAT target.
	natProtoSpecified = unix.NF_NAT_RANGE_PROTO_SPECIFIED
)

func actionExprs(a plan.Action) ([]expr.Any, error) {
	switch a := a.(type) {
	case plan.Verdict:
		return verdictExprs(a)
	case plan.Jump:
		return []expr.Any{&expr.Verdict{Kind: expr.VerdictJump, Chain: a.Chain}}, nil
	case plan.TProxy:
		return tproxyExprs(a), nil
	case plan.Redirect:
		return []expr.Any{
			&expr.Immediate{Register: regData, Data: bigU16(a.Port)},
			&expr.Redir{RegisterProtoMin: regData, Flags: natProtoSpecified},
		}, nil
	case plan.DNAT:
		return []expr.Any{
			&expr.Immediate{Register: regAddr, Data: a.Addr.AsSlice()},
			&expr.Immediate{Register: regPort, Data: bigU16(a.Port)},
			&expr.NAT{Type: expr.NATTypeDestNAT, Family: uint32(nfproto(a.Addr)), RegAddrMin: regAddr, RegProtoMin: regPort, Specified: true},
		}, nil
	case plan.Reject:
		return []expr.Any{rejectExpr(a.With)}, nil
	}
	return nil, fmt.Errorf("unknown action %T", a)
}

func verdictExprs(v plan.Verdict) ([]expr.Any, error) {
	switch v {
	case plan.Accept:
		return []expr.Any{&expr.Verdict{Kind: expr.VerdictAccept}}, nil
	case plan.Return:
		return []expr.Any{&expr.Verdict{Kind: expr.VerdictReturn}}, nil
	case plan.Drop:
		return []expr.Any{&expr.Verdict{Kind: expr.VerdictDrop}}, nil
	}
	return nil, fmt.Errorf("unknown verdict %d", v)
}

// tproxyExprs assigns the socket and accepts: the tproxy expression itself
// only breaks the rule when no listener is found.
func tproxyExprs(a plan.TProxy) []expr.Any {
	accept := &expr.Verdict{Kind: expr.VerdictAccept}
	if !a.Addr.IsValid() {
		return []expr.Any{
			&expr.Immediate{Register: regPort, Data: bigU16(a.Port)},
			&expr.TProxy{Family: unix.NFPROTO_UNSPEC, TableFamily: unix.NFPROTO_INET, RegPort: regPort},
			accept,
		}
	}
	return []expr.Any{
		&expr.Immediate{Register: regAddr, Data: a.Addr.AsSlice()},
		&expr.Immediate{Register: regPort, Data: bigU16(a.Port)},
		&expr.TProxy{Family: nfproto(a.Addr), TableFamily: unix.NFPROTO_INET, RegAddr: regAddr, RegPort: regPort},
		accept,
	}
}

func nfproto(a netip.Addr) byte {
	if a.Is4() {
		return unix.NFPROTO_IPV4
	}
	return unix.NFPROTO_IPV6
}

func rejectExpr(k plan.RejectKind) *expr.Reject {
	switch k {
	case plan.RejectTCPReset:
		return &expr.Reject{Type: unix.NFT_REJECT_TCP_RST}
	case plan.RejectAdminProhibited:
		return &expr.Reject{Type: unix.NFT_REJECT_ICMPX_UNREACH, Code: unix.NFT_REJECT_ICMPX_ADMIN_PROHIBITED}
	}
	return &expr.Reject{Type: unix.NFT_REJECT_ICMPX_UNREACH, Code: unix.NFT_REJECT_ICMPX_PORT_UNREACH}
}
