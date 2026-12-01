package plan

import (
	"slices"
	"strings"
)

const (
	// maxIfnameLen is IFNAMSIZ without the terminating NUL.
	maxIfnameLen = 15
	// IfnameWildcard ends a name pattern that matches a prefix.
	IfnameWildcard = "*"
	// Characters the kernel, nft text or iptables would read differently.
	forbiddenIfnameChars = `"\/:*+`
)

// cellularPrefixes are mobile data interfaces: never a trusted home network.
var cellularPrefixes = []string{"rmnet", "rmnet_data", "ccmni", "v4-", "clat", "wwan", "pdp", "seth_"}

// validIfname accepts a kernel interface name, or a prefix pattern ending in
// IfnameWildcard when wildcard is true.
func validIfname(name string, wildcard bool) bool {
	base := name
	if wildcard {
		base = strings.TrimSuffix(name, IfnameWildcard)
	}
	if base == "" || len(name) > maxIfnameLen {
		return false
	}
	for i := 0; i < len(base); i++ {
		c := base[i]
		if c <= ' ' || c >= 0x7f || strings.IndexByte(forbiddenIfnameChars, c) >= 0 {
			return false
		}
	}
	return true
}

// normalizeIfnames validates, sorts and de-duplicates interface names.
func normalizeIfnames(names []string, wildcard bool, what string) ([]string, error) {
	for _, n := range names {
		if !validIfname(n, wildcard) {
			return nil, invalidf("%s: invalid interface name %q", what, n)
		}
	}
	out := slices.Clone(names)
	slices.Sort(out)
	return slices.Compact(out), nil
}

func isCellular(name string) bool {
	for _, p := range cellularPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// IfnamePrefix reports whether name is a prefix pattern and returns the
// prefix without the wildcard.
func IfnamePrefix(name string) (string, bool) {
	return strings.CutSuffix(name, IfnameWildcard)
}
