package actor

import (
	"context"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// onNetwork follows a network change: the guard's trusted home interface,
// automation, a pending autostart, and the running proxy (local addresses,
// hotspot, upstream DNS, the DoT reject, stale connections). A network event
// may come with netd restarting, so the rules in the kernel are checked
// first.
func (a *Actor) onNetwork(ctx context.Context, snap apiv1.NetworkSnapshot) {
	previous := a.st.network
	a.st.network = snap
	a.opts.Bus.Publish(apiv1.EventNetworkChanged, snap)
	a.reassert(ctx)
	a.applyGuard(ctx)
	if a.st.pendingAutostart && hasUpstreams(snap) {
		a.st.pendingAutostart = false
		a.autostart(ctx)
		return
	}
	if err := a.reconcile(ctx); err != nil {
		a.logger.Warn("cannot follow the network change", "error", err)
	}
	if a.st.state == apiv1.StateRunning && defaultIfaceChanged(previous, snap) {
		// Answers and connections of the old network (captive portals, its
		// local names, dead routes) must not outlive it.
		a.flushDNS(ctx)
		a.closeConnections(ctx)
	}
	a.publishStatus(true)
}
