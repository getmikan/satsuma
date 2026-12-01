package actor

import (
	"reflect"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// proxyPlan is a fully rendered proxy: what Citrus runs and what the engine
// applies.
type proxyPlan struct {
	mode    netengine.Mode
	runtime []byte
	desired netengine.DesiredState
	profile apiv1.ProfileRef
	// upstreams identifies the DNS servers the config resolves "system"
	// with; a change flushes the core's DNS cache.
	upstreams string
}

// decrypted caches the plaintext of the active profile by content hash, so a
// network change does not run the decryptor again.
type decrypted struct {
	sha256 string
	plain  []byte
}

// loopState is owned by the Run goroutine.
type loopState struct {
	settings   apiv1.Settings
	state      apiv1.DaemonState
	stateSince time.Time
	reason     string

	// wantRunning is the user's intent: proxy.start until proxy.stop.
	wantRunning bool
	// pendingAutostart retries the boot-time start once the network has DNS.
	pendingAutostart bool

	// ageKeyConfigured mirrors the AgeKeyStore: read at construction and
	// after every secrets.set_age_key, the daemon being its only writer.
	ageKeyConfigured bool

	instance     Instance
	citrus       apiv1.CitrusInfo
	readySince   time.Time
	failures     int
	restartTimer Timer
	applied      *proxyPlan
	profileCache decrypted

	network        apiv1.NetworkSnapshot
	packagesSeen   string
	guardApplied   *netengine.GuardState
	guardPersisted *netengine.GuardState
	guardLocked    []apiv1.LockedAppStatus
	guardActive    bool
	guardUpdated   time.Time
	counters       netengine.GuardCounters

	// guardDirty: the last guard apply failed, and the kernel may hold part
	// of it (iptables applies IPv4 and IPv6 one after the other); every poll
	// applies the guard again until one succeeds.
	guardDirty bool
	// guardHeld: the package list is not loaded, so the guard stays as
	// early-guard raised it.
	guardHeld bool
	// proxyDirty: the last apply or removal of the proxy rules failed; every
	// poll tries again.
	proxyDirty bool
	// reassertFailing: the last check of the kernel's rules failed.
	reassertFailing bool
	// polls counts the polls, for the checks that run every few of them.
	polls int
}

func newLoopState(opts Options) loopState {
	now := opts.Clock.Now().UTC()
	return loopState{
		settings:   opts.Settings,
		state:      apiv1.StateStopped,
		stateSince: now,
		citrus:     apiv1.CitrusInfo{ControllerAddr: apiv1.CitrusControllerAddr},
		network:    opts.Network.Snapshot(),
	}
}

// tunActive reports whether the TUN device carries traffic right now: the
// core is ready in a mode that uses it.
func (s *loopState) tunActive() bool {
	return s.instance != nil && s.citrus.Ready && s.applied != nil && s.applied.mode.UsesTun()
}

// setState moves the state machine and publishes the status.
func (a *Actor) setState(state apiv1.DaemonState, reason string) {
	if a.st.state != state {
		a.st.state = state
		a.st.stateSince = a.opts.Clock.Now().UTC()
	}
	a.st.reason = reason
	a.publishStatus(true)
}

// publishStatus renders the status; announce sends status.changed when
// anything but the guard counters changed.
func (a *Actor) publishStatus(announce bool) {
	status := a.renderStatus()
	previous := a.status.Swap(&status)
	if !announce || previous == nil {
		return
	}
	old, next := *previous, status
	old.Guard.BlockedPackets, old.Guard.BlockedBytes, old.Guard.UpdatedAt = 0, 0, time.Time{}
	next.Guard.BlockedPackets, next.Guard.BlockedBytes, next.Guard.UpdatedAt = 0, 0, time.Time{}
	if !reflect.DeepEqual(old, next) {
		a.opts.Bus.Publish(apiv1.EventStatusChanged, status)
	}
}

// announceStatus publishes the status and sends status.changed whether or
// not anything changed, for actions the client waits to see confirmed.
func (a *Actor) announceStatus() {
	status := a.renderStatus()
	a.status.Store(&status)
	a.opts.Bus.Publish(apiv1.EventStatusChanged, status)
}

func (a *Actor) renderStatus() apiv1.DaemonStatus {
	s := &a.st
	status := apiv1.DaemonStatus{
		State:      s.state,
		StateSince: s.stateSince,
		Mode:       s.settings.Mode,
		Reason:     s.reason,
		Daemon:     a.opts.Daemon,
		Citrus:     s.citrus,
		Engine:     apiv1.EngineInfo{Backend: apiv1.NetBackend(a.opts.Backend.String()), Capabilities: contractCaps(a.opts.Capabilities)},
		Guard:      a.renderGuard(),
		Network:    summarize(s.network, s.settings.TrustedWifi),
	}
	status.Daemon.AgeKeyConfigured = s.ageKeyConfigured
	if s.state == apiv1.StateRunning && s.applied != nil {
		mode := contractMode(s.applied.mode)
		status.EffectiveMode = &mode
		profile := s.applied.profile
		status.ActiveProfile = &profile
	} else if ref, ok := a.activeProfileRef(); ok {
		status.ActiveProfile = &ref
	}
	return status
}

func (a *Actor) renderGuard() apiv1.GuardStatus {
	s := &a.st
	guard := apiv1.GuardStatus{
		Enabled:         s.settings.Guard.Enabled,
		Active:          s.guardActive,
		Locked:          apiv1.List[apiv1.LockedAppStatus](s.guardLocked),
		ActiveTunIfaces: apiv1.List[string]{},
		BlockedPackets:  int64(s.counters.Packets),
		BlockedBytes:    int64(s.counters.Bytes),
		UpdatedAt:       s.guardUpdated,
	}
	if s.guardApplied != nil {
		guard.TrustedHomeActive = len(s.guardApplied.TrustedHomeIfaces) > 0
		guard.ActiveTunIfaces = append(guard.ActiveTunIfaces, s.guardApplied.ActiveTunIfaces...)
	}
	return guard
}

// activeProfileRef names the active profile from the published list.
func (a *Actor) activeProfileRef() (apiv1.ProfileRef, bool) {
	id := a.st.settings.ActiveProfileID
	if id == "" {
		return apiv1.ProfileRef{}, false
	}
	for _, p := range a.profiles.Load().Profiles {
		if p.ID == id {
			return apiv1.ProfileRef{ID: p.ID, Name: p.Name}, true
		}
	}
	return apiv1.ProfileRef{}, false
}

func (a *Actor) publishSettings() {
	settings := a.st.settings
	a.settings.Store(&settings)
}

func contractCaps(c netengine.Capabilities) apiv1.Capabilities {
	return apiv1.Capabilities{
		Nftables: c.Nftables, NftTProxy: c.NftTProxy, NftSocket: c.NftSocket,
		IptablesRestore: c.IptablesRestore, Ip6tablesRestore: c.Ip6tablesRestore, XtTProxy: c.XtTProxy,
		IPv6: c.IPv6, TunDevice: c.TunDevice, KernelRelease: c.KernelRelease,
	}
}
