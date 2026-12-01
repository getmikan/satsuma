package iptables

import (
	"fmt"
	"strconv"
	"strings"
)

// saveTable is one table section of iptables-save output.
type saveTable struct {
	chains []string
	rules  []saveRule
}

// ownedChains lists the declared chains of an owner.
func (t *saveTable) ownedChains(o Owner) []string {
	var out []string
	for _, c := range t.chains {
		if o.owns(c) {
			out = append(out, c)
		}
	}
	return out
}

// ruleCounts is the number of rules of every chain.
func (t *saveTable) ruleCounts() map[string]int {
	counts := make(map[string]int)
	for _, r := range t.rules {
		counts[r.chain]++
	}
	return counts
}

// jumpsInto returns the rules of chains outside the owner that jump to one of
// its chains: the hooks into built-in chains.
func (t *saveTable) jumpsInto(o Owner) []saveRule {
	var out []saveRule
	for _, r := range t.rules {
		if !o.owns(r.chain) && o.owns(r.target()) {
			out = append(out, r)
		}
	}
	return out
}

// parseSave reads the output of "iptables-save [-c] -t table".
func parseSave(out []byte) (map[string]*saveTable, error) {
	tables := make(map[string]*saveTable)
	var cur *saveTable
	for n, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "#") || line == "COMMIT":
			continue
		case strings.HasPrefix(line, "*"):
			cur = &saveTable{}
			tables[strings.TrimPrefix(line, "*")] = cur
		case cur == nil:
			return nil, fmt.Errorf("iptables-save line %d outside a table: %q", n+1, line)
		case strings.HasPrefix(line, ":"):
			decl := strings.Fields(line[1:])
			if len(decl) == 0 {
				return nil, fmt.Errorf("iptables-save line %d: empty chain declaration", n+1)
			}
			cur.chains = append(cur.chains, decl[0])
		default:
			rule, err := parseSaveRule(line)
			if err != nil {
				return nil, fmt.Errorf("iptables-save line %d: %w", n+1, err)
			}
			cur.rules = append(cur.rules, rule)
		}
	}
	return tables, nil
}

// parseSaveRule reads "[packets:bytes] -A CHAIN spec" or "-A CHAIN spec".
func parseSaveRule(line string) (saveRule, error) {
	var r saveRule
	if strings.HasPrefix(line, "[") {
		end := strings.IndexByte(line, ']')
		if end < 0 {
			return r, fmt.Errorf("unterminated counters: %q", line)
		}
		var err error
		if r.packets, r.bytes, err = parseCounters(line[1:end]); err != nil {
			return r, err
		}
		line = strings.TrimSpace(line[end+1:])
	}
	fields := strings.SplitN(line, " ", 3)
	if len(fields) < 2 || fields[0] != "-A" {
		return r, fmt.Errorf("not a rule: %q", line)
	}
	r.chain = fields[1]
	if len(fields) == 3 {
		r.spec = strings.TrimSpace(fields[2])
	}
	return r, nil
}

func parseCounters(s string) (packets, bytes uint64, err error) {
	p, b, ok := strings.Cut(s, ":")
	if !ok {
		return 0, 0, fmt.Errorf("bad counters %q", s)
	}
	if packets, err = strconv.ParseUint(p, 10, 64); err != nil {
		return 0, 0, fmt.Errorf("bad packet counter %q: %w", p, err)
	}
	if bytes, err = strconv.ParseUint(b, 10, 64); err != nil {
		return 0, 0, fmt.Errorf("bad byte counter %q: %w", b, err)
	}
	return packets, bytes, nil
}
