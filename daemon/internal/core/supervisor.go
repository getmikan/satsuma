// Package core supervises the Citrus core: it renders the runtime config,
// starts the process with the core's identity, waits until it is ready,
// talks to its controller and stops it, never touching any other process.
package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const (
	// DefaultReadyTimeout bounds the wait for /readyz and the DNS probe.
	DefaultReadyTimeout = 15 * time.Second
	// DefaultStopGrace is how long the core gets after SIGTERM.
	DefaultStopGrace = 5 * time.Second
	readyPoll        = 200 * time.Millisecond
)

// citrusEnv is the whole environment of the core: none of the daemon's
// variables (CLASH_*, SAFE_PATHS, ...) may change what it does.
var citrusEnv = []string{"PATH=/system/bin:/system/xbin:/vendor/bin", "ANDROID_ROOT=/system", "ANDROID_DATA=/data"}

// LinkRemover deletes a network interface left behind by the core.
type LinkRemover interface {
	// RemoveLink deletes the link if it exists and reports whether it did.
	RemoveLink(name string) (bool, error)
}

// Options configure a Supervisor.
type Options struct {
	Layout       config.Layout
	AgeKey       *config.AgeKeyStore
	CitrusLog    *logs.Book
	PublishEvent func(apiv1.CitrusEvent)
	Links        LinkRemover
	// Chown sets the owner of the secret file (os.Chown).
	Chown config.ChownFunc
	// OnSecret learns each new controller secret, for log redaction.
	OnSecret     func(secret string)
	Logger       *slog.Logger
	Now          func() time.Time
	ReadyTimeout time.Duration
	StopGrace    time.Duration
}

// Supervisor runs one Citrus process at a time. Its methods are called from
// one goroutine (the actor); the process is watched by its own goroutine.
type Supervisor struct {
	layout       config.Layout
	ageKey       *config.AgeKeyStore
	client       *Client
	citrusLog    *logs.Book
	publish      func(apiv1.CitrusEvent)
	links        LinkRemover
	chown        config.ChownFunc
	onSecret     func(string)
	logger       *slog.Logger
	now          func() time.Time
	readyTimeout time.Duration
	stopGrace    time.Duration
	orphans      orphanFinder
	dnsAddr      string
	current      *Instance
}

// NewSupervisor returns a supervisor; nothing is started.
func NewSupervisor(opts Options) *Supervisor {
	return &Supervisor{
		layout:       opts.Layout,
		ageKey:       opts.AgeKey,
		client:       NewClient(opts.Layout.CitrusSocket(), ""),
		citrusLog:    opts.CitrusLog,
		publish:      opts.PublishEvent,
		links:        opts.Links,
		chown:        opts.Chown,
		onSecret:     opts.OnSecret,
		logger:       opts.Logger,
		now:          opts.Now,
		readyTimeout: cmpOr(opts.ReadyTimeout, DefaultReadyTimeout),
		stopGrace:    cmpOr(opts.StopGrace, DefaultStopGrace),
		orphans:      newOrphanFinder(opts.Layout),
		dnsAddr:      hostPort("127.0.0.1", netengine.DNSPort),
	}
}

// rotateSecret gives the core about to start a secret of its own; the old
// one stops working with the core that had it.
func (s *Supervisor) rotateSecret() error {
	secret, err := config.NewCitrusSecret(s.layout.CitrusSecret(), s.chown)
	if err != nil {
		return fmt.Errorf("new controller secret: %w", err)
	}
	s.client.SetSecret(secret)
	if s.onSecret != nil {
		s.onSecret(secret)
	}
	return nil
}

func cmpOr(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}

// Client is the controller client of the core.
func (s *Supervisor) Client() *Client { return s.client }

// Instance is one running core.
type Instance struct {
	proc    *process
	version Version
	// events lives until the process exits or is stopped; the event stream
	// runs under it.
	events       context.Context
	cancelEvents context.CancelFunc
}

// PID of the core process.
func (i *Instance) PID() int { return i.proc.pid() }

// Version reported by the core once it was ready.
func (i *Instance) Version() Version { return i.version }

// Done is closed when the process has exited.
func (i *Instance) Done() <-chan struct{} { return i.proc.done }

// Exit is how the process ended; valid once Done is closed.
func (i *Instance) Exit() Exit { return i.proc.exit }

// WriteRuntime replaces the runtime config atomically.
func (s *Supervisor) WriteRuntime(data []byte) error {
	return config.WriteFileAtomic(s.layout.RuntimeConfig(), data, config.ModePrivate)
}

// Start runs the core on the current runtime config with a new controller
// secret and waits until it is ready: /readyz answers, the DNS listener
// answers a probe, /version is read. A core that exits or does not become
// ready in time is stopped and an *ExitedError or ErrNotReady is returned; a
// binary that cannot be started at all gives a *SpawnError.
func (s *Supervisor) Start(ctx context.Context) (*Instance, error) {
	if s.current != nil {
		return nil, errors.New("citrus is already running")
	}
	args, err := s.args()
	if err != nil {
		return nil, err
	}
	if err := s.rotateSecret(); err != nil {
		return nil, err
	}
	inst, err := s.spawn(args)
	if err != nil {
		return nil, err
	}
	readyCtx, cancel := context.WithTimeout(ctx, s.readyTimeout)
	defer cancel()
	version, err := s.waitReady(readyCtx, inst.proc)
	if err != nil {
		return nil, errors.Join(err, s.Stop(ctx))
	}
	inst.version = version
	stream := eventStream{open: s.client.Events, publish: s.publish, logger: s.logger}
	go stream.run(inst.events)
	s.logger.Info("citrus is ready", "pid", inst.PID(), "version", version.Version)
	return inst, nil
}

func (s *Supervisor) spawn(args []string) (*Instance, error) {
	stdout := newLineWriter(s.citrusLine(apiv1.LogInfo))
	stderr := newLineWriter(s.citrusLine(apiv1.LogError))
	eventsCtx, cancelEvents := context.WithCancel(context.Background())
	proc, err := startProcess(processSpec{
		Binary: s.layout.CitrusBin(), Args: args, Dir: s.layout.CitrusHome(), Env: citrusEnv,
		UID: netengine.CoreUID, GID: netengine.CoreGID, Stdout: stdout, Stderr: stderr,
	}, s.now, func() {
		stdout.Flush()
		stderr.Flush()
		cancelEvents()
	})
	if err != nil {
		cancelEvents()
		return nil, &SpawnError{Err: err}
	}
	inst := &Instance{proc: proc, events: eventsCtx, cancelEvents: cancelEvents}
	s.current = inst
	if err := config.WriteFileAtomic(s.layout.CitrusPIDFile(), []byte(strconv.Itoa(proc.pid())+"\n"), config.ModePrivate); err != nil {
		return nil, errors.Join(fmt.Errorf("write citrus pid file: %w", err), s.Stop(context.Background()))
	}
	return inst, nil
}

func (s *Supervisor) args() ([]string, error) {
	args := []string{
		"-d", s.layout.CitrusHome(),
		"-f", s.layout.RuntimeConfig(),
		"-secret-file", s.layout.CitrusSecret(),
		"-ext-ctl-unix", s.layout.CitrusSocket(),
		"-ext-ctl", apiv1.CitrusControllerAddr,
	}
	configured, err := s.ageKey.Configured()
	if err != nil {
		return nil, err
	}
	if configured {
		args = append(args, "-age-secret-key-file", s.ageKey.Path())
	}
	return args, nil
}

func (s *Supervisor) citrusLine(fallback apiv1.LogLevel) func(string) {
	return func(raw string) {
		s.citrusLog.Write(logs.ParseCitrusLine(raw, fallback, s.now()))
	}
}

func (s *Supervisor) waitReady(ctx context.Context, proc *process) (Version, error) {
	tick := time.NewTicker(readyPoll)
	defer tick.Stop()
	var lastErr error
	controllerReady := false
	for {
		if !controllerReady {
			lastErr = s.client.Ready(ctx)
			controllerReady = lastErr == nil
		}
		if controllerReady {
			if lastErr = probeDNS(ctx, s.dnsAddr); lastErr == nil {
				return s.client.Version(ctx)
			}
		}
		select {
		case <-proc.done:
			return Version{}, &ExitedError{Exit: proc.exit}
		case <-ctx.Done():
			return Version{}, fmt.Errorf("%w in %s: %w", ErrNotReady, s.readyTimeout, lastErr)
		case <-tick.C:
		}
	}
}

// Stop stops the current core (also one that already exited) and forgets
// it. It is a no-op without a core.
func (s *Supervisor) Stop(ctx context.Context) error {
	inst := s.current
	if inst == nil {
		return nil
	}
	s.current = nil
	err := inst.proc.stop(ctx, s.stopGrace)
	inst.cancelEvents()
	return errors.Join(err, removeFile(s.layout.CitrusPIDFile()))
}

// Reload applies the runtime config to the running core.
func (s *Supervisor) Reload(ctx context.Context) error {
	if s.current == nil {
		return ErrNotRunning
	}
	return s.client.Reload(ctx)
}

// CloseConnections closes every connection of the running core.
func (s *Supervisor) CloseConnections(ctx context.Context) error {
	if s.current == nil {
		return ErrNotRunning
	}
	return s.client.CloseConnections(ctx)
}

// FlushDNS empties the DNS cache of the running core.
func (s *Supervisor) FlushDNS(ctx context.Context) error {
	if s.current == nil {
		return ErrNotRunning
	}
	return s.client.FlushDNS(ctx)
}

// RemoveTunDevice deletes satsuma0 if a core left it behind.
func (s *Supervisor) RemoveTunDevice() error {
	removed, err := s.links.RemoveLink(netengine.TunDevice)
	if err != nil {
		return fmt.Errorf("remove %s: %w", netengine.TunDevice, err)
	}
	if removed {
		s.logger.Warn("removed a stale tun device", "device", netengine.TunDevice)
	}
	return nil
}
