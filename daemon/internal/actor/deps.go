package actor

import (
	"context"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// The actor depends on these narrow interfaces; cmd/satsumad wires the real
// implementations and the tests use fakes.

// Engine is the part of netengine.Engine the actor drives.
type Engine interface {
	PrepareProxy(ctx context.Context, s netengine.DesiredState) error
	ApplyProxy(ctx context.Context, s netengine.DesiredState) error
	UpdateProxyDynamic(ctx context.Context, d netengine.ProxyDynamic) error
	TeardownProxy(ctx context.Context) error
	ApplyGuardOnly(ctx context.Context, g netengine.GuardState) error
	GuardCounters(ctx context.Context) (netengine.GuardCounters, error)
	Reassert(ctx context.Context) (restored bool, err error)
}

// Citrus supervises the core process.
type Citrus interface {
	WriteRuntime(data []byte) error
	Start(ctx context.Context) (Instance, error)
	Stop(ctx context.Context) error
	Reload(ctx context.Context) error
	RemoveTunDevice() error
}

// Instance is a running core.
type Instance interface {
	PID() int
	Version() core.Version
	Done() <-chan struct{}
	Exit() core.Exit
}

// Controller is the core's API for calls that do not change the actor's
// state; it is safe for concurrent use.
type Controller interface {
	CloseConnections(ctx context.Context) error
	FlushDNS(ctx context.Context) error
	// Secret is the controller secret of the current core; it changes with
	// every core start.
	Secret() string
}

// ProfileTool decrypts and checks profiles with the core binary.
type ProfileTool interface {
	Decrypt(ctx context.Context, content []byte) ([]byte, error)
	Validate(ctx context.Context, runtime []byte) (apiv1.ValidationResult, error)
}

// Profiles is the profile store.
type Profiles interface {
	List() ([]apiv1.ProfileInfo, error)
	Get(id string) (apiv1.ProfileInfo, []byte, error)
	Put(id, name string, content []byte) (apiv1.ProfileInfo, error)
	Delete(id string) error
}

// SettingsStore persists the settings.
type SettingsStore interface {
	Save(apiv1.Settings) error
}

// GuardStore persists the guard state for early-guard.
type GuardStore interface {
	Save(netengine.GuardState) error
}

// AgeKeys stores the age identity.
type AgeKeys interface {
	Set(key string) (bool, error)
	Configured() (bool, error)
}

// Network is the network monitor.
type Network interface {
	Snapshot() apiv1.NetworkSnapshot
	Updates() <-chan apiv1.NetworkSnapshot
	Report(apiv1.NetworkReport)
}

// Packages is a parsed snapshot of the installed packages.
type Packages interface {
	// UID returns the full uid of pkg in an Android user.
	UID(pkg string, userID uint32) (uint32, bool)
	// Users lists the Android users.
	Users() []uint32
	// List renders the packages for apps.list.
	List() apiv1.PackageList
}

// PackageSource loads the installed packages.
type PackageSource interface {
	Load() (Packages, error)
	// Version identifies the state of packages.list and of the users' app
	// data directories; a new value means Load must run again.
	Version() (string, error)
}

// Updater runs core.update in the background.
type Updater interface {
	Start(params apiv1.CoreUpdateParams) (apiv1.CoreUpdateResult, error)
}

// LogTail returns the recent lines of one source.
type LogTail interface {
	Tail(n int) []apiv1.LogLine
}

// Clock is time for the restart backoff, replaceable in tests.
type Clock interface {
	Now() time.Time
	NewTimer(d time.Duration) Timer
}

// Timer is a one-shot timer of a Clock.
type Timer interface {
	C() <-chan time.Time
	Stop() bool
}

// SystemClock is the real clock.
type SystemClock struct{}

// Now implements Clock.
func (SystemClock) Now() time.Time { return time.Now() }

// NewTimer implements Clock.
func (SystemClock) NewTimer(d time.Duration) Timer { return systemTimer{time.NewTimer(d)} }

type systemTimer struct{ t *time.Timer }

func (s systemTimer) C() <-chan time.Time { return s.t.C }
func (s systemTimer) Stop() bool          { return s.t.Stop() }
