package probe

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
)

var (
	probeTables  = []string{"mangle", "nat", "filter"}
	restoreFlags = []string{"--noflush", "-w", "5"}
)

// iptablesResult is what one family of the iptables probe found.
type iptablesResult struct {
	// mangle, nat and filter are the tables the family can run. IPv6 often
	// lacks nat on GKI kernels while its guard needs only filter.
	mangle, nat, filter bool
	tproxy              bool
	addrtype            bool
}

// probeIptables creates a throwaway chain in mangle, nat and filter of one
// family and fills the mangle one with the socket match and the TPROXY
// target to listener, an address of that family. The chain is never jumped
// to, so no packet sees it, and it is removed from every table it was
// created in. One restore usually answers everything; only a failure is
// broken down table by table. The addrtype match is tried last, in a run of
// its own, so a kernel without xt_addrtype loses only that.
func (p *Prober) probeIptables(ctx context.Context, restoreBin string, listener netip.Addr) (iptablesResult, error) {
	chain := fmt.Sprintf("%s%d", iptables.ProbeChainPrefix, p.pid)
	res, err := p.probeIptablesTables(ctx, restoreBin, chain, listener)
	if err != nil || !res.filter {
		return res, err
	}
	res.addrtype, err = p.probeAddrtype(ctx, restoreBin, chain)
	return res, err
}

func (p *Prober) probeIptablesTables(ctx context.Context, restoreBin, chain string, listener netip.Addr) (iptablesResult, error) {
	script := createScript(chain, probeTables) + tproxyScript(chain, listener)
	if _, err := p.run.Run(ctx, restoreBin, restoreFlags, []byte(script)); err == nil {
		res := iptablesResult{mangle: true, nat: true, filter: true, tproxy: true}
		return res, p.removeIptablesProbe(ctx, restoreBin, chain, probeTables)
	}
	return p.probeIptablesByTable(ctx, restoreBin, chain, listener)
}

// probeIptablesByTable finds what the combined restore tripped over. A table
// the failed run had already committed is flushed by the new declaration.
func (p *Prober) probeIptablesByTable(ctx context.Context, restoreBin, chain string, listener netip.Addr) (iptablesResult, error) {
	var (
		res     iptablesResult
		created []string
	)
	for _, table := range probeTables {
		if _, err := p.run.Run(ctx, restoreBin, restoreFlags, []byte(createScript(chain, []string{table}))); err != nil {
			p.log.Debug("probe: iptables table unusable", "program", restoreBin, "table", table, "err", err)
			continue
		}
		created = append(created, table)
		res.markTable(table)
	}
	if res.mangle {
		_, err := p.run.Run(ctx, restoreBin, restoreFlags, []byte(tproxyScript(chain, listener)))
		res.tproxy = err == nil
		if err != nil {
			p.log.Debug("probe: iptables TPROXY unusable", "err", err)
		}
	}
	return res, p.removeIptablesProbe(ctx, restoreBin, chain, created)
}

func (r *iptablesResult) markTable(table string) {
	switch table {
	case "mangle":
		r.mangle = true
	case "nat":
		r.nat = true
	case "filter":
		r.filter = true
	}
}

// probeAddrtype reports whether -m addrtype works for this family.
func (p *Prober) probeAddrtype(ctx context.Context, restoreBin, chain string) (bool, error) {
	err := iptables.CheckAddrtype(ctx, p.run, restoreBin, chain)
	if errors.Is(err, iptables.ErrUnusable) {
		p.log.Debug("probe: xt_addrtype unusable", "program", restoreBin, "err", err)
		return false, nil
	}
	return err == nil, err
}

func createScript(chain string, tables []string) string {
	var b strings.Builder
	for _, table := range tables {
		fmt.Fprintf(&b, "*%s\n:%s - [0:0]\nCOMMIT\n", table, chain)
	}
	return b.String()
}

// tproxyScript fills the mangle probe chain with what the TPROXY data plane
// needs from xtables: the socket match and the TPROXY target with its mark.
func tproxyScript(chain string, listener netip.Addr) string {
	mark := fmt.Sprintf("%#x", netengine.DataMark)
	lines := []string{
		"*mangle",
		fmt.Sprintf("-A %s -p tcp -m socket --transparent -j MARK --or-mark %s", chain, mark),
		fmt.Sprintf("-A %s -p tcp -j TPROXY --on-port %d --on-ip %s --tproxy-mark %s/%s", chain, probePort, listener, mark, mark),
		"COMMIT",
	}
	return strings.Join(lines, "\n") + "\n"
}

func (p *Prober) removeIptablesProbe(ctx context.Context, restoreBin, chain string, tables []string) error {
	if len(tables) == 0 {
		return nil
	}
	var b strings.Builder
	for _, table := range tables {
		fmt.Fprintf(&b, "*%s\n-F %s\n-X %s\nCOMMIT\n", table, chain, chain)
	}
	if _, err := p.run.Run(ctx, restoreBin, restoreFlags, []byte(b.String())); err != nil {
		return fmt.Errorf("probe: remove %s: %w", chain, err)
	}
	return nil
}
