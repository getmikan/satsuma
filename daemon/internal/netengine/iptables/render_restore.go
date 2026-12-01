package iptables

import (
	"fmt"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// RenderRestore renders the iptables-restore input that builds the owner's
// chains on a device without any Satsuma chain, for IPv4 and, with withIPv6,
// IPv6. It is what golden tests and diagnostics show; ApplyTable also
// removes stale chains and keeps existing jumps.
func RenderRestore(t plan.Table, owner Owner, withIPv6 bool) (string, error) {
	var b strings.Builder
	for _, fam := range families(withIPv6) {
		chains, err := renderFamily(t, owner, fam, fullFeatures)
		if err != nil {
			return "", fmt.Errorf("%s: %w", fam, err)
		}
		fmt.Fprintf(&b, "# %s-restore %s\n", fam, strings.Join(restoreArgs, " "))
		b.WriteString(buildScript(chains, nil, owner))
	}
	return b.String(), nil
}
