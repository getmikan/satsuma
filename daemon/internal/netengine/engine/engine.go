// Package engine composes the network engine: the planner, the nftables and
// iptables-restore backends, policy routing, the Anti-Leak guard and the
// runtime probe. New is the only entry point the daemon needs.
package engine

import (
	"log/slog"

	"github.com/vishvananda/netns"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

// Engine implements netengine.Engine. Its methods must be called from one
// goroutine at a time (the daemon actor or a one-shot CLI command); it holds
// no lock, so no lock is ever held across kernel I/O.
type Engine struct {
	opts netengine.Options
	log  *slog.Logger
	at   target
	// comps is built on first use, so New never touches the kernel.
	comps *components

	probed  bool
	caps    netengine.Capabilities
	backend netengine.BackendKind

	// applied is the proxy state last applied, in full or only its listener
	// filter; nil when no proxy table is up.
	applied *appliedProxy
}

// appliedProxy is a desired state and the plan that implemented it.
type appliedProxy struct {
	desired netengine.DesiredState
	plan    plan.NetworkPlan
	// listenersOnly: PrepareProxy put only the listener filter in place; the
	// core is starting and ApplyProxy will complete the table.
	listenersOnly bool
}

// planFor plans the whole proxy, or only its listener filter while the core
// is starting.
func (e *Engine) planFor(s netengine.DesiredState, listenersOnly bool) (plan.NetworkPlan, error) {
	if listenersOnly {
		return plan.ProxyListeners(s, e.caps, e.backend)
	}
	return plan.Proxy(s, e.caps, e.backend)
}

var _ netengine.Engine = (*Engine)(nil)

// New returns an engine that has not touched the kernel yet: the backend is
// chosen by Probe, or lazily by the first call that needs it.
func New(opts netengine.Options) (netengine.Engine, error) {
	return newEngine(opts, target{netns: netns.None()}), nil
}

func newEngine(opts netengine.Options, at target) *Engine {
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}
	return &Engine{opts: opts, log: log, at: at}
}

func (e *Engine) components() (*components, error) {
	if e.comps != nil {
		return e.comps, nil
	}
	comps, err := wire(e.opts, e.log, e.at)
	if err != nil {
		return nil, err
	}
	e.comps = comps
	return comps, nil
}
