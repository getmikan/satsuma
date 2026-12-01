package iptables

import (
	"slices"
	"strings"
)

// buildScript is the iptables-restore --noflush input that turns the current
// tables into the desired chains of one owner:
//
//   - a ":CHAIN" line creates each desired chain or flushes the existing one;
//   - stale jumps and duplicate jumps are deleted by their exact spec;
//   - chains the owner no longer wants are flushed, then deleted;
//   - the rules are appended and missing jumps inserted first in the
//     built-in chain.
//
// Every table section is committed atomically. The script is empty when
// nothing has to change.
func buildScript(desired []renderedChain, current map[string]*saveTable, owner Owner) string {
	var b strings.Builder
	for _, table := range owner.tables() {
		section := tableSection(table, chainsIn(desired, table), current[table], owner)
		b.WriteString(section)
	}
	return b.String()
}

func chainsIn(chains []renderedChain, table string) []renderedChain {
	var out []renderedChain
	for _, c := range chains {
		if c.table == table {
			out = append(out, c)
		}
	}
	return out
}

func tableSection(table string, desired []renderedChain, cur *saveTable, owner Owner) string {
	if cur == nil {
		cur = &saveTable{}
	}
	wanted := make(map[string]bool, len(desired))
	for _, c := range desired {
		wanted[c.name] = true
	}
	var stale []string
	for _, c := range cur.ownedChains(owner) {
		if !wanted[c] {
			stale = append(stale, c)
		}
	}
	deletions, present := jumpChanges(desired, cur.jumpsInto(owner))
	if len(desired) == 0 && len(stale) == 0 && len(deletions) == 0 {
		return ""
	}
	lines := []string{"*" + table}
	for _, c := range desired {
		lines = append(lines, ":"+c.name+" - [0:0]")
	}
	lines = append(lines, deletions...)
	for _, c := range stale {
		lines = append(lines, "-F "+c)
	}
	for _, c := range stale {
		lines = append(lines, "-X "+c)
	}
	for _, c := range desired {
		lines = append(lines, c.lines...)
	}
	for _, c := range desired {
		if c.hook != "" && !present[c.name] {
			lines = append(lines, "-I "+c.hook+" 1 -j "+c.name)
		}
	}
	lines = append(lines, "COMMIT")
	return strings.Join(lines, "\n") + "\n"
}

// jumpChanges keeps one plain jump from the right built-in chain into each
// desired base chain and deletes every other jump into the owner's chains:
// duplicates, jumps with extra matches and jumps into stale chains.
func jumpChanges(desired []renderedChain, jumps []saveRule) (deletions []string, present map[string]bool) {
	hooks := make(map[string]string, len(desired))
	for _, c := range desired {
		if c.hook != "" {
			hooks[c.name] = c.hook
		}
	}
	present = make(map[string]bool)
	for _, j := range jumps {
		target := j.target()
		keep := hooks[target] == j.chain && j.plainJump(target) && !present[target]
		if keep {
			present[target] = true
			continue
		}
		deletions = append(deletions, "-D "+j.chain+" "+j.spec)
	}
	slices.Sort(deletions)
	return deletions, present
}
