package iptables

import "fmt"

// ruleSpec is the match part of one iptables rule: a single alternative of a
// plan rule whose sets and lists were expanded.
type ruleSpec struct {
	in          string
	out         string
	dst         string
	proto       string
	dport       string
	uidOwner    string
	gidOwner    string
	mark        string
	dstLocal    bool
	transparent bool
}

// set assigns one field and refuses a second value for it: a rule matches
// each property at most once.
func set(field *string, value, name string) error {
	if *field != "" {
		return fmt.Errorf("rule matches %s twice", name)
	}
	*field = value
	return nil
}

// args renders the matches in the order iptables-save prints them.
func (s ruleSpec) args() []string {
	var a []string
	add := func(flag, value string) {
		if value != "" {
			a = append(a, flag, value)
		}
	}
	add("-d", s.dst)
	add("-i", s.in)
	add("-o", s.out)
	add("-p", s.proto)
	if s.dport != "" {
		a = append(a, "-m", s.proto, "--dport", s.dport)
	}
	if s.uidOwner != "" || s.gidOwner != "" {
		a = append(a, "-m", "owner")
		add("--uid-owner", s.uidOwner)
		add("--gid-owner", s.gidOwner)
	}
	if s.mark != "" {
		a = append(a, "-m", "mark", "--mark", s.mark)
	}
	if s.dstLocal {
		a = append(a, "-m", "addrtype", "--dst-type", "LOCAL")
	}
	if s.transparent {
		a = append(a, "-m", "socket", "--transparent")
	}
	return a
}
