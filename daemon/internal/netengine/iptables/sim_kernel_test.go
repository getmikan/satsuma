package iptables

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// simKernel applies iptables-restore scripts to in-memory tables and prints
// them like iptables-save, enough to check Intact against what ApplyTable
// wrote and to break things the way netd does.
type simKernel struct {
	tables map[string]*simTable
}

type simTable struct {
	chains []string
	rules  map[string][]string
}

func newSimKernel() *simKernel {
	builtins := map[string][]string{
		tableMangle: {"PREROUTING", "INPUT", "FORWARD", "OUTPUT", "POSTROUTING"},
		tableNAT:    {"PREROUTING", "INPUT", "OUTPUT", "POSTROUTING"},
		tableFilter: {"INPUT", "FORWARD", "OUTPUT"},
	}
	k := &simKernel{tables: map[string]*simTable{}}
	for name, chains := range builtins {
		k.tables[name] = &simTable{chains: chains, rules: map[string][]string{}}
	}
	return k
}

func (k *simKernel) apply(script string) error {
	var cur *simTable
	for _, line := range strings.Split(strings.TrimSpace(script), "\n") {
		switch {
		case strings.HasPrefix(line, "*"):
			cur = k.tables[line[1:]]
		case line == "COMMIT":
		case strings.HasPrefix(line, ":"):
			cur.declare(strings.Fields(line[1:])[0])
		default:
			if err := cur.command(strings.SplitN(line, " ", 3)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *simTable) declare(chain string) {
	if !slices.Contains(t.chains, chain) {
		t.chains = append(t.chains, chain)
	}
	t.rules[chain] = nil
}

func (t *simTable) command(f []string) error {
	op, chain := f[0], f[1]
	switch op {
	case "-A":
		t.rules[chain] = append(t.rules[chain], f[2])
	case "-I":
		spec := strings.TrimPrefix(f[2], "1 ")
		t.rules[chain] = append([]string{spec}, t.rules[chain]...)
	case "-D":
		i := slices.Index(t.rules[chain], f[2])
		if i < 0 {
			return fmt.Errorf("-D %s %s: no such rule", chain, f[2])
		}
		t.rules[chain] = slices.Delete(t.rules[chain], i, i+1)
	case "-F":
		t.rules[chain] = nil
	case "-X":
		t.chains = slices.DeleteFunc(t.chains, func(c string) bool { return c == chain })
	default:
		return fmt.Errorf("unknown command %q", op)
	}
	return nil
}

func (k *simKernel) save() string {
	var b strings.Builder
	for _, name := range []string{tableMangle, tableNAT, tableFilter} {
		t := k.tables[name]
		fmt.Fprintf(&b, "*%s\n", name)
		for _, c := range t.chains {
			fmt.Fprintf(&b, ":%s - [0:0]\n", c)
		}
		for _, c := range t.chains {
			for _, spec := range t.rules[c] {
				fmt.Fprintf(&b, "-A %s %s\n", c, spec)
			}
		}
		b.WriteString("COMMIT\n")
	}
	return b.String()
}

// simRunner runs iptables-save and iptables-restore of both families
// against simulated kernels.
type simRunner struct {
	v4, v6 *simKernel
}

func newSimRunner() *simRunner { return &simRunner{v4: newSimKernel(), v6: newSimKernel()} }

func (r *simRunner) Run(_ context.Context, name string, _ []string, stdin []byte) ([]byte, error) {
	k := r.v4
	if strings.Contains(name, "ip6tables") {
		k = r.v6
	}
	if strings.HasSuffix(name, "-save") {
		return []byte(k.save()), nil
	}
	return nil, k.apply(string(stdin))
}
