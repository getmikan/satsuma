package actor

import (
	"context"
	"fmt"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// onCitrusExit handles a core that exited on its own. The TUN device leaves
// the guard first, at once: locked apps must not keep a path through a
// device nobody serves. The proxy rules stay while the core is restarted.
func (a *Actor) onCitrusExit(ctx context.Context) {
	exit := a.st.instance.Exit()
	uptime := exit.At.Sub(a.st.readySince)
	a.logger.Error("citrus exited", "status", exit.Status, "uptime", uptime)
	a.stopCore(ctx)
	a.st.citrus.LastExit = exit.Status
	if uptime >= stableRun {
		a.st.failures = 0
	}
	a.scheduleRestart(ctx, exit.Status)
}

// scheduleRestart arms the next restart attempt, or gives up after the last
// one: the proxy rules are removed so ordinary apps get their network back,
// and the guard stays.
func (a *Actor) scheduleRestart(ctx context.Context, lastExit string) {
	if a.st.failures >= len(restartDelays) {
		a.enterFailsafe(ctx, lastExit)
		return
	}
	delay := restartDelays[a.st.failures]
	a.st.failures++
	a.cancelRestart()
	a.st.restartTimer = a.opts.Clock.NewTimer(delay)
	a.setState(apiv1.StateRestarting, fmt.Sprintf("citrus exited (%s), restart %d of %d in %s",
		lastExit, a.st.failures, len(restartDelays), delay))
}

func (a *Actor) onRestartTimer(ctx context.Context) {
	a.st.restartTimer = nil
	a.st.citrus.Restarts++
	if err := a.bringUp(ctx, apiv1.StateRestarting); err != nil {
		a.logger.Error("restart failed", "error", err)
	}
}

func (a *Actor) enterFailsafe(ctx context.Context, lastExit string) {
	a.cancelRestart()
	a.removeProxy(ctx)
	a.setState(apiv1.StateFailsafe, fmt.Sprintf("citrus exited %d times: %s", len(restartDelays), lastExit))
}

func (a *Actor) cancelRestart() {
	if a.st.restartTimer != nil {
		a.st.restartTimer.Stop()
		a.st.restartTimer = nil
	}
}
