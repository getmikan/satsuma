package actor

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// journal records the side effects of all fakes in order.
type journal struct {
	mu      sync.Mutex
	entries []string
}

func (j *journal) add(format string, args ...any) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.entries = append(j.entries, fmt.Sprintf(format, args...))
}

func (j *journal) list() []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return slices.Clone(j.entries)
}

func (j *journal) index(entry string) int {
	return slices.Index(j.list(), entry)
}

type fakeEngine struct {
	log     *journal
	mu      sync.Mutex
	proxies []netengine.DesiredState
	dynamic []netengine.ProxyDynamic
	guards  []netengine.GuardState
	// guardCalls counts every ApplyGuardOnly, the failed ones too.
	guardCalls  int
	reasserts   int
	applyErr    error
	guardErr    error
	teardownErr error
	prepareErr  error
	// restored is what Reassert reports.
	restored bool
}

func (e *fakeEngine) PrepareProxy(_ context.Context, s netengine.DesiredState) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.prepareErr != nil {
		e.log.add("engine.prepare failed")
		return e.prepareErr
	}
	e.log.add("engine.prepare %s", s.Mode)
	return nil
}

func (e *fakeEngine) ApplyProxy(_ context.Context, s netengine.DesiredState) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.applyErr != nil {
		e.log.add("engine.apply failed")
		return e.applyErr
	}
	e.proxies = append(e.proxies, s)
	e.log.add("engine.apply %s", s.Mode)
	return nil
}

func (e *fakeEngine) UpdateProxyDynamic(_ context.Context, d netengine.ProxyDynamic) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dynamic = append(e.dynamic, d)
	e.log.add("engine.dynamic")
	return nil
}

func (e *fakeEngine) TeardownProxy(context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.teardownErr != nil {
		e.log.add("engine.teardown failed")
		return e.teardownErr
	}
	e.log.add("engine.teardown")
	return nil
}

func (e *fakeEngine) ApplyGuardOnly(_ context.Context, g netengine.GuardState) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.guardCalls++
	if e.guardErr != nil {
		e.log.add("guard failed")
		return e.guardErr
	}
	e.guards = append(e.guards, g)
	e.log.add("guard tun=%v home=%v locked=%v", g.ActiveTunIfaces, g.TrustedHomeIfaces, g.LockedUIDs)
	return nil
}

func (e *fakeEngine) GuardCounters(context.Context) (netengine.GuardCounters, error) {
	return netengine.GuardCounters{Packets: 7, Bytes: 700}, nil
}

func (e *fakeEngine) Reassert(context.Context) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reasserts++
	return e.restored, nil
}

// with runs fn under the fake's lock, to change its behaviour or read its
// records while the actor runs.
func (e *fakeEngine) with(fn func(e *fakeEngine)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	fn(e)
}

func (e *fakeEngine) lastGuard() netengine.GuardState {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.guards[len(e.guards)-1]
}

func (e *fakeEngine) lastProxy() netengine.DesiredState {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.proxies[len(e.proxies)-1]
}

type fakeInstance struct {
	pid  int
	done chan struct{}
	exit core.Exit
}

func (i *fakeInstance) PID() int { return i.pid }
func (i *fakeInstance) Version() core.Version {
	return core.Version{Version: "v1.0.0-test", Core: "citrus"}
}
func (i *fakeInstance) Done() <-chan struct{} { return i.done }
func (i *fakeInstance) Exit() core.Exit       { return i.exit }

type fakeCitrus struct {
	log       *journal
	clock     *fakeClock
	mu        sync.Mutex
	startErrs []error
	gate      chan struct{}
	current   *fakeInstance
	runtimes  [][]byte
	starts    int
	reloadErr error
	nextPID   int
}

func (c *fakeCitrus) WriteRuntime(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.runtimes = append(c.runtimes, data)
	return nil
}

func (c *fakeCitrus) Start(ctx context.Context) (Instance, error) {
	c.mu.Lock()
	gate := c.gate
	c.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.starts++
	if len(c.startErrs) > 0 {
		err := c.startErrs[0]
		c.startErrs = c.startErrs[1:]
		c.log.add("citrus.start failed")
		return nil, err
	}
	c.nextPID++
	c.current = &fakeInstance{pid: 4000 + c.nextPID, done: make(chan struct{})}
	c.log.add("citrus.start")
	return c.current, nil
}

func (c *fakeCitrus) Stop(context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.current = nil
	c.log.add("citrus.stop")
	return nil
}

func (c *fakeCitrus) Reload(context.Context) error {
	c.log.add("citrus.reload")
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reloadErr
}

func (c *fakeCitrus) RemoveTunDevice() error {
	c.log.add("citrus.remove-tun")
	return nil
}

// crash makes the running core exit.
func (c *fakeCitrus) crash(status string) {
	c.mu.Lock()
	inst := c.current
	c.mu.Unlock()
	inst.exit = core.Exit{Status: status, At: c.clock.Now()}
	close(inst.done)
}

func (c *fakeCitrus) lastRuntime() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return string(c.runtimes[len(c.runtimes)-1])
}

func (c *fakeCitrus) startCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.starts
}

type fakeController struct{ log *journal }

func (c fakeController) Secret() string { return "secret-of-this-core" }

func (c fakeController) CloseConnections(context.Context) error {
	c.log.add("citrus.close-connections")
	return nil
}

func (c fakeController) FlushDNS(context.Context) error {
	c.log.add("citrus.flush-dns")
	return nil
}

type fakeTool struct {
	result apiv1.ValidationResult
}

func (t fakeTool) Decrypt(_ context.Context, content []byte) ([]byte, error) {
	if core.IsAgeEncrypted(content) {
		return nil, core.ErrAgeKeyMissing
	}
	return content, nil
}

func (t fakeTool) Validate(context.Context, []byte) (apiv1.ValidationResult, error) {
	return t.result, nil
}

type fakeGuardStore struct {
	mu    sync.Mutex
	saved []netengine.GuardState
}

func (s *fakeGuardStore) Save(g netengine.GuardState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saved = append(s.saved, g)
	return nil
}

func (s *fakeGuardStore) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.saved)
}

func (s *fakeGuardStore) last() netengine.GuardState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saved[len(s.saved)-1]
}

// syncBuffer is a log sink the actor writes while the test reads it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// count returns how many entries of the journal equal entry.
func (j *journal) count(entry string) int {
	n := 0
	for _, e := range j.list() {
		if e == entry {
			n++
		}
	}
	return n
}

type fakeAgeKeys struct {
	mu         sync.Mutex
	configured bool
}

func (k *fakeAgeKeys) Set(key string) (bool, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.configured = key != ""
	return k.configured, nil
}

func (k *fakeAgeKeys) Configured() (bool, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.configured, nil
}

type fakeNetwork struct {
	mu      sync.Mutex
	snap    apiv1.NetworkSnapshot
	updates chan apiv1.NetworkSnapshot
}

func (n *fakeNetwork) Snapshot() apiv1.NetworkSnapshot {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.snap
}

func (n *fakeNetwork) Updates() <-chan apiv1.NetworkSnapshot { return n.updates }

func (n *fakeNetwork) Report(apiv1.NetworkReport) {}

// push publishes a new snapshot the way netmon does.
func (n *fakeNetwork) push(snap apiv1.NetworkSnapshot) {
	n.mu.Lock()
	n.snap = snap
	n.mu.Unlock()
	n.updates <- snap
}

type fakePackages struct {
	uids map[string]uint32
}

func (p fakePackages) UID(pkg string, userID uint32) (uint32, bool) {
	uid, ok := p.uids[fmt.Sprintf("%s/%d", pkg, userID)]
	return uid, ok
}

func (p fakePackages) Users() []uint32 { return []uint32{0, 10} }

func (p fakePackages) List() apiv1.PackageList {
	out := apiv1.PackageList{Packages: apiv1.List[apiv1.InstalledPackage]{}}
	for key, uid := range p.uids {
		pkg := key[:strings.LastIndexByte(key, '/')]
		out.Packages = append(out.Packages, apiv1.InstalledPackage{Package: pkg, AppID: int(uid % netengine.PerUserRange), Users: apiv1.List[int]{0}})
	}
	return out
}

type fakePackageSource struct {
	mu       sync.Mutex
	packages fakePackages
	version  string
}

func (s *fakePackageSource) Load() (Packages, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.packages, nil
}

func (s *fakePackageSource) Version() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version, nil
}

func (s *fakePackageSource) set(packages fakePackages, version string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packages, s.version = packages, version
}

type fakeUpdater struct{}

func (fakeUpdater) Start(apiv1.CoreUpdateParams) (apiv1.CoreUpdateResult, error) {
	return apiv1.CoreUpdateResult{}, core.ErrUpdateBusy
}

// fakeClock fires timers only when the test advances it.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	clock   *fakeClock
	at      time.Time
	delay   time.Duration
	ch      chan time.Time
	stopped bool
	fired   bool
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) NewTimer(d time.Duration) Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{clock: c, at: c.now.Add(d), delay: d, ch: make(chan time.Time, 1)}
	c.timers = append(c.timers, t)
	return t
}

func (t *fakeTimer) C() <-chan time.Time { return t.ch }

func (t *fakeTimer) Stop() bool {
	t.clock.mu.Lock()
	defer t.clock.mu.Unlock()
	was := !t.stopped && !t.fired
	t.stopped = true
	return was
}

// Advance moves the clock and fires the timers that are due.
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	for _, t := range c.timers {
		if !t.stopped && !t.fired && !t.at.After(c.now) {
			t.fired = true
			t.ch <- c.now
		}
	}
}

// armed lists the delays of the timers still waiting.
func (c *fakeClock) armed() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []time.Duration
	for _, t := range c.timers {
		if !t.stopped && !t.fired {
			out = append(out, t.delay)
		}
	}
	return out
}

var errCrashOnStart = &core.ExitedError{Exit: core.Exit{Status: "exit status 1"}}
