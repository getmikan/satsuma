package iptables

import (
	"fmt"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// renderedChain is one SATSUMA_* chain of one family, ready for a restore.
type renderedChain struct {
	name  string
	table string
	// hook is the built-in chain jumping here; empty for regular chains.
	hook  string
	lines []string
	jumps []string
}

// renderFamily renders the owner's plan table for one family with the
// extensions feats says the kernel has. Base chains without rules in this
// family and regular chains no rendered rule jumps to are left out, so an
// IPv6-only chain never appears in iptables.
func renderFamily(t plan.Table, owner Owner, fam family, feats Features) ([]renderedChain, error) {
	tables, err := chainTables(t)
	if err != nil {
		return nil, err
	}
	x := expander{table: t, fam: fam, feats: feats}
	byName := make(map[string]renderedChain, len(t.Chains))
	for _, c := range t.Chains {
		rc, err := x.renderChain(c, tables[c.Name], owner)
		if err != nil {
			return nil, err
		}
		byName[c.Name] = rc
	}
	reachable := reachableChains(t, byName)
	var out []renderedChain
	for _, c := range t.Chains {
		rc := byName[c.Name]
		keep := len(rc.lines) > 0
		if !c.Base() {
			keep = reachable[c.Name]
		}
		if keep {
			out = append(out, rc)
		}
	}
	return out, nil
}

func (x expander) renderChain(c plan.Chain, table string, owner Owner) (renderedChain, error) {
	rc := renderedChain{name: ChainName(c.Name), table: table}
	if !owner.owns(rc.name) {
		return rc, fmt.Errorf("chain %s does not belong to this component", rc.name)
	}
	if c.Base() {
		b, err := builtinOf(c)
		if err != nil {
			return rc, err
		}
		rc.hook = b.chain
	}
	for _, r := range c.Rules {
		if !x.fam.includes(r.Family) {
			continue
		}
		lines, err := x.ruleLines(rc.name, r, c.Base())
		if err != nil {
			return rc, fmt.Errorf("chain %s: %w", c.Name, err)
		}
		rc.lines = append(rc.lines, lines...)
		if j, ok := r.Action.(plan.Jump); ok && len(lines) > 0 {
			rc.jumps = append(rc.jumps, j.Chain)
		}
	}
	rc.lines = trimTrailingReturns(rc.lines)
	return rc, nil
}

// trimTrailingReturns drops RETURN rules at the end of a chain: falling off
// the end returns as well. A chain that only returned ends up empty and is
// not created, which keeps IPv4-only logic out of ip6tables.
func trimTrailingReturns(lines []string) []string {
	for len(lines) > 0 && strings.HasSuffix(lines[len(lines)-1], " -j "+targetReturn) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func (x expander) ruleLines(chain string, r plan.Rule, base bool) ([]string, error) {
	specs, err := x.specs(r)
	if err != nil {
		return nil, err
	}
	targets, err := x.targets(r, base)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, s := range specs {
		for _, t := range targets {
			args := append(s.args(), t...)
			lines = append(lines, "-A "+chain+" "+strings.Join(args, " "))
		}
	}
	return lines, nil
}

// chainTables places base chains by their hook and regular chains in the
// table of the chains that jump to them.
func chainTables(t plan.Table) (map[string]string, error) {
	tables := make(map[string]string, len(t.Chains))
	for _, c := range t.Chains {
		if !c.Base() {
			continue
		}
		b, err := builtinOf(c)
		if err != nil {
			return nil, err
		}
		tables[c.Name] = b.table
	}
	for propagateTables(t, tables) {
	}
	for _, c := range t.Chains {
		if tables[c.Name] == "" {
			return nil, fmt.Errorf("chain %s is not reachable from a base chain", c.Name)
		}
	}
	return tables, nil
}

// propagateTables gives jump targets the table of the chain jumping to them
// and reports whether it placed any chain.
func propagateTables(t plan.Table, tables map[string]string) bool {
	changed := false
	for _, c := range t.Chains {
		if tables[c.Name] == "" {
			continue
		}
		for _, target := range jumpTargets(c) {
			if tables[target] == "" {
				tables[target] = tables[c.Name]
				changed = true
			}
		}
	}
	return changed
}

func jumpTargets(c plan.Chain) []string {
	var out []string
	for _, r := range c.Rules {
		if j, ok := r.Action.(plan.Jump); ok {
			out = append(out, j.Chain)
		}
	}
	return out
}

// reachableChains follows the rendered jumps from the base chains that have
// rules in this family.
func reachableChains(t plan.Table, rendered map[string]renderedChain) map[string]bool {
	reachable := make(map[string]bool)
	var visit func(string)
	visit = func(name string) {
		if reachable[name] {
			return
		}
		reachable[name] = true
		for _, next := range rendered[name].jumps {
			visit(next)
		}
	}
	for _, c := range t.Chains {
		if c.Base() && len(rendered[c.Name].lines) > 0 {
			visit(c.Name)
		}
	}
	return reachable
}
