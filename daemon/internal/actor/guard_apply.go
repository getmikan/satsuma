package actor

import (
	"context"
	"log/slog"
	"reflect"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// iptablesReassertEvery spaces out the poll's check of the kernel's rules on
// the iptables backend, where one check runs up to four iptables-save; with
// nftables it runs on every poll. Network events always check.
const iptablesReassertEvery = 3

// applyGuard recomputes the Anti-Leak Lock and applies it unless the kernel
// already has exactly this state. It runs on every input change (settings,
// packages, network, the TUN device) and on every poll, so a failed apply is
// retried until it goes through; only a successful one is recorded.
func (a *Actor) applyGuard(ctx context.Context) {
	if a.currentPackages() == nil && len(a.st.settings.Guard.Locked) > 0 {
		// Without the package list no locked app resolves: applying now would
		// unlock every app early-guard locked at boot. Keep the kernel's guard.
		if !a.st.guardHeld {
			a.logger.Warn("the package list is not loaded; the guard stays as it is")
			a.st.guardHeld = true
		}
		return
	}
	a.st.guardHeld = false
	state, locked := computeGuard(guardInputs{
		settings:  a.st.settings,
		packages:  a.currentPackages(),
		network:   a.st.network,
		tunActive: a.st.tunActive(),
	})
	if !a.st.guardDirty && a.st.guardApplied != nil && reflect.DeepEqual(*a.st.guardApplied, state) {
		a.st.guardLocked = locked
		a.publishStatus(true)
		return
	}
	if err := a.opts.Engine.ApplyGuardOnly(ctx, state); err != nil {
		a.failedAgain(&a.st.guardDirty, slog.LevelError, "cannot apply the guard; every poll retries it", err)
		return
	}
	a.st.guardDirty = false
	a.st.guardLocked = locked
	a.st.guardApplied = &state
	a.st.guardActive = state.Enabled
	a.st.guardUpdated = a.opts.Clock.Now().UTC()
	a.persistGuard(state)
	a.opts.Bus.Publish(apiv1.EventGuardChanged, a.renderGuard())
	a.publishStatus(true)
}

// failedAgain records a failure of a step the poll retries: the first one of
// a streak is logged at level, the repeats at debug, so a lasting failure
// does not flood the log.
func (a *Actor) failedAgain(streak *bool, level slog.Level, msg string, err error) {
	if *streak {
		a.logger.Debug(msg, "error", err)
		return
	}
	*streak = true
	a.logger.Log(context.Background(), level, msg, "error", err)
}

// persistGuard saves what early-guard raises at the next boot: the uid sets
// and the enabled flag, never the interfaces of this boot.
func (a *Actor) persistGuard(state netengine.GuardState) {
	persisted := netengine.GuardState{Enabled: state.Enabled, LockedUIDs: state.LockedUIDs, HomeOKUIDs: state.HomeOKUIDs}
	if a.st.guardPersisted != nil && reflect.DeepEqual(*a.st.guardPersisted, persisted) {
		return
	}
	if err := a.opts.GuardStore.Save(persisted); err != nil {
		a.logger.Error("cannot save the guard state for early-guard", "error", err)
		return
	}
	a.st.guardPersisted = &persisted
}

// poll keeps the kernel in line with what the daemon applied: rules removed
// underneath it are put back, failed applies are retried, and the guard
// counters are read.
func (a *Actor) poll(ctx context.Context) {
	a.st.polls++
	if a.opts.Backend != netengine.BackendIptables || a.st.polls%iptablesReassertEvery == 0 {
		a.reassert(ctx)
	}
	a.applyGuard(ctx)
	a.retryProxy(ctx)
	a.refreshCounters(ctx)
}

// reassert has the engine check its tables, chains, jumps, rules and routes
// and put back what is missing, e.g. after netd flushed its built-in chains
// or another root tool removed a table.
func (a *Actor) reassert(ctx context.Context) {
	restored, err := a.opts.Engine.Reassert(ctx)
	if err != nil {
		a.failedAgain(&a.st.reassertFailing, slog.LevelWarn, "cannot check or put back the rules in the kernel", err)
		return
	}
	a.st.reassertFailing = false
	if restored {
		a.logger.Warn("rules of Satsuma were missing from the kernel and have been put back")
	}
}

// retryProxy applies again the proxy rules a failed apply left out of date,
// or removes again those a failed teardown left behind.
func (a *Actor) retryProxy(ctx context.Context) {
	if !a.st.proxyDirty {
		return
	}
	a.transition(func() {
		switch {
		case a.st.applied == nil:
			a.removeProxy(ctx)
		case a.st.state == apiv1.StateRunning:
			if err := a.reconcile(ctx); err != nil {
				a.logger.Debug("the proxy rules are still not applied", "error", err)
			}
		}
	})
}

// refreshCounters reads the reject counters for guard.status.
func (a *Actor) refreshCounters(ctx context.Context) {
	if !a.st.guardActive {
		return
	}
	counters, err := a.opts.Engine.GuardCounters(ctx)
	if err != nil {
		a.logger.Warn("cannot read the guard counters", "error", err)
		return
	}
	a.st.counters = counters
	a.st.guardUpdated = a.opts.Clock.Now().UTC()
	a.publishStatus(false)
}

func (a *Actor) currentPackages() Packages {
	return a.packages.Load().Packages
}

// checkPackages reloads the installed packages when the package list or the
// set of users changed. The locked apps are resolved again on every poll
// either way: applyGuard only touches the kernel when the result differs.
func (a *Actor) checkPackages(ctx context.Context) {
	if !a.packagesChanged() {
		a.applyGuard(ctx)
		return
	}
	a.transition(func() {
		a.applyGuard(ctx)
		if err := a.reconcile(ctx); err != nil {
			a.logger.Warn("cannot follow the package change", "error", err)
		}
	})
}

func (a *Actor) packagesChanged() bool {
	version, err := a.opts.Packages.Version()
	if err != nil {
		a.logger.Warn("cannot stat the package list", "error", err)
		return false
	}
	return version != a.st.packagesSeen && a.reloadPackages(version)
}

// reloadPackages loads the package list; the previous one stays on failure.
func (a *Actor) reloadPackages(version string) bool {
	packages, err := a.opts.Packages.Load()
	if err != nil {
		a.logger.Error("cannot load the installed packages", "error", err)
		return false
	}
	a.st.packagesSeen = version
	a.packages.Store(&packagesView{Packages: packages})
	return true
}
