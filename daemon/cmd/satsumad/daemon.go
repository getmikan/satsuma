package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/actor"
	"github.com/getmikan/satsuma/daemon/internal/actor/bus"
	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
	"github.com/getmikan/satsuma/daemon/internal/ipc"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/engine"
	"github.com/getmikan/satsuma/daemon/internal/netmon"
	"github.com/getmikan/satsuma/daemon/internal/uids"
)

// Sizes of the logs kept on the device.
const (
	ringLines      = 2000
	daemonLogBytes = 1 << 20
	citrusLogBytes = 2 << 20
	probeTimeout   = 20 * time.Second
	orphanTimeout  = 10 * time.Second
)

// daemon is a running satsumad.
type daemon struct {
	logger      *slog.Logger
	lock        *os.File
	closers     []io.Closer
	cancel      context.CancelFunc
	actorDone   chan struct{}
	monitorDone chan struct{}
	servers     []server
}

type server interface {
	Serve() error
	Shutdown(ctx context.Context) error
}

// logBooks are the daemon's and the core's logs.
type logBooks struct {
	daemon, citrus *logs.Book
	level          *slog.LevelVar
	logger         *slog.Logger
	closers        []io.Closer
}

func openLogs() (logBooks, error) {
	daemonFile, err := logs.OpenRotatingFile(layout.DaemonLog(), daemonLogBytes)
	if err != nil {
		return logBooks{}, err
	}
	citrusFile, err := logs.OpenRotatingFile(layout.CitrusLog(), citrusLogBytes)
	if err != nil {
		return logBooks{}, errors.Join(err, daemonFile.Close())
	}
	books := logBooks{
		daemon:  logs.NewBook(logs.NewRing(ringLines), daemonFile),
		citrus:  logs.NewBook(logs.NewRing(ringLines), citrusFile),
		level:   new(slog.LevelVar),
		closers: []io.Closer{daemonFile, citrusFile},
	}
	books.logger = slog.New(logs.NewHandler(books.daemon, books.level))
	return books, nil
}

// startDaemon brings everything up in dependency order; any failure undoes
// what was started.
func startDaemon(ctx context.Context) (*daemon, error) {
	lock, err := prepareHost()
	if err != nil {
		return nil, err
	}
	books, err := openLogs()
	if err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	runCtx, cancel := context.WithCancel(ctx)
	d := &daemon{logger: books.logger, lock: lock, closers: books.closers, cancel: cancel}
	if err := d.start(runCtx, books); err != nil {
		books.logger.Error("startup failed", "error", err)
		d.abort()
		return nil, errors.Join(err, d.close())
	}
	d.logger.Info("satsumad started", "version", version, "pid", os.Getpid())
	return d, nil
}

// abort stops what a failed startup already ran.
func (d *daemon) abort() {
	d.cancel()
	for _, done := range []chan struct{}{d.actorDone, d.monitorDone} {
		if done != nil {
			<-done
		}
	}
}

func (d *daemon) start(ctx context.Context, books logBooks) error {
	settings, err := config.NewSettingsStore(layout.SettingsFile()).Load()
	if err != nil {
		return err
	}
	books.level.Set(logs.SlogLevel(settings.Core.LogLevel))
	events := bus.New(time.Now, bus.DefaultBuffer)
	books.daemon.SetPublisher(func(l apiv1.LogLine) { events.Publish(apiv1.EventLog, l) })
	books.citrus.SetPublisher(func(l apiv1.LogLine) { events.Publish(apiv1.EventLog, l) })
	warnUnprotectedPorts(books.logger)
	eng, caps, err := probeEngine(ctx, books.logger)
	if err != nil {
		return err
	}
	parts := d.startCore(ctx, coreInputs{books: books, events: events})
	a := d.startActor(ctx, actorInputs{settings: settings, eng: eng, caps: caps, parts: parts, books: books, events: events})
	// Both run on requests, which can only come once the IPC is up.
	parts.onCoreUpdated = a.RefreshCitrus
	parts.restartCore = a.RestartCore
	return d.startIPC(ctx, a)
}

// redactSecret makes both logs hide the controller secret of the current
// core; a new one comes with every core start.
func (b logBooks) redactSecret(secret string) {
	redactor := logs.NewRedactor(secret)
	b.daemon.SetRedactor(redactor)
	b.citrus.SetRedactor(redactor)
}

// warnUnprotectedPorts logs when apps may bind the ports of Satsuma.
func warnUnprotectedPorts(logger *slog.Logger) {
	ports, err := readPortProtection(unprivilegedPortStartFile)
	if err != nil {
		logger.Warn("cannot check that apps cannot bind the ports of Satsuma", "error", err)
		return
	}
	if !ports.protected() {
		logger.Warn("apps can bind the ports of Satsuma: an app can take its DNS, proxy, app and controller listeners",
			"ip_unprivileged_port_start", ports.unprivilegedStart, "highest_port", ports.highest)
	}
}

func probeEngine(ctx context.Context, logger *slog.Logger) (netengine.Engine, netengine.Capabilities, error) {
	eng, err := engine.New(netengine.Options{Logger: logger.With("component", "engine")})
	if err != nil {
		return nil, netengine.Capabilities{}, fmt.Errorf("engine: %w", err)
	}
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	caps, err := eng.Probe(probeCtx)
	if err != nil {
		return nil, netengine.Capabilities{}, fmt.Errorf("probe the kernel: %w", err)
	}
	logger.Info("kernel probed", "backend", eng.Backend(), "tproxy", caps.NftTProxy || caps.XtTProxy, "tun", caps.TunDevice, "ipv6", caps.IPv6)
	return eng, caps, nil
}

// wait blocks until ctx ends, then stops the servers, waits for the actor
// to stop the core and remove the proxy rules, and releases everything.
func (d *daemon) wait(ctx context.Context) error {
	<-ctx.Done()
	d.logger.Info("stopping")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), ipcShutdownTimeout)
	defer cancel()
	var errs []error
	for _, s := range d.servers {
		errs = append(errs, s.Shutdown(shutdownCtx))
	}
	d.abort()
	d.logger.Info("stopped")
	return errors.Join(append(errs, d.close())...)
}

func (d *daemon) close() error {
	var errs []error
	for _, c := range d.closers {
		errs = append(errs, c.Close())
	}
	return errors.Join(append(errs, d.lock.Close())...)
}

// serve runs a server until it is shut down; an unexpected end is logged.
func (d *daemon) serve(s server) {
	d.servers = append(d.servers, s)
	go func() {
		if err := s.Serve(); err != nil {
			d.logger.Error("server stopped", "error", err)
		}
	}()
}

// startIPC serves the admin socket at once and the app port once it is
// bound: a busy app port (a previous daemon still exiting) only delays the
// app.
func (d *daemon) startIPC(ctx context.Context, a *actor.Actor) error {
	tokens := ipc.NewTokens(time.Now, rand.Reader)
	logger := d.logger.With("component", "ipc")
	dispatcher := ipc.NewDispatcher(a, tokens, func() int { return apiv1.DefaultAppPort }, logger)
	admin, err := ipc.ListenAdmin(ctx, layout.AdminSocket(), ipc.SocketPeerCredentials{}, dispatcher, a, logger)
	if err != nil {
		return err
	}
	app := ipc.NewAppServer(ipc.AppServerOptions{
		Context: ctx, Listen: ipc.ListenApp(logger), Resolver: ipc.SockDiagResolver{}, Tokens: tokens,
		Dispatcher: dispatcher, Service: a, Logger: logger, Now: time.Now,
	})
	d.serve(admin)
	d.serve(app)
	d.logger.Info("serving", "admin", layout.AdminSocket(), "app_port", apiv1.DefaultAppPort)
	return nil
}

// newPackageSource reads the device's package list.
func newPackageSource() packageSource {
	return packageSource{source: uids.Source{PackagesList: config.PackagesList, UserDE: config.UserDEDir}}
}

// newMonitor builds the network monitor over rtnetlink and the framework.
func newMonitor(logger *slog.Logger) *netmon.Monitor {
	return netmon.New(netmon.Options{
		Kernel: netmon.NetlinkKernel{Logger: logger},
		Runner: netmon.ExecRunner{Timeout: netmon.DefaultCommandTimeout},
		Now:    time.Now,
		Logger: logger,
	})
}
