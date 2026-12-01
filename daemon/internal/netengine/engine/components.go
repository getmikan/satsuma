package engine

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// prober tests the kernel capabilities.
type prober interface {
	Probe(ctx context.Context) (netengine.Capabilities, error)
}

// policyRouter keeps rules 7998-8003 and tables 2024/2025 in the kernel.
type policyRouter interface {
	Apply(ctx context.Context, rules []plan.IPRule, routes []plan.LocalRoute) error
	Intact(ctx context.Context, rules []plan.IPRule, routes []plan.LocalRoute) (bool, error)
	Teardown(ctx context.Context) error
	Residue() ([]string, error)
	Describe() (string, error)
}

// guardKeeper keeps satsuma_guard in the kernel.
type guardKeeper interface {
	Apply(ctx context.Context, g netengine.GuardState) error
	Reassert(ctx context.Context) (bool, error)
	Teardown(ctx context.Context) error
	Counters(ctx context.Context) (netengine.GuardCounters, error)
	Describe(ctx context.Context) (string, error)
}

// components are what the engine is built from: New wires the real ones on
// first use, tests pass fakes.
type components struct {
	prober prober
	router policyRouter
	guard  guardKeeper
	// proxyTable returns satsuma_proxy on a backend; ipv6 makes the iptables
	// flavour cover ip6tables too.
	proxyTable func(kind netengine.BackendKind, ipv6 bool) filter.Table
	// kernelIPv6 reports whether the kernel runs IPv6, for the paths that
	// must not wait for a probe.
	kernelIPv6 func() bool
}
