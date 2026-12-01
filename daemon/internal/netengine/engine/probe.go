package engine

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/probe"
)

// Probe tests the kernel and chooses the backend. The result is cached
// unless the context ran out during the probe: features that timed out
// would look missing.
func (e *Engine) Probe(ctx context.Context) (netengine.Capabilities, error) {
	comps, err := e.components()
	if err != nil {
		return netengine.Capabilities{}, err
	}
	caps, err := comps.prober.Probe(ctx)
	if ctx.Err() != nil {
		return caps, err
	}
	e.caps = caps
	e.backend = probe.ChooseBackend(caps, e.opts.Backend)
	e.probed = true
	e.log.Info("netengine probe",
		"backend", e.backend, "kernel", caps.KernelRelease,
		"nftables", caps.Nftables, "nft_tproxy", caps.NftTProxy, "nft_socket", caps.NftSocket,
		"iptables_restore", caps.IptablesRestore, "ip6tables_restore", caps.Ip6tablesRestore,
		"xt_tproxy", caps.XtTProxy, "xt_tproxy6", caps.XtTProxy6, "ipv6", caps.IPv6, "tun", caps.TunDevice)
	if e.opts.Backend != netengine.BackendNone && !backendWorks(caps, e.opts.Backend) {
		e.log.Warn("netengine: the forced backend failed its probe", "backend", e.opts.Backend)
	}
	return caps, err
}

func backendWorks(caps netengine.Capabilities, kind netengine.BackendKind) bool {
	switch kind {
	case netengine.BackendNftables:
		return caps.Nftables
	case netengine.BackendIptables:
		return caps.IptablesRestore
	}
	return false
}

// Backend reports the packet filter chosen by Probe.
func (e *Engine) Backend() netengine.BackendKind { return e.backend }

// ensureProbed probes once. A probe that measured the kernel but could not
// clean up after itself is logged, not fatal: its capabilities are right.
func (e *Engine) ensureProbed(ctx context.Context) error {
	if e.probed {
		return nil
	}
	_, err := e.Probe(ctx)
	if err != nil && e.probed {
		e.log.Warn("netengine: probe finished with an error", "err", err)
		return nil
	}
	return err
}
