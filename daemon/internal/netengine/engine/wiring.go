package engine

import (
	"log/slog"
	"os"

	"github.com/vishvananda/netns"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
	"github.com/getmikan/satsuma/daemon/internal/netengine/guard"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
	"github.com/getmikan/satsuma/daemon/internal/netengine/nft"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
	"github.com/getmikan/satsuma/daemon/internal/netengine/probe"
	"github.com/getmikan/satsuma/daemon/internal/netengine/route"
)

// target is where the real components act: the caller's network namespace
// in production, a test namespace in the integration tests.
type target struct {
	netns netns.NsHandle
	// ipv6Path is the file whose presence means the kernel runs IPv6; empty
	// is the real /proc/net/if_inet6.
	ipv6Path string
}

func (t target) nftDialer() nft.Dialer {
	if t.netns.IsOpen() {
		return nft.Dialer{NetNS: int(t.netns)}
	}
	return nft.Dialer{}
}

func (t target) ipv6File() string {
	if t.ipv6Path == "" {
		return probe.DefaultIPv6Path
	}
	return t.ipv6Path
}

// wire builds the real components. Opening the rtnetlink socket is the only
// system call; nothing in the kernel changes.
func wire(opts netengine.Options, log *slog.Logger, at target) (*components, error) {
	nftBackend := nft.NewBackend(at.nftDialer())
	runner := iptables.ExecRunner{}
	bins := iptables.ResolveBinaries(opts.IptablesRestore, opts.Ip6tablesRestore)
	iptBackend := iptables.NewBackend(runner, bins, log)
	handle, err := route.OpenNetlink(at.netns)
	if err != nil {
		return nil, err
	}
	kernelIPv6 := func() bool { return probe.HasIPv6(at.ipv6File()) }
	guardTables := orderGuardTables(opts.Backend,
		filter.NewNftTable(nftBackend, netengine.GuardTableName, plan.ChainGuardOutput),
		filter.NewIptablesTable(iptBackend, netengine.GuardTableName, iptables.OwnerGuard, kernelIPv6()))
	return &components{
		prober: probe.New(probe.Config{
			Nft: nftBackend, Runner: runner, Binaries: bins, Log: log, PID: os.Getpid(), IPv6Path: at.ipv6File(),
		}),
		router: route.NewPolicyRouter(handle),
		guard:  guard.NewKeeper(log, guardTables...),
		proxyTable: func(kind netengine.BackendKind, ipv6 bool) filter.Table {
			if kind == netengine.BackendIptables {
				return filter.NewIptablesTable(iptBackend, netengine.ProxyTableName, iptables.OwnerProxy, ipv6)
			}
			return filter.NewNftTable(nftBackend, netengine.ProxyTableName, "")
		},
		kernelIPv6: kernelIPv6,
	}, nil
}

// orderGuardTables keeps only the forced backend, or prefers nftables, whose
// sets update atomically, over iptables.
func orderGuardTables(forced netengine.BackendKind, nftTable, iptTable filter.Table) []filter.Table {
	switch forced {
	case netengine.BackendNftables:
		return []filter.Table{nftTable}
	case netengine.BackendIptables:
		return []filter.Table{iptTable}
	}
	return []filter.Table{nftTable, iptTable}
}
