// Package actor is the daemon's state machine. One goroutine (Run) owns all
// mutable state and is the only caller of the engine and the core
// supervisor; requests and events reach it through channels, and readers get
// atomically published copies of the status, settings and lists.
package actor

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/actor/bus"
	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Defaults of the periodic work of the loop.
const (
	DefaultPackagesPoll = 5 * time.Second
	DefaultCountersPoll = 10 * time.Second
	// shutdownTimeout bounds stopping the core and removing the proxy rules
	// when the daemon exits.
	shutdownTimeout = 15 * time.Second
	// stableRun is how long the core must stay ready for a later crash to
	// start a new series of restart attempts.
	stableRun = time.Minute
)

// restartDelays are the waits before the automatic restarts of a crashed
// core; after the last one fails the daemon enters failsafe.
var restartDelays = []time.Duration{500 * time.Millisecond, 2 * time.Second, 5 * time.Second}

// Options are the dependencies of an Actor.
type Options struct {
	Engine        Engine
	Capabilities  netengine.Capabilities
	Backend       netengine.BackendKind
	Citrus        Citrus
	Controller    Controller
	Tool          ProfileTool
	Profiles      Profiles
	SettingsStore SettingsStore
	GuardStore    GuardStore
	AgeKeys       AgeKeys
	Network       Network
	Packages      PackageSource
	Updater       Updater
	Bus           *bus.Bus
	DaemonLog     LogTail
	CitrusLog     LogTail
	// LogLevel is the daemon's own level; it follows core.log_level.
	LogLevel *slog.LevelVar
	Settings apiv1.Settings
	// ControllerSocket is the unix controller path the runtime config names.
	ControllerSocket string
	Daemon           apiv1.DaemonInfo
	Clock            Clock
	Logger           *slog.Logger
	// PackagesPoll checks the package list and resolves the locked apps
	// again. CountersPoll checks the rules in the kernel, retries failed
	// applies and reads the guard counters.
	PackagesPoll time.Duration
	CountersPoll time.Duration
}

// command runs on the loop; transition commands change the proxy state and
// are refused with busy while another one runs.
type command struct {
	run        func(ctx context.Context) (any, error)
	transition bool
	reply      chan commandResult
}

type commandResult struct {
	value any
	err   error
}

// Actor is the daemon's state machine.
type Actor struct {
	opts   Options
	logger *slog.Logger
	cmds   chan command
	done   chan struct{}

	// Published for readers on other goroutines.
	status        atomic.Pointer[apiv1.DaemonStatus]
	settings      atomic.Pointer[apiv1.Settings]
	profiles      atomic.Pointer[apiv1.ProfileList]
	packages      atomic.Pointer[packagesView]
	transitioning atomic.Bool

	// Owned by Run.
	st loopState
}

// packagesView wraps the interface so it can be published atomically.
type packagesView struct{ Packages }

// New returns an actor; Run starts it.
func New(opts Options) *Actor {
	if opts.PackagesPoll <= 0 {
		opts.PackagesPoll = DefaultPackagesPoll
	}
	if opts.CountersPoll <= 0 {
		opts.CountersPoll = DefaultCountersPoll
	}
	a := &Actor{
		opts:   opts,
		logger: opts.Logger,
		cmds:   make(chan command),
		done:   make(chan struct{}),
	}
	a.st = newLoopState(opts)
	a.readAgeKey()
	a.publishSettings()
	a.profiles.Store(&apiv1.ProfileList{Profiles: apiv1.List[apiv1.ProfileInfo]{}})
	a.packages.Store(&packagesView{})
	a.publishStatus(false)
	return a
}

// readAgeKey takes status.daemon.age_key_configured from the key store.
func (a *Actor) readAgeKey() {
	configured, err := a.opts.AgeKeys.Configured()
	if err != nil {
		a.logger.Warn("cannot check the age key", "error", err)
		return
	}
	a.st.ageKeyConfigured = configured
}

// Run is the loop. It returns when ctx ends, after stopping the core and
// removing the proxy rules; the guard stays.
func (a *Actor) Run(ctx context.Context) {
	defer close(a.done)
	a.init(ctx)
	if a.st.settings.Autostart {
		a.autostart(ctx)
	}
	packagesTick := time.NewTicker(a.opts.PackagesPoll)
	defer packagesTick.Stop()
	countersTick := time.NewTicker(a.opts.CountersPoll)
	defer countersTick.Stop()
	for {
		select {
		case <-ctx.Done():
			a.shutdown()
			return
		case cmd := <-a.cmds:
			a.execute(ctx, cmd)
		case <-a.exitChannel():
			a.transition(func() { a.onCitrusExit(ctx) })
		case <-a.restartChannel():
			a.transition(func() { a.onRestartTimer(ctx) })
		case snap := <-a.opts.Network.Updates():
			a.transition(func() { a.onNetwork(ctx, snap) })
		case <-packagesTick.C:
			a.checkPackages(ctx)
		case <-countersTick.C:
			a.poll(ctx)
		}
	}
}

// transition marks the loop busy for IPC callers while fn runs.
func (a *Actor) transition(fn func()) {
	a.transitioning.Store(true)
	defer a.transitioning.Store(false)
	fn()
}

func (a *Actor) execute(ctx context.Context, cmd command) {
	var value any
	var err error
	if cmd.transition {
		a.transition(func() { value, err = cmd.run(ctx) })
	} else {
		value, err = cmd.run(ctx)
	}
	cmd.reply <- commandResult{value: value, err: err}
}

// exitChannel is the current core's exit, nil (blocking forever) without one.
func (a *Actor) exitChannel() <-chan struct{} {
	if a.st.instance == nil {
		return nil
	}
	return a.st.instance.Done()
}

func (a *Actor) restartChannel() <-chan time.Time {
	if a.st.restartTimer == nil {
		return nil
	}
	return a.st.restartTimer.C()
}

var errStopped = errors.New("the daemon is shutting down")

// submit runs fn on the loop and waits for its result. A transition is
// refused with busy when the loop is in the middle of another one; the
// result of a request whose caller gave up is discarded.
func (a *Actor) submit(ctx context.Context, transition bool, fn func(ctx context.Context) (any, error)) (any, error) {
	if transition && a.transitioning.Load() {
		return nil, errBusy()
	}
	cmd := command{run: fn, transition: transition, reply: make(chan commandResult, 1)}
	select {
	case a.cmds <- cmd:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-a.done:
		return nil, errStopped
	}
	select {
	case result := <-cmd.reply:
		return result.value, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// statusCommand is a transition returning the status afterwards.
func (a *Actor) statusCommand(ctx context.Context, fn func(ctx context.Context) error) (apiv1.DaemonStatus, error) {
	_, err := a.submit(ctx, true, func(ctx context.Context) (any, error) {
		return nil, fn(ctx)
	})
	if err != nil {
		return apiv1.DaemonStatus{}, contractError(err)
	}
	return a.Status(), nil
}

// shutdown stops the core and removes the proxy rules; the guard stays up.
func (a *Actor) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	a.cancelRestart()
	if a.st.instance != nil || a.st.applied != nil {
		a.setState(apiv1.StateStopping, "")
		a.tearDown(ctx)
	}
	a.setState(apiv1.StateStopped, "")
}
