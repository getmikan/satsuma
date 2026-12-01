package iptables

import "strings"

// saveRule is one "-A CHAIN spec" line of iptables-save, with its counters
// when saved with -c.
type saveRule struct {
	chain   string
	spec    string
	packets uint64
	bytes   uint64
}

// target returns the chain or target after -j (or -g).
func (r saveRule) target() string {
	fields := strings.Fields(r.spec)
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "-j" || fields[i] == "-g" {
			return fields[i+1]
		}
	}
	return ""
}

// plainJump reports whether the rule only jumps to target, the form Satsuma
// adds to built-in chains.
func (r saveRule) plainJump(target string) bool {
	return r.spec == "-j "+target
}
