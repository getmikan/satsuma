package actor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/core"
)

// init loads what the loop needs and raises the guard computed from the
// settings (early-guard raised the persisted one before Zygote).
func (a *Actor) init(ctx context.Context) {
	version, err := a.opts.Packages.Version()
	if err != nil {
		a.logger.Warn("cannot stat the package list", "error", err)
	}
	a.reloadPackages(version)
	a.reloadProfiles()
	a.applyGuard(ctx)
}

func (a *Actor) autostart(ctx context.Context) {
	err := a.startProxy(ctx)
	switch {
	case err == nil:
	case errors.Is(err, core.ErrNoUpstreamDNS):
		a.logger.Info("autostart waits for a network with DNS")
		a.st.pendingAutostart = true
	default:
		a.logger.Error("autostart failed", "error", err)
	}
}

// startProxy is proxy.start: a manual start resets the restart budget.
func (a *Actor) startProxy(ctx context.Context) error {
	switch a.st.state {
	case apiv1.StateRunning, apiv1.StateStarting:
		return nil
	case apiv1.StateRestarting:
		return errBusy()
	}
	a.st.wantRunning = true
	a.st.pendingAutostart = false
	a.st.failures = 0
	a.st.citrus.Restarts = 0
	if reason, pause := a.pauseReason(); pause {
		a.setState(apiv1.StatePaused, reason)
		return nil
	}
	return a.bringUp(ctx, apiv1.StateStarting)
}

// stopProxy is proxy.stop: the proxy goes away, the guard stays.
func (a *Actor) stopProxy(ctx context.Context) error {
	a.st.wantRunning = false
	a.st.pendingAutostart = false
	a.cancelRestart()
	if a.st.instance != nil || a.st.applied != nil {
		a.setState(apiv1.StateStopping, "")
		a.tearDown(ctx)
	}
	a.setState(apiv1.StateStopped, "")
	return nil
}

// restartProxy is proxy.restart: a fresh core and freshly applied rules.
func (a *Actor) restartProxy(ctx context.Context) error {
	if a.st.state == apiv1.StateRestarting {
		return errBusy()
	}
	return a.startOver(ctx)
}

// restartCore runs the core binary now on disk after a core update was
// rolled back: a running, restarting or failed-safe proxy starts over; a
// stopped or paused one runs it at its next start.
func (a *Actor) restartCore(ctx context.Context) error {
	if a.st.state == apiv1.StateStopped || a.st.state == apiv1.StatePaused {
		return nil
	}
	return a.startOver(ctx)
}

// startOver removes the core and the proxy rules, if any, and starts both
// afresh with a new restart budget.
func (a *Actor) startOver(ctx context.Context) error {
	a.cancelRestart()
	if a.st.instance != nil || a.st.applied != nil {
		a.setState(apiv1.StateStopping, "")
		a.tearDown(ctx)
	}
	a.setState(apiv1.StateStopped, "")
	return a.startProxy(ctx)
}

// bringUp renders the plan, keeps the listener ports local, starts the core
// and applies the rules. A core that crashes or never becomes ready enters
// the restart path; failures that a restart cannot fix stop the proxy with
// the reason.
func (a *Actor) bringUp(ctx context.Context, state apiv1.DaemonState) error {
	plan, err := a.plan(ctx)
	if err != nil {
		return a.abortStart(ctx, state, err)
	}
	reason := ""
	if state == apiv1.StateRestarting {
		reason = a.st.reason
	}
	a.setState(state, reason)
	if err := a.opts.Citrus.WriteRuntime(plan.runtime); err != nil {
		return a.abortStart(ctx, state, err)
	}
	// The core binds its listeners on :: as it starts, up to 15 s before the
	// full proxy table exists; its INPUT filter goes first, so no host on the
	// Wi-Fi or a hotspot reaches them meanwhile (SAT-010). A failed start
	// removes it with the rest of the proxy.
	if err := a.opts.Engine.PrepareProxy(ctx, plan.desired); err != nil {
		return a.abortStart(ctx, state, err)
	}
	inst, err := a.opts.Citrus.Start(ctx)
	if err != nil {
		return a.coreStartFailed(ctx, state, err)
	}
	a.coreReady(inst)
	if err := a.opts.Engine.ApplyProxy(ctx, plan.desired); err != nil {
		return a.abortStart(ctx, state, err)
	}
	a.st.applied = &plan
	a.st.proxyDirty = false
	a.applyGuard(ctx)
	a.setState(apiv1.StateRunning, "")
	return nil
}

// abortStart handles a start that failed before the core ran: a manual start
// stops the proxy with the reason, a restart attempt counts as failed.
func (a *Actor) abortStart(ctx context.Context, state apiv1.DaemonState, err error) error {
	if state != apiv1.StateRestarting {
		a.failStart(ctx, err)
		return err
	}
	a.logger.Error("restart attempt failed", "error", err)
	a.stopCore(ctx)
	a.scheduleRestart(ctx, err.Error())
	return nil
}

// coreStartFailed sends a crashed or hung core down the restart path; a
// binary that cannot run at all stops a manual start.
func (a *Actor) coreStartFailed(ctx context.Context, state apiv1.DaemonState, err error) error {
	var spawn *core.SpawnError
	if errors.As(err, &spawn) && state != apiv1.StateRestarting {
		a.failStart(ctx, err)
		return err
	}
	a.logger.Error("citrus did not start", "error", err)
	a.st.citrus.LastExit = startFailure(err)
	a.scheduleRestart(ctx, a.st.citrus.LastExit)
	return nil
}

func startFailure(err error) string {
	var exited *core.ExitedError
	if errors.As(err, &exited) {
		return exited.Exit.Status
	}
	return err.Error()
}

func (a *Actor) coreReady(inst Instance) {
	a.st.instance = inst
	a.st.readySince = a.opts.Clock.Now()
	version := inst.Version()
	a.st.citrus.Running, a.st.citrus.Ready = true, true
	a.st.citrus.PID = inst.PID()
	a.st.citrus.Version, a.st.citrus.Core = version.Version, version.Core
}

// failStart undoes a partial start and leaves the proxy stopped with the
// reason.
func (a *Actor) failStart(ctx context.Context, err error) {
	a.logger.Error("cannot start the proxy", "error", err)
	a.tearDown(ctx)
	a.st.wantRunning = false
	a.setState(apiv1.StateStopped, err.Error())
}

// tearDown stops the core and removes the proxy rules (fail-open for
// ordinary apps).
func (a *Actor) tearDown(ctx context.Context) {
	a.stopCore(ctx)
	a.removeProxy(ctx)
}

// removeProxy takes the proxy rules out of the kernel. A failure is retried
// on every poll: rules left behind would send ordinary apps to a core that
// is not running.
func (a *Actor) removeProxy(ctx context.Context) {
	a.st.applied = nil
	if err := a.opts.Engine.TeardownProxy(ctx); err != nil {
		a.failedAgain(&a.st.proxyDirty, slog.LevelError, "cannot remove the proxy rules; every poll retries it", err)
		return
	}
	a.st.proxyDirty = false
}

// stopCore takes the TUN device out of the guard before anything else, then
// stops the core and removes a device it left behind.
func (a *Actor) stopCore(ctx context.Context) {
	usedTun := a.st.applied != nil && a.st.applied.mode.UsesTun()
	a.st.citrus.Ready = false
	a.applyGuard(ctx)
	if err := a.opts.Citrus.Stop(ctx); err != nil {
		a.logger.Error("cannot stop citrus", "error", err)
	}
	a.forgetInstance()
	if usedTun {
		a.removeTunDevice()
	}
}

func (a *Actor) forgetInstance() {
	a.st.instance = nil
	a.st.citrus.Running, a.st.citrus.Ready, a.st.citrus.PID = false, false, 0
}

func (a *Actor) removeTunDevice() {
	if err := a.opts.Citrus.RemoveTunDevice(); err != nil {
		a.logger.Error("cannot remove the tun device", "error", err)
	}
}

// pauseReason reports whether automation keeps the proxy paused: the user
// asked for it on trusted Wi-Fi and the device is on one.
func (a *Actor) pauseReason() (string, bool) {
	if !a.st.settings.Automation.PauseOnTrustedWifi {
		return "", false
	}
	if _, trusted := trustedHomeIface(a.st.network, a.st.settings.TrustedWifi); !trusted {
		return "", false
	}
	return fmt.Sprintf("paused on trusted Wi-Fi %q", a.st.network.Wifi.SSID), true
}

// applyAutomation pauses a running proxy on trusted Wi-Fi and resumes a
// paused one when the device leaves it. Failsafe is left to the user.
func (a *Actor) applyAutomation(ctx context.Context) {
	if !a.st.wantRunning {
		return
	}
	reason, pause := a.pauseReason()
	switch {
	case pause && (a.st.state == apiv1.StateRunning || a.st.state == apiv1.StateRestarting):
		a.cancelRestart()
		a.tearDown(ctx)
		a.setState(apiv1.StatePaused, reason)
	case !pause && a.st.state == apiv1.StatePaused:
		a.st.failures = 0
		if err := a.bringUp(ctx, apiv1.StateStarting); err != nil {
			a.logger.Error("cannot resume the proxy", "error", err)
		}
	}
}
