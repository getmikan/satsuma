package actor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/actor/bus"
	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const testProfile = "proxies:\n  - {name: de-1, type: trojan, server: de.example.com, port: 443, password: x}\nrules:\n  - MATCH,de-1\n"

var fullCaps = netengine.Capabilities{Nftables: true, NftTProxy: true, NftSocket: true, IPv6: true, TunDevice: true}

func homeSnapshot(ssid, bssid string) apiv1.NetworkSnapshot {
	return apiv1.NetworkSnapshot{
		TakenAt:   time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		DefaultV4: &apiv1.DefaultRoute{Iface: "wlan0", Gateway: "192.168.1.1"},
		Wifi:      &apiv1.WifiInfo{Iface: "wlan0", SSID: ssid, BSSID: bssid, DefaultRoute: true},
		Interfaces: apiv1.List[apiv1.NetInterface]{
			{Name: "wlan0", Index: 30, Kind: apiv1.IfaceWifi, Up: true, MTU: 1500, Addrs: apiv1.List[string]{"192.168.1.23/24"}},
			{Name: "rmnet_data2", Index: 18, Kind: apiv1.IfaceCellular, Up: true, MTU: 1500, Addrs: apiv1.List[string]{"10.170.1.5/30"}},
		},
		Hotspot:    apiv1.HotspotInfo{Ifaces: apiv1.List[string]{}, CIDRs: apiv1.List[string]{}},
		DNSServers: apiv1.List[string]{"192.168.1.1"},
		PrivateDNS: apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOff},
	}
}

type fixture struct {
	t        *testing.T
	actor    *Actor
	log      *journal
	engine   *fakeEngine
	citrus   *fakeCitrus
	clock    *fakeClock
	network  *fakeNetwork
	packages *fakePackageSource
	guards   *fakeGuardStore
	ageKeys  *fakeAgeKeys
	bus      *bus.Bus
	cancel   context.CancelFunc
	done     chan struct{}
	// profileID is the active profile the store generated.
	profileID string
}

type fixtureOptions struct {
	settings func(*apiv1.Settings)
	caps     netengine.Capabilities
	backend  netengine.BackendKind
	validate apiv1.ValidationResult
	ageKey   bool
	noRun    bool
	// packagesPoll and countersPoll default to 20 ms and an hour.
	packagesPoll time.Duration
	countersPoll time.Duration
	// logTo receives the actor's log at debug level; discarded when nil.
	logTo io.Writer
}

func newFixture(t *testing.T, opts fixtureOptions) *fixture {
	t.Helper()
	dir := t.TempDir()
	log := &journal{}
	clock := &fakeClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	profiles := config.NewProfileStore(filepath.Join(dir), clock.Now, bytes.NewReader(bytes.Repeat([]byte{1}, 64)))
	created, err := profiles.Put("", "Home subscription", []byte(testProfile))
	if err != nil {
		t.Fatal(err)
	}
	settings := apiv1.DefaultSettings()
	settings.ActiveProfileID = created.ID
	settings.Guard.Locked = apiv1.List[apiv1.LockedApp]{{Package: "org.telegram.messenger", UserID: 0, AllowTrustedHome: true}}
	settings.TrustedWifi = apiv1.List[apiv1.TrustedWifi]{{SSID: "Home 5G", BSSID: "a4:2b:b0:01:02:03", Label: "Дом"}}
	if opts.settings != nil {
		opts.settings(&settings)
	}
	if opts.caps == (netengine.Capabilities{}) {
		opts.caps = fullCaps
	}
	if opts.backend == netengine.BackendNone {
		opts.backend = netengine.BackendNftables
	}
	if opts.validate == (apiv1.ValidationResult{}) {
		opts.validate = apiv1.ValidationResult{OK: true, Output: "configuration file runtime.yaml test is successful"}
	}
	if opts.packagesPoll == 0 {
		opts.packagesPoll = 20 * time.Millisecond
	}
	if opts.countersPoll == 0 {
		opts.countersPoll = time.Hour
	}
	if opts.logTo == nil {
		opts.logTo = io.Discard
	}
	fx := &fixture{
		t: t, log: log, clock: clock,
		engine:    &fakeEngine{log: log},
		citrus:    &fakeCitrus{log: log, clock: clock},
		network:   &fakeNetwork{snap: homeSnapshot("Office", "00:11:22:33:44:55"), updates: make(chan apiv1.NetworkSnapshot)},
		packages:  &fakePackageSource{packages: fakePackages{uids: map[string]uint32{"org.telegram.messenger/0": 10245}}, version: "v1"},
		guards:    &fakeGuardStore{},
		ageKeys:   &fakeAgeKeys{configured: opts.ageKey},
		bus:       bus.New(clock.Now, bus.DefaultBuffer),
		profileID: created.ID,
	}
	fx.actor = New(Options{
		Engine: fx.engine, Capabilities: opts.caps, Backend: opts.backend,
		Citrus: fx.citrus, Controller: fakeController{log: log}, Tool: fakeTool{result: opts.validate},
		Profiles: profiles, SettingsStore: config.NewSettingsStore(filepath.Join(dir, "settings.json")),
		GuardStore: fx.guards, AgeKeys: fx.ageKeys, Network: fx.network, Packages: fx.packages,
		Updater: fakeUpdater{}, Bus: fx.bus,
		DaemonLog: logs.NewBook(logs.NewRing(10), nil), CitrusLog: logs.NewBook(logs.NewRing(10), nil),
		Settings: settings, ControllerSocket: "/data/adb/satsuma/run/citrus.sock",
		Daemon: apiv1.DaemonInfo{Version: "test", APIVersion: apiv1.APIVersion, PID: 1},
		Clock:  clock, Logger: slog.New(slog.NewTextHandler(opts.logTo, &slog.HandlerOptions{Level: slog.LevelDebug})),
		PackagesPoll: opts.packagesPoll, CountersPoll: opts.countersPoll,
	})
	if !opts.noRun {
		fx.run()
	}
	return fx
}

func (fx *fixture) run() {
	ctx, cancel := context.WithCancel(context.Background())
	fx.cancel = cancel
	fx.done = make(chan struct{})
	go func() {
		fx.actor.Run(ctx)
		close(fx.done)
	}()
	fx.t.Cleanup(fx.stop)
	// The first guard apply is the last step of the loop's init.
	fx.waitFor("init", func() bool {
		fx.engine.mu.Lock()
		defer fx.engine.mu.Unlock()
		return fx.engine.guardCalls > 0
	})
}

func (fx *fixture) stop() {
	fx.cancel()
	select {
	case <-fx.done:
	case <-time.After(5 * time.Second):
		fx.t.Error("the actor did not stop")
	}
}

func (fx *fixture) waitFor(what string, cond func() bool) {
	fx.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			fx.t.Fatalf("timed out waiting for %s; status %+v\njournal %q", what, fx.actor.Status(), fx.log.list())
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (fx *fixture) waitState(state apiv1.DaemonState) {
	fx.t.Helper()
	fx.waitFor(string(state), func() bool { return fx.actor.Status().State == state })
}

func (fx *fixture) start() apiv1.DaemonStatus {
	fx.t.Helper()
	status, err := fx.actor.ProxyStart(context.Background())
	if err != nil {
		fx.t.Fatalf("proxy.start: %v", err)
	}
	return status
}

func rpcCode(t *testing.T, err error) int {
	t.Helper()
	var rpcErr *apiv1.Error
	if !errors.As(err, &rpcErr) {
		t.Fatalf("error %v is not a contract error", err)
	}
	return rpcErr.Code
}

func TestStartAppliesTheProxyAndTheGuard(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	status := fx.start()
	if status.State != apiv1.StateRunning || status.EffectiveMode == nil || *status.EffectiveMode != apiv1.ModeTProxy {
		t.Fatalf("status %+v", status)
	}
	if status.Citrus.PID == 0 || !status.Citrus.Ready || status.Citrus.Version != "v1.0.0-test" {
		t.Fatalf("citrus %+v", status.Citrus)
	}
	if status.ActiveProfile == nil || status.ActiveProfile.ID != fx.profileID {
		t.Fatalf("active profile %+v", status.ActiveProfile)
	}
	desired := fx.engine.lastProxy()
	if desired.Mode != netengine.ModeTProxy || desired.Scope.Kind != netengine.ScopeAllApps || !desired.DNS.Enabled {
		t.Fatalf("desired %+v", desired)
	}
	if !strings.Contains(fx.citrus.lastRuntime(), "satsuma-tproxy") {
		t.Fatalf("runtime config without the listener:\n%s", fx.citrus.lastRuntime())
	}
	guard := fx.engine.lastGuard()
	if !guard.Enabled || !slices.Equal(guard.LockedUIDs, []uint32{10245, 20245}) || len(guard.ActiveTunIfaces) != 0 {
		t.Fatalf("guard %+v", guard)
	}
	if len(fx.guards.saved) == 0 {
		t.Fatal("the guard state was not persisted for early-guard")
	}
}

// TestListenersAreKeptLocalBeforeTheCoreStarts: the INPUT filter of the
// listener ports goes in before the core binds them, the full table after
// the core is ready (SAT-010).
func TestListenersAreKeptLocalBeforeTheCoreStarts(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.start()
	prepare, start, apply := fx.log.index("engine.prepare tproxy"), fx.log.index("citrus.start"), fx.log.index("engine.apply tproxy")
	if prepare < 0 || prepare > start || start > apply {
		t.Fatalf("want engine.prepare, then citrus.start, then engine.apply; journal %q", fx.log.list())
	}
}

// A start that cannot even keep the ports local does not run the core, and
// whatever part of the filter went in is removed again.
func TestStartStopsWhenTheListenersCannotBeKeptLocal(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.engine.with(func(e *fakeEngine) { e.prepareErr = errors.New("nftables: netlink busy") })
	if _, err := fx.actor.ProxyStart(context.Background()); err == nil {
		t.Fatal("the start went on without the listener filter")
	}
	if fx.citrus.startCount() != 0 {
		t.Fatalf("the core started with its ports open; journal %q", fx.log.list())
	}
	if fx.log.index("engine.teardown") < 0 || fx.actor.Status().State != apiv1.StateStopped {
		t.Fatalf("state %s, journal %q", fx.actor.Status().State, fx.log.list())
	}
}

// A core that fails to start leaves no listener filter behind once the
// restarts give up.
func TestFailedStartRemovesThePreparedFilter(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.citrus.startErrs = []error{&core.SpawnError{Err: errors.New("exec format error")}}
	if _, err := fx.actor.ProxyStart(context.Background()); err == nil {
		t.Fatal("a core that cannot run started")
	}
	prepare, teardown := fx.log.index("engine.prepare tproxy"), fx.log.index("engine.teardown")
	if prepare < 0 || teardown < prepare {
		t.Fatalf("the prepared filter was not removed; journal %q", fx.log.list())
	}
}

func TestTProxyFallsBackToRedirect(t *testing.T) {
	fx := newFixture(t, fixtureOptions{caps: netengine.Capabilities{Nftables: true, IPv6: true, TunDevice: true}})
	status := fx.start()
	if status.Mode != apiv1.ModeTProxy || status.EffectiveMode == nil || *status.EffectiveMode != apiv1.ModeRedirect {
		t.Fatalf("mode %s effective %v", status.Mode, status.EffectiveMode)
	}
	if fx.engine.lastProxy().Mode != netengine.ModeRedirect {
		t.Fatalf("engine got %s", fx.engine.lastProxy().Mode)
	}
}

func TestStartWithoutProfileIsInvalidState(t *testing.T) {
	fx := newFixture(t, fixtureOptions{settings: func(s *apiv1.Settings) { s.ActiveProfileID = "" }})
	_, err := fx.actor.ProxyStart(context.Background())
	if code := rpcCode(t, err); code != apiv1.CodeInvalidState {
		t.Fatalf("code %d", code)
	}
	if fx.actor.Status().State != apiv1.StateStopped {
		t.Fatalf("state %s", fx.actor.Status().State)
	}
}

func TestTunWithoutDeviceIsUnsupported(t *testing.T) {
	fx := newFixture(t, fixtureOptions{
		settings: func(s *apiv1.Settings) { s.Mode = apiv1.ModeTUN },
		caps:     netengine.Capabilities{Nftables: true, NftTProxy: true},
	})
	_, err := fx.actor.ProxyStart(context.Background())
	if code := rpcCode(t, err); code != apiv1.CodeUnsupported {
		t.Fatalf("code %d", code)
	}
}

func TestCrashClearsTunAtOnceAndBacksOffToFailsafe(t *testing.T) {
	fx := newFixture(t, fixtureOptions{settings: func(s *apiv1.Settings) { s.Mode = apiv1.ModeTUN }})
	fx.start()
	if got := fx.engine.lastGuard().ActiveTunIfaces; !slices.Equal(got, []string{netengine.TunDevice}) {
		t.Fatalf("tun not in the guard while ready: %v", got)
	}

	fx.citrus.mu.Lock()
	fx.citrus.startErrs = []error{errCrashOnStart, errCrashOnStart, errCrashOnStart}
	fx.citrus.mu.Unlock()
	before := len(fx.log.list())
	fx.citrus.crash("signal: killed")
	fx.waitState(apiv1.StateRestarting)

	afterCrash := fx.log.list()[before:]
	if len(afterCrash) < 2 || afterCrash[0] != "guard tun=[] home=[] locked=[10245 20245]" || afterCrash[1] != "citrus.stop" {
		t.Fatalf("the tun device must leave the guard before anything else:\n%q", afterCrash)
	}

	for i, delay := range restartDelays {
		fx.waitFor("restart timer", func() bool { return slices.Equal(fx.clock.armed(), []time.Duration{delay}) })
		fx.clock.Advance(delay - time.Millisecond)
		if got := fx.citrus.startCount(); got != i+1 {
			t.Fatalf("attempt %d started before its delay (starts=%d)", i+1, got)
		}
		fx.clock.Advance(time.Millisecond)
		fx.waitFor("restart attempt", func() bool { return fx.citrus.startCount() == i+2 })
	}
	fx.waitState(apiv1.StateFailsafe)
	status := fx.actor.Status()
	if status.Citrus.Restarts != len(restartDelays) || !strings.Contains(status.Reason, "3 times") || status.EffectiveMode != nil {
		t.Fatalf("failsafe status %+v", status)
	}
	if fx.log.index("engine.teardown") < 0 {
		t.Fatal("failsafe must remove the proxy rules")
	}
	guard := fx.engine.lastGuard()
	if !guard.Enabled || !slices.Equal(guard.LockedUIDs, []uint32{10245, 20245}) || len(guard.ActiveTunIfaces) != 0 {
		t.Fatalf("the guard must stay up in failsafe: %+v", guard)
	}
	if !fx.actor.Status().Guard.Active {
		t.Fatal("guard.active must stay true in failsafe")
	}
}

func TestCrashRecoversOnRestart(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.start()
	fx.citrus.crash("exit status 2")
	fx.waitState(apiv1.StateRestarting)
	fx.waitFor("timer", func() bool { return len(fx.clock.armed()) == 1 })
	fx.clock.Advance(restartDelays[0])
	fx.waitState(apiv1.StateRunning)
	status := fx.actor.Status()
	if status.Citrus.Restarts != 1 || status.Citrus.LastExit != "exit status 2" || status.Reason != "" {
		t.Fatalf("citrus %+v reason %q", status.Citrus, status.Reason)
	}
}

func TestStopKeepsTheGuard(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.start()
	status, err := fx.actor.ProxyStop(context.Background())
	if err != nil || status.State != apiv1.StateStopped {
		t.Fatalf("stop: %+v %v", status, err)
	}
	if fx.log.index("engine.teardown") < 0 || fx.log.index("citrus.stop") < 0 {
		t.Fatalf("journal %q", fx.log.list())
	}
	if !fx.engine.lastGuard().Enabled {
		t.Fatal("proxy.stop must not lower the guard")
	}
}

func TestPauseAndResumeOnTrustedWifi(t *testing.T) {
	fx := newFixture(t, fixtureOptions{settings: func(s *apiv1.Settings) { s.Automation.PauseOnTrustedWifi = true }})
	fx.start()
	fx.network.push(homeSnapshot("Home 5G", "a4:2b:b0:01:02:03"))
	fx.waitState(apiv1.StatePaused)
	if got := fx.engine.lastGuard().TrustedHomeIfaces; !slices.Equal(got, []string{"wlan0"}) {
		t.Fatalf("trusted home ifaces %v", got)
	}
	if !fx.actor.Status().Network.OnTrustedWifi {
		t.Fatal("summary must say trusted")
	}

	// Same SSID, another access point: not trusted.
	fx.network.push(homeSnapshot("Home 5G", "a4:2b:b0:01:02:99"))
	fx.waitState(apiv1.StateRunning)
	if got := fx.engine.lastGuard().TrustedHomeIfaces; len(got) != 0 {
		t.Fatalf("a BSSID mismatch must not be trusted: %v", got)
	}
	if fx.citrus.startCount() != 2 {
		t.Fatalf("starts %d", fx.citrus.startCount())
	}
}

func TestTrustedHomeNeverOnCellular(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	snap := homeSnapshot("Home 5G", "a4:2b:b0:01:02:03")
	snap.Wifi.Iface = "rmnet_data2"
	fx.network.push(snap)
	fx.waitFor("network applied", func() bool { return fx.actor.Status().Network.WifiSSID == "Home 5G" })
	if got := fx.engine.lastGuard().TrustedHomeIfaces; len(got) != 0 {
		t.Fatalf("a cellular interface was trusted: %v", got)
	}
}

func TestSettingsConflict(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	current := fx.actor.Settings()
	stale := current
	stale.Revision--
	_, err := fx.actor.UpdateSettings(context.Background(), stale)
	var rpcErr *apiv1.Error
	if !errors.As(err, &rpcErr) || rpcErr.Code != apiv1.CodeConflict || rpcErr.Data == nil || rpcErr.Data.Revision != current.Revision {
		t.Fatalf("error %+v", err)
	}
	next := current
	next.Core.LogLevel = apiv1.LogDebug
	stored, err := fx.actor.UpdateSettings(context.Background(), next)
	if err != nil || stored.Revision != current.Revision+1 {
		t.Fatalf("update: %+v %v", stored, err)
	}
	bad := stored
	bad.Split.Apps = apiv1.List[apiv1.AppRef]{{Package: "not a package", UserID: 0}}
	if _, err := fx.actor.UpdateSettings(context.Background(), bad); rpcCode(t, err) != apiv1.CodeInvalidParams {
		t.Fatalf("invalid settings: %v", err)
	}
}

func TestBusyWhileStarting(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	gate := make(chan struct{})
	fx.citrus.mu.Lock()
	fx.citrus.gate = gate
	fx.citrus.mu.Unlock()
	started := make(chan error, 1)
	go func() {
		_, err := fx.actor.ProxyStart(context.Background())
		started <- err
	}()
	fx.waitState(apiv1.StateStarting)
	_, err := fx.actor.ProxyStop(context.Background())
	if code := rpcCode(t, err); code != apiv1.CodeBusy {
		t.Fatalf("code %d", code)
	}
	if status := fx.actor.Status(); status.State != apiv1.StateStarting {
		t.Fatalf("status must stay readable during a transition: %s", status.State)
	}
	close(gate)
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	fx.waitState(apiv1.StateRunning)
}

func TestHotSwitchReloadsOrRestarts(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.start()

	next := fx.actor.Settings()
	next.Core.LogLevel = apiv1.LogWarning
	stored, err := fx.actor.UpdateSettings(context.Background(), next)
	if err != nil {
		t.Fatal(err)
	}
	if fx.log.index("citrus.reload") < 0 || fx.citrus.startCount() != 1 {
		t.Fatalf("a log level change must hot-reload: %q", fx.log.list())
	}
	if !strings.Contains(fx.citrus.lastRuntime(), "log-level: warning") {
		t.Fatal("the reloaded config lacks the new level")
	}

	stored.Mode = apiv1.ModeTUN
	if _, err := fx.actor.UpdateSettings(context.Background(), stored); err != nil {
		t.Fatal(err)
	}
	fx.waitState(apiv1.StateRunning)
	if fx.citrus.startCount() != 2 || fx.engine.lastProxy().Mode != netengine.ModeTUN {
		t.Fatalf("turning TUN on must restart the core: starts=%d mode=%s", fx.citrus.startCount(), fx.engine.lastProxy().Mode)
	}
	if got := fx.engine.lastGuard().ActiveTunIfaces; !slices.Equal(got, []string{netengine.TunDevice}) {
		t.Fatalf("tun after the switch: %v", got)
	}
	if fx.log.index("citrus.close-connections") < 0 {
		t.Fatal("a mode switch must close the core's connections")
	}
}

func TestNetworkChangeUpdatesTheRunningProxy(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.start()
	snap := homeSnapshot("Office", "00:11:22:33:44:55")
	snap.DNSServers = apiv1.List[string]{"10.0.0.53"}
	snap.Interfaces[0].Addrs = apiv1.List[string]{"192.168.1.77/24"}
	fx.network.push(snap)
	// The reload (with its DNS flush) comes first, the engine's in-place
	// update of the local addresses after it.
	fx.waitFor("dns flush and in-place update", func() bool {
		return fx.log.index("citrus.flush-dns") >= 0 && fx.log.index("engine.dynamic") >= 0
	})
	if fx.log.count("engine.apply tproxy") != 1 {
		t.Fatalf("a network change must not rebuild the proxy table: %q", fx.log.list())
	}
	if !strings.Contains(fx.citrus.lastRuntime(), "10.0.0.53") {
		t.Fatal("the new upstream DNS is not in the config")
	}
}

func TestOfflineAutostartWaitsForDNS(t *testing.T) {
	fx := newFixture(t, fixtureOptions{settings: func(s *apiv1.Settings) { s.Autostart = true }, noRun: true})
	offline := homeSnapshot("", "")
	offline.Wifi, offline.DefaultV4, offline.DNSServers = nil, nil, apiv1.List[string]{}
	fx.network.snap = offline
	fx.actor.st.network = offline
	fx.run()
	if fx.citrus.startCount() != 0 {
		t.Fatal("started without DNS")
	}
	fx.network.push(homeSnapshot("Office", "00:11:22:33:44:55"))
	fx.waitState(apiv1.StateRunning)
}

func TestPackageInstallResolvesALockedApp(t *testing.T) {
	fx := newFixture(t, fixtureOptions{settings: func(s *apiv1.Settings) {
		s.Guard.Locked = append(s.Guard.Locked, apiv1.LockedApp{Package: "com.whatsapp", UserID: 10})
	}})
	if got := fx.actor.Guard().Locked; len(got) != 2 || got[1].Resolved {
		t.Fatalf("locked %+v", got)
	}
	fx.packages.set(fakePackages{uids: map[string]uint32{"org.telegram.messenger/0": 10245, "com.whatsapp/10": 1010300}}, "v2")
	// The status is published after the engine applied the guard.
	fx.waitFor("whatsapp resolved in the status", func() bool {
		got := fx.actor.Guard().Locked[1]
		return got.Resolved && got.UID == 1010300
	})
	if got := fx.engine.lastGuard().LockedUIDs; !slices.Equal(got, []uint32{10245, 20245, 1010300, 1020300}) {
		t.Fatalf("engine guard %v", got)
	}
}

func TestProfiles(t *testing.T) {
	fx := newFixture(t, fixtureOptions{validate: apiv1.ValidationResult{OK: false, Output: "proxy 0: missing server"}})
	_, err := fx.actor.PutProfile(context.Background(), apiv1.ProfilePutParams{Name: "Broken", Content: "proxies: [{}]"})
	var rpcErr *apiv1.Error
	if !errors.As(err, &rpcErr) || rpcErr.Code != apiv1.CodeConfigInvalid || rpcErr.Data.Output != "proxy 0: missing server" {
		t.Fatalf("invalid profile: %+v", err)
	}
	if err := fx.actor.DeleteProfile(context.Background(), fx.profileID); rpcCode(t, err) != apiv1.CodeInvalidState {
		t.Fatalf("deleting the active profile: %v", err)
	}
	if _, err := fx.actor.ActivateProfile(context.Background(), "missing"); rpcCode(t, err) != apiv1.CodeNotFound {
		t.Fatalf("activating a missing profile: %v", err)
	}
	if _, err := fx.actor.Profile("missing"); rpcCode(t, err) != apiv1.CodeNotFound {
		t.Fatalf("getting a missing profile: %v", err)
	}
	content, err := fx.actor.Profile(fx.profileID)
	if err != nil || !content.Info.Active || content.Content != testProfile {
		t.Fatalf("profile %+v %v", content.Info, err)
	}
}

func TestPutProfileOnlyCreatesWithAnEmptyID(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	_, err := fx.actor.PutProfile(context.Background(), apiv1.ProfilePutParams{ID: "chosen-by-client", Name: "Mine", Content: testProfile})
	if code := rpcCode(t, err); code != apiv1.CodeNotFound {
		t.Fatalf("code %d, want not_found", code)
	}
	if got := len(fx.actor.Profiles().Profiles); got != 1 {
		t.Fatalf("%d profiles after the refused put", got)
	}
	created, err := fx.actor.PutProfile(context.Background(), apiv1.ProfilePutParams{Name: "Second", Content: testProfile})
	if err != nil || created.ID == "" || created.ID == fx.profileID {
		t.Fatalf("create: %+v %v", created, err)
	}
	replaced, err := fx.actor.PutProfile(context.Background(), apiv1.ProfilePutParams{ID: created.ID, Name: "Second, renamed", Content: testProfile})
	if err != nil || replaced.ID != created.ID || replaced.Name != "Second, renamed" {
		t.Fatalf("replace: %+v %v", replaced, err)
	}
}

func TestAgeKeyIsReportedInTheStatus(t *testing.T) {
	configured := newFixture(t, fixtureOptions{ageKey: true})
	if !configured.actor.Status().Daemon.AgeKeyConfigured {
		t.Fatal("a stored key must show at startup")
	}

	fx := newFixture(t, fixtureOptions{})
	if fx.actor.Status().Daemon.AgeKeyConfigured {
		t.Fatal("no key stored, yet the status says configured")
	}
	events, cancel := fx.actor.Subscribe([]string{apiv1.EventStatusChanged})
	defer cancel()
	for _, step := range []struct {
		key  string
		want bool
	}{{"AGE-SECRET-KEY-1" + strings.Repeat("Q", 58), true}, {"", false}} {
		result, err := fx.actor.SetAgeKey(context.Background(), step.key)
		if err != nil || result.Configured != step.want {
			t.Fatalf("set %q: %+v %v", step.key, result, err)
		}
		if got := fx.actor.Status().Daemon.AgeKeyConfigured; got != step.want {
			t.Fatalf("status age_key_configured %v, want %v", got, step.want)
		}
		waitAgeKeyEvent(t, events, step.want)
	}
}

// waitAgeKeyEvent waits for a status.changed carrying the wanted flag; an
// event of the fixture's startup may still be queued ahead of it.
func waitAgeKeyEvent(t *testing.T, events <-chan apiv1.Event, want bool) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case e := <-events:
			var status apiv1.DaemonStatus
			if err := json.Unmarshal(e.Data, &status); err != nil {
				t.Fatal(err)
			}
			if status.Daemon.AgeKeyConfigured == want {
				return
			}
		case <-timeout:
			t.Fatalf("no status.changed with age_key_configured=%v after secrets.set_age_key", want)
		}
	}
}

func TestShutdownTearsDownTheProxyButNotTheGuard(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	fx.start()
	guards := len(fx.engine.guards)
	fx.stop()
	if fx.log.index("engine.teardown") < 0 || fx.log.index("citrus.stop") < 0 {
		t.Fatalf("journal %q", fx.log.list())
	}
	if last := fx.engine.lastGuard(); !last.Enabled || len(fx.engine.guards) < guards {
		t.Fatalf("guard after shutdown %+v", last)
	}
}

func TestStatusEventsAreAnnounced(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	events, cancel := fx.actor.Subscribe([]string{apiv1.EventStatusChanged})
	defer cancel()
	fx.start()
	var states []apiv1.DaemonState
	timeout := time.After(5 * time.Second)
	for !slices.Contains(states, apiv1.StateRunning) {
		select {
		case e := <-events:
			states = append(states, decodeState(t, e))
		case <-timeout:
			t.Fatalf("states seen %v", states)
		}
	}
	states = slices.Compact(states)
	if diff := cmp.Diff([]apiv1.DaemonState{apiv1.StateStarting, apiv1.StateRunning}, states); diff != "" {
		t.Fatalf("state events (-want +got):\n%s", diff)
	}
}

func decodeState(t *testing.T, e apiv1.Event) apiv1.DaemonState {
	t.Helper()
	var status apiv1.DaemonStatus
	if err := json.Unmarshal(e.Data, &status); err != nil {
		t.Fatal(err)
	}
	return status.State
}
