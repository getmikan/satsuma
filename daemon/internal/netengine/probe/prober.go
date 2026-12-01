// Package probe finds out what the kernel can do by trying it: a throwaway
// nftables table and throwaway iptables chains that no packet reaches, the
// TUN device and the IPv6 stack. It never reads /proc/config.gz, and it
// always removes what it created.
package probe

import (
	"context"
	"errors"
	"log/slog"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
	"github.com/getmikan/satsuma/daemon/internal/netengine/nft"
)

// Prober probes one network namespace.
type Prober struct {
	nft  *nft.Backend
	run  iptables.CommandRunner
	bins iptables.Binaries
	log  *slog.Logger
	// pid names the throwaway table and chains, so two probes never collide.
	pid       int
	tunPaths  []string
	ipv6Path  string
	kernelRel func() (string, error)
}

// Config are the parts of a Prober; empty paths mean the device defaults.
type Config struct {
	Nft      *nft.Backend
	Runner   iptables.CommandRunner
	Binaries iptables.Binaries
	Log      *slog.Logger
	PID      int
	// TunPaths are the TUN clone devices to try; empty means /dev/tun and
	// /dev/net/tun.
	TunPaths []string
	IPv6Path string
}

func New(c Config) *Prober {
	p := &Prober{
		nft: c.Nft, run: c.Runner, bins: c.Binaries, log: c.Log, pid: c.PID,
		tunPaths: c.TunPaths, ipv6Path: c.IPv6Path, kernelRel: kernelRelease,
	}
	if len(p.tunPaths) == 0 {
		p.tunPaths = defaultTunPaths
	}
	if p.ipv6Path == "" {
		p.ipv6Path = DefaultIPv6Path
	}
	if p.log == nil {
		p.log = slog.Default()
	}
	return p
}

// Probe tests every capability. A missing feature is a false field, not an
// error; the error reports a cancelled context or a probe that could not
// clean up after itself.
func (p *Prober) Probe(ctx context.Context) (netengine.Capabilities, error) {
	var caps netengine.Capabilities
	release, relErr := p.kernelRel()
	caps.KernelRelease = release
	caps.IPv6 = HasIPv6(p.ipv6Path)
	caps.TunDevice = tunUsable(p.tunPaths)

	nftRes, nftErr := p.probeNft(ctx)
	caps.Nftables, caps.NftTProxy, caps.NftSocket = nftRes.usable, nftRes.tproxy, nftRes.socket

	v4, v4Err := p.probeIptables(ctx, p.bins.Restore4, probeLoopback4)
	setIptables4(&caps, v4)
	var v6Err error
	if caps.IPv6 {
		var v6 iptablesResult
		v6, v6Err = p.probeIptables(ctx, p.bins.Restore6, probeLoopback6)
		setIptables6(&caps, v6)
	}
	return caps, errors.Join(relErr, nftErr, v4Err, v6Err, ctx.Err())
}

// setIptables4 records the IPv4 probe: the proxy needs mangle, nat and filter.
func setIptables4(caps *netengine.Capabilities, r iptablesResult) {
	caps.IptablesRestore = r.mangle && r.nat && r.filter
	caps.XtTProxy, caps.XtAddrtype = r.tproxy, r.addrtype
}

// setIptables6 records the IPv6 probe. The guard, leak prevention and
// TPROXY need only filter and mangle; nat (ip6table_nat, often missing on
// GKI kernels) is reported on its own.
func setIptables6(caps *netengine.Capabilities, r iptablesResult) {
	caps.Ip6tablesRestore, caps.Ip6tablesNat = r.mangle && r.filter, r.nat
	caps.XtTProxy6, caps.XtAddrtype6 = r.tproxy, r.addrtype
}

// ChooseBackend picks the packet filter: the forced one, else nftables when
// it can run TPROXY, else iptables when it can, else whichever works at all.
func ChooseBackend(caps netengine.Capabilities, forced netengine.BackendKind) netengine.BackendKind {
	switch {
	case forced != netengine.BackendNone:
		return forced
	case caps.Nftables && caps.NftTProxy:
		return netengine.BackendNftables
	case caps.IptablesRestore && caps.XtTProxy:
		return netengine.BackendIptables
	case caps.Nftables:
		return netengine.BackendNftables
	case caps.IptablesRestore:
		return netengine.BackendIptables
	}
	return netengine.BackendNone
}
