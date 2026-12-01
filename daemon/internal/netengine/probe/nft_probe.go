package probe

import (
	"context"
	"fmt"
	"net/netip"
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

const (
	probeChain     = "probe"
	probeJumpChain = "probe_target"
	// probePort is never listened on: the probe rules only have to load.
	probePort uint16 = 1
)

var (
	probeLoopback4 = netip.MustParseAddr("127.0.0.1")
	probeLoopback6 = netip.MustParseAddr("::1")
)

// nftProbeTable is a throwaway table with every chain type satsuma_proxy
// hooks and, in a regular chain that no packet reaches, one rule per
// expression the planner uses except tproxy and socket, which are tried on
// their own. Loading it proves the modules are there without touching
// traffic: the base chains have no rules.
func nftProbeTable(name string) plan.Table {
	return plan.Table{
		Name: name,
		Sets: []plan.Set{
			{Name: "uids", Kind: plan.SetUID, UIDs: []uint32{netengine.AppUIDStart}},
			{Name: "ifaces", Kind: plan.SetIfname, Ifnames: []string{plan.LoopbackIface}},
			{Name: "addrs4", Kind: plan.SetIPv4, Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}},
			{Name: "addrs6", Kind: plan.SetIPv6, Prefixes: []netip.Prefix{netip.MustParsePrefix("2001:db8::/32")}},
		},
		Chains: []plan.Chain{
			{Name: "p_route", Hook: plan.HookOutput, Type: plan.ChainRoute, Priority: plan.PriorityMangle},
			{Name: "p_nat_out", Hook: plan.HookOutput, Type: plan.ChainNAT, Priority: plan.PriorityDstNAT},
			{Name: "p_nat_pre", Hook: plan.HookPrerouting, Type: plan.ChainNAT, Priority: plan.PriorityDstNAT},
			{Name: "p_pre", Hook: plan.HookPrerouting, Type: plan.ChainFilter, Priority: plan.PriorityMangle},
			{Name: "p_in", Hook: plan.HookInput, Type: plan.ChainFilter, Priority: plan.PriorityFilter},
			{Name: probeChain, Rules: probeRules()},
			{Name: probeJumpChain},
		},
	}
}

func probeRules() []plan.Rule {
	tcp := plan.L4Proto{Protos: []plan.Proto{plan.ProtoTCP}}
	both := plan.L4Proto{Protos: []plan.Proto{plan.ProtoTCP, plan.ProtoUDP}}
	return []plan.Rule{
		{Matches: []plan.Match{plan.SkUID{Ranges: []plan.UIDRange{{First: 0, Last: 0}}}, plan.SkGID{GID: netengine.CoreGID}}, Action: plan.Return},
		{Matches: []plan.Match{plan.SkUID{Ranges: []plan.UIDRange{{First: 10000, Last: 19999}, {First: 30000, Last: 39999}}}, both, plan.DPort{Ports: []uint16{53}}}, MarkOr: netengine.DNSMark, Action: plan.Accept},
		{Matches: []plan.Match{plan.SkUID{Ranges: []plan.UIDRange{{First: 10000, Last: 99999}}}, plan.SkUIDSet{Set: "uids", Invert: true}}, Action: plan.Jump{Chain: probeJumpChain}},
		{Matches: []plan.Match{plan.Ifname{Dir: plan.DirOut, Names: []string{"rndis*"}}, plan.IfnameSet{Dir: plan.DirIn, Set: "ifaces"}}, Action: plan.Return},
		{Matches: []plan.Match{plan.FibDaddrLocal{}, plan.Mark{Mask: netengine.DataMask, Value: netengine.DataMark}}, Counter: true, Action: plan.Drop},
		{Family: plan.FamilyIPv4, Matches: []plan.Match{plan.Daddr{Prefixes: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("240.0.0.0/4")}}, plan.DaddrSet{Set: "addrs4"}}, Action: plan.Return},
		{Family: plan.FamilyIPv6, Matches: []plan.Match{plan.Daddr{Prefixes: []netip.Prefix{netip.MustParsePrefix("fe80::/10")}}, plan.DaddrSet{Set: "addrs6"}}, Action: plan.Return},
		{Matches: []plan.Match{tcp, plan.DPort{Ports: []uint16{853, 8853}}}, Action: plan.Reject{With: plan.RejectTCPReset}},
		{Action: plan.Reject{With: plan.RejectAdminProhibited}},
		{Matches: []plan.Match{plan.L4Proto{Protos: []plan.Proto{plan.ProtoUDP}}}, Action: plan.Reject{With: plan.RejectPortUnreachable}},
		{Family: plan.FamilyIPv4, Matches: []plan.Match{both}, Action: plan.DNAT{Addr: probeLoopback4, Port: probePort}},
		{Family: plan.FamilyIPv6, Matches: []plan.Match{both}, Action: plan.DNAT{Addr: probeLoopback6, Port: probePort}},
		{Matches: []plan.Match{tcp}, Action: plan.Redirect{Port: probePort}},
	}
}

// withRules returns a copy of t whose probe chain has the extra rules.
func withRules(t plan.Table, extra ...plan.Rule) plan.Table {
	out := t
	out.Chains = slices.Clone(t.Chains)
	for i, c := range out.Chains {
		if c.Name == probeChain {
			out.Chains[i].Rules = append(slices.Clone(c.Rules), extra...)
		}
	}
	return out
}

func tproxyRules() []plan.Rule {
	tcp := plan.L4Proto{Protos: []plan.Proto{plan.ProtoTCP}}
	return []plan.Rule{
		{Family: plan.FamilyIPv4, Matches: []plan.Match{tcp}, Action: plan.TProxy{Addr: probeLoopback4, Port: probePort}},
		{Matches: []plan.Match{tcp}, MarkOr: netengine.DataMark, Action: plan.TProxy{Port: probePort}},
	}
}

func socketRule() plan.Rule {
	return plan.Rule{
		Matches: []plan.Match{plan.L4Proto{Protos: []plan.Proto{plan.ProtoTCP}}, plan.SocketTransparent{}},
		Action:  plan.Return,
	}
}

// nftResult is what the nftables probe found.
type nftResult struct {
	usable, tproxy, socket bool
}

// probeNft loads the probe table, then the same table with tproxy and with
// socket rules, and deletes it at the end. Every load is one transaction, so
// a failed one leaves nothing behind.
func (p *Prober) probeNft(ctx context.Context) (nftResult, error) {
	var res nftResult
	if err := p.nft.Available(ctx); err != nil {
		p.log.Debug("probe: nftables unavailable", "err", err)
		return res, nil
	}
	name := fmt.Sprintf("satsuma_probe_%d", p.pid)
	base := nftProbeTable(name)
	if err := p.nft.ReplaceTable(ctx, base); err != nil {
		p.log.Debug("probe: nftables lacks a needed feature", "err", err)
		return res, nil
	}
	res.usable = true
	res.tproxy = p.loads(ctx, "tproxy", withRules(base, tproxyRules()...))
	res.socket = p.loads(ctx, "socket", withRules(base, socketRule()))
	return res, p.removeNftProbe(ctx, name)
}

// loads reports whether the kernel accepts the table; a refusal means the
// feature is missing and is only worth a debug line.
func (p *Prober) loads(ctx context.Context, feature string, t plan.Table) bool {
	if err := p.nft.ReplaceTable(ctx, t); err != nil {
		p.log.Debug("probe: nftables feature unusable", "feature", feature, "err", err)
		return false
	}
	return true
}

func (p *Prober) removeNftProbe(ctx context.Context, name string) error {
	if err := p.nft.DeleteTable(ctx, name); err != nil {
		return fmt.Errorf("probe: remove %s: %w", name, err)
	}
	return nil
}
