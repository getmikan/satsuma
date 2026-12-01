package actor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// plan renders the proxy for the current settings, profile, packages and
// network.
func (a *Actor) plan(ctx context.Context) (proxyPlan, error) {
	settings := a.st.settings
	if settings.ActiveProfileID == "" {
		return proxyPlan{}, errInvalidState("no active profile")
	}
	info, plain, err := a.activeProfile(ctx, settings.ActiveProfileID)
	if err != nil {
		return proxyPlan{}, err
	}
	mode, err := netengine.EffectiveMode(engineMode(settings.Mode), a.opts.Capabilities, a.opts.Backend)
	if err != nil {
		return proxyPlan{}, err
	}
	input := a.runtimeInput(plain, settings, mode, a.st.network)
	runtime, err := core.GenerateRuntime(input)
	if err != nil {
		return proxyPlan{}, fmt.Errorf("render the runtime config: %w", err)
	}
	return proxyPlan{
		mode:      mode,
		runtime:   runtime,
		desired:   buildDesired(mode, input.Scope, a.st.network, settings, a.opts.Capabilities),
		profile:   apiv1.ProfileRef{ID: info.ID, Name: info.Name},
		upstreams: fmt.Sprint(input.UpstreamDNS, input.Gateway),
	}, nil
}

// runtimeInput is the generator input for a profile under settings; it
// reads only immutable options and published state, so validation can use it
// outside the loop.
func (a *Actor) runtimeInput(plain []byte, settings apiv1.Settings, mode netengine.Mode, snap apiv1.NetworkSnapshot) core.RuntimeInput {
	servers, gateway := upstreamDNS(snap)
	return core.RuntimeInput{
		Profile:          plain,
		Settings:         settings,
		Mode:             mode,
		Scope:            computeScope(settings.Split, a.currentPackages()),
		HotspotCIDRs:     hotspotOf(snap, settings.Hotspot.Policy).CIDRs,
		UpstreamDNS:      servers,
		Gateway:          gateway,
		KernelIPv6:       a.opts.Capabilities.IPv6,
		ControllerSocket: a.opts.ControllerSocket,
	}
}

// activeProfile returns the decrypted content of the profile, decrypting
// again only when its content changed.
func (a *Actor) activeProfile(ctx context.Context, id string) (apiv1.ProfileInfo, []byte, error) {
	info, content, err := a.opts.Profiles.Get(id)
	if errors.Is(err, config.ErrProfileNotFound) {
		return apiv1.ProfileInfo{}, nil, errInvalidState(fmt.Sprintf("the active profile %q does not exist", id))
	}
	if err != nil {
		return apiv1.ProfileInfo{}, nil, err
	}
	if a.st.profileCache.sha256 == info.SHA256 && a.st.profileCache.plain != nil {
		return info, a.st.profileCache.plain, nil
	}
	plain, err := a.opts.Tool.Decrypt(ctx, content)
	if err != nil {
		return apiv1.ProfileInfo{}, nil, err
	}
	a.st.profileCache = decrypted{sha256: info.SHA256, plain: plain}
	return info, plain, nil
}

// reconcile brings a running proxy to the current plan without restarting
// the daemon: a reload when only the config changed, a core restart when the
// TUN device comes or goes, the engine's dynamic update when only the network
// moved. A paused or stopped proxy only re-evaluates automation.
func (a *Actor) reconcile(ctx context.Context) error {
	if a.st.state != apiv1.StateRunning || a.st.applied == nil {
		a.applyAutomation(ctx)
		return nil
	}
	next, err := a.plan(ctx)
	if err != nil {
		return err
	}
	previous := *a.st.applied
	if next.mode.UsesTun() != previous.mode.UsesTun() {
		return a.switchCore(ctx)
	}
	if err := a.reloadIfChanged(ctx, previous, next); err != nil {
		return err
	}
	if err := a.applyEngine(ctx, previous.desired, next.desired); err != nil {
		// The engine kept the old rules: they stay the record, and every poll
		// applies the new ones again until that succeeds.
		a.failedAgain(&a.st.proxyDirty, slog.LevelError, "cannot update the proxy rules; every poll retries them", err)
		next.desired = previous.desired
	} else {
		a.st.proxyDirty = false
	}
	a.st.applied = &next
	if next.mode != previous.mode {
		a.closeConnections(ctx)
	}
	a.applyGuard(ctx)
	a.setState(apiv1.StateRunning, "")
	a.applyAutomation(ctx)
	return nil
}

// reloadIfChanged writes and hot-reloads a changed runtime config. On a
// rejected reload the previous file is restored, so a later core restart
// does not pick up a config the core refused.
func (a *Actor) reloadIfChanged(ctx context.Context, previous, next proxyPlan) error {
	if bytes.Equal(previous.runtime, next.runtime) {
		return nil
	}
	if err := a.opts.Citrus.WriteRuntime(next.runtime); err != nil {
		return err
	}
	if err := a.opts.Citrus.Reload(ctx); err != nil {
		return errors.Join(err, a.opts.Citrus.WriteRuntime(previous.runtime))
	}
	if previous.upstreams != next.upstreams {
		a.flushDNS(ctx)
	}
	return nil
}

// applyEngine updates the rules: in place when only the network part
// changed, atomically replaced otherwise. After a failed apply nothing is
// assumed about the kernel, and the rules are replaced in full.
func (a *Actor) applyEngine(ctx context.Context, previous, next netengine.DesiredState) error {
	if a.st.proxyDirty {
		return a.opts.Engine.ApplyProxy(ctx, next)
	}
	if reflect.DeepEqual(previous, next) {
		return nil
	}
	staticPrev, staticNext := previous, next
	staticPrev.LocalAddrs, staticPrev.Hotspot = nil, netengine.Hotspot{}
	staticNext.LocalAddrs, staticNext.Hotspot = nil, netengine.Hotspot{}
	if reflect.DeepEqual(staticPrev, staticNext) {
		return a.opts.Engine.UpdateProxyDynamic(ctx, dynamicOf(next))
	}
	return a.opts.Engine.ApplyProxy(ctx, next)
}

// switchCore restarts the core for a mode that adds or removes the TUN
// device; the rules follow once the new core is ready.
func (a *Actor) switchCore(ctx context.Context) error {
	a.stopCore(ctx)
	a.st.failures = 0
	if err := a.bringUp(ctx, apiv1.StateStarting); err != nil {
		return err
	}
	if a.st.state == apiv1.StateRunning {
		a.closeConnections(ctx)
	}
	return nil
}

func (a *Actor) closeConnections(ctx context.Context) {
	if err := a.opts.Controller.CloseConnections(ctx); err != nil {
		a.logger.Warn("cannot close the connections of citrus", "error", err)
	}
}

func (a *Actor) flushDNS(ctx context.Context) {
	if err := a.opts.Controller.FlushDNS(ctx); err != nil {
		a.logger.Warn("cannot flush the dns cache of citrus", "error", err)
	}
}

// defaultIfaceChanged reports a move of the default route to another
// interface; connections of the old one are dead weight.
func defaultIfaceChanged(previous, next apiv1.NetworkSnapshot) bool {
	return summarize(previous, nil).DefaultIface != summarize(next, nil).DefaultIface
}

// hasUpstreams reports whether the snapshot gives the core something to
// resolve "system" with.
func hasUpstreams(snap apiv1.NetworkSnapshot) bool {
	servers, gateway := upstreamDNS(snap)
	return len(servers) > 0 || gateway.IsValid()
}
