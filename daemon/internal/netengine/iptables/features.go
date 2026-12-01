package iptables

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"sync"
)

// ErrUnusable wraps why an optional extension failed its check: the kernel
// or the binary lacks it, and nothing was left behind.
var ErrUnusable = errors.New("iptables: extension unusable")

// Features are the optional xtables extensions the kernel has for one
// address family.
type Features struct {
	// Addrtype is -m addrtype (xt_addrtype). Some GKI kernels lack the
	// module; then "the destination is local" is rendered as the loopback
	// prefix, which is what REDIRECT and DNAT in OUTPUT rewrite to, and the
	// proxy's own address returns (local_ips, reserved ranges) cover the rest.
	Addrtype bool
}

// fullFeatures is the reference rendering: golden files and diagnostics.
var fullFeatures = Features{Addrtype: true}

// CheckAddrtype tries -m addrtype --dst-type LOCAL in chain, a throwaway
// chain in *filter that no packet reaches, in a restore run of its own, so a
// kernel without xt_addrtype fails only this check; the chain is removed
// again. It returns nil when the match works, an error wrapping ErrUnusable
// when it does not, and any other error when the chain could not be removed.
func CheckAddrtype(ctx context.Context, run CommandRunner, restoreBin, chain string) error {
	create := fmt.Sprintf("*%s\n:%s - [0:0]\n-A %s -m addrtype --dst-type LOCAL -j %s\nCOMMIT\n",
		tableFilter, chain, chain, targetReturn)
	if _, err := run.Run(ctx, restoreBin, restoreArgs, []byte(create)); err != nil {
		return fmt.Errorf("%w: addrtype: %w", ErrUnusable, err)
	}
	remove := fmt.Sprintf("*%s\n-F %s\n-X %s\nCOMMIT\n", tableFilter, chain, chain)
	if _, err := run.Run(ctx, restoreBin, restoreArgs, []byte(remove)); err != nil {
		return fmt.Errorf("remove %s: %w", chain, err)
	}
	return nil
}

// featureCache finds the extensions of each family once per process, the
// first time a table of that family is rendered. The guard is applied
// without a full probe (early-guard at boot), so it cannot wait for one.
type featureCache struct {
	mu    sync.Mutex
	known map[family]Features
}

func (b *Backend) features(ctx context.Context, fam family) (Features, error) {
	c := &b.feats
	c.mu.Lock()
	defer c.mu.Unlock()
	if f, ok := c.known[fam]; ok {
		return f, nil
	}
	chain := fmt.Sprintf("%sAT%d", ProbeChainPrefix, os.Getpid())
	var f Features
	switch err := CheckAddrtype(ctx, b.run, fam.restore(b.bins), chain); {
	case err == nil:
		f.Addrtype = true
	case errors.Is(err, ErrUnusable):
		b.log.Info("iptables: xt_addrtype is unusable, local destinations match loopback only",
			"family", fam.String(), "err", err)
	default:
		return Features{}, fmt.Errorf("%s: %w", fam, err)
	}
	if c.known == nil {
		c.known = make(map[family]Features)
	}
	c.known[fam] = f
	return f, nil
}

// loopbackPrefix is where REDIRECT and DNAT in OUTPUT send a local packet.
func (f family) loopbackPrefix() netip.Prefix {
	if f == ipv6 {
		return netip.PrefixFrom(netip.IPv6Loopback(), 128)
	}
	return netip.MustParsePrefix("127.0.0.0/8")
}
