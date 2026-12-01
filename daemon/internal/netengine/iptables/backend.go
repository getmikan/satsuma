package iptables

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// restoreArgs keep the tables Satsuma does not own (--noflush) and wait up
// to five seconds for the xtables lock that netd also takes.
var restoreArgs = []string{"--noflush", "-w", "5"}

// Backend applies plan tables with iptables-restore.
type Backend struct {
	run   CommandRunner
	bins  Binaries
	log   *slog.Logger
	feats featureCache
}

// NewBackend builds the backend; a nil log means slog.Default.
func NewBackend(run CommandRunner, bins Binaries, log *slog.Logger) *Backend {
	if log == nil {
		log = slog.Default()
	}
	return &Backend{run: run, bins: bins, log: log}
}

// Available reports whether the IPv4 programs exist; without them no
// Satsuma chain can have been created either.
func (b *Backend) Available() error {
	for _, path := range []string{b.bins.Restore4, b.bins.Save4} {
		if !regularFile(path) {
			return fmt.Errorf("iptables: %s is missing", path)
		}
	}
	return nil
}

// ApplyTable replaces the owner's chains with the plan table in IPv4 and,
// when withIPv6 is set, IPv6. Each family is one iptables-restore run; it is
// atomic per iptables table, not across tables or families.
func (b *Backend) ApplyTable(ctx context.Context, t plan.Table, owner Owner, withIPv6 bool) error {
	for _, fam := range families(withIPv6) {
		chains, err := b.render(ctx, t, owner, fam)
		if err != nil {
			return err
		}
		if err := b.restore(ctx, fam, owner, chains); err != nil {
			return err
		}
	}
	return nil
}

// render renders the owner's plan table for one family with the extensions
// this kernel has.
func (b *Backend) render(ctx context.Context, t plan.Table, owner Owner, fam family) ([]renderedChain, error) {
	feats, err := b.features(ctx, fam)
	if err != nil {
		return nil, err
	}
	chains, err := renderFamily(t, owner, fam, feats)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fam, err)
	}
	return chains, nil
}

// RemoveChains deletes every chain of the owner and the jumps into them.
func (b *Backend) RemoveChains(ctx context.Context, owner Owner, withIPv6 bool) error {
	for _, fam := range families(withIPv6) {
		if err := b.restore(ctx, fam, owner, nil); err != nil {
			return err
		}
	}
	return nil
}

func (b *Backend) restore(ctx context.Context, fam family, owner Owner, chains []renderedChain) error {
	current, err := b.save(ctx, fam, false)
	if err != nil {
		return err
	}
	script := buildScript(chains, current, owner)
	if script == "" {
		return nil
	}
	if _, err := b.run.Run(ctx, fam.restore(b.bins), restoreArgs, []byte(script)); err != nil {
		return fmt.Errorf("%s-restore: %w", fam, err)
	}
	return nil
}

// save reads every loaded table of one family, with counters if asked. One
// run covers mangle, nat and filter, and a table whose module is not loaded
// is simply absent instead of failing the read.
func (b *Backend) save(ctx context.Context, fam family, counters bool) (map[string]*saveTable, error) {
	var args []string
	if counters {
		args = []string{"-c"}
	}
	raw, err := b.run.Run(ctx, fam.save(b.bins), args, nil)
	if err != nil {
		return nil, fmt.Errorf("%s-save: %w", fam, err)
	}
	parsed, err := parseSave(raw)
	if err != nil {
		return nil, fmt.Errorf("%s-save: %w", fam, err)
	}
	return parsed, nil
}

// Residue lists the owner's chains and the jumps into them, one item each.
func (b *Backend) Residue(ctx context.Context, owner Owner, withIPv6 bool) ([]string, error) {
	var items []string
	for _, fam := range families(withIPv6) {
		current, err := b.save(ctx, fam, false)
		if err != nil {
			return nil, err
		}
		for _, table := range owner.tables() {
			cur := current[table]
			if cur == nil {
				continue
			}
			for _, c := range cur.ownedChains(owner) {
				items = append(items, fmt.Sprintf("%s %s chain %s", fam, table, c))
			}
			for _, j := range cur.jumpsInto(owner) {
				items = append(items, fmt.Sprintf("%s %s rule -A %s %s", fam, table, j.chain, j.spec))
			}
		}
	}
	return items, nil
}

// Describe prints the owner's chains, their rules with counters and the
// jumps into them, as iptables-save shows them.
func (b *Backend) Describe(ctx context.Context, owner Owner, withIPv6 bool) (string, error) {
	var sb strings.Builder
	for _, fam := range families(withIPv6) {
		current, err := b.save(ctx, fam, true)
		if err != nil {
			return "", err
		}
		for _, table := range owner.tables() {
			sb.WriteString(describeTable(fam, table, current[table], owner))
		}
	}
	return sb.String(), nil
}

func describeTable(fam family, table string, cur *saveTable, owner Owner) string {
	if cur == nil {
		return ""
	}
	chains := cur.ownedChains(owner)
	jumps := cur.jumpsInto(owner)
	if len(chains) == 0 && len(jumps) == 0 {
		return ""
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s -t %s\n", fam, table)
	for _, j := range jumps {
		fmt.Fprintf(&sb, "  [%d:%d] -A %s %s\n", j.packets, j.bytes, j.chain, j.spec)
	}
	for _, c := range chains {
		fmt.Fprintf(&sb, "  :%s\n", c)
		for _, r := range cur.rules {
			if r.chain == c {
				fmt.Fprintf(&sb, "  [%d:%d] -A %s %s\n", r.packets, r.bytes, r.chain, r.spec)
			}
		}
	}
	return sb.String()
}

// RejectCounters sums the counters of the REJECT rules in every filter
// chain of the owner.
func (b *Backend) RejectCounters(ctx context.Context, owner Owner, withIPv6 bool) (packets, bytes uint64, err error) {
	for _, fam := range families(withIPv6) {
		current, err := b.save(ctx, fam, true)
		if err != nil {
			return 0, 0, err
		}
		cur := current[tableFilter]
		if cur == nil {
			continue
		}
		for _, r := range cur.rules {
			if owner.owns(r.chain) && r.target() == "REJECT" {
				packets += r.packets
				bytes += r.bytes
			}
		}
	}
	return packets, bytes, nil
}
