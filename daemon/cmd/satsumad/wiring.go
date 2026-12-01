package main

import (
	"context"
	"crypto/rand"
	"log/slog"
	"os"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/actor"
	"github.com/getmikan/satsuma/daemon/internal/actor/bus"
	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

type coreInputs struct {
	books  logBooks
	events *bus.Bus
}

// coreParts are the pieces around the Citrus binary.
type coreParts struct {
	supervisor *core.Supervisor
	tool       *core.Tool
	updater    *core.Updater
	ageKeys    *config.AgeKeyStore
	// onCoreUpdated records the version of a self-updated core, and
	// restartCore runs the core restored after a failed update; both are set
	// once the actor exists, before any request can start an update.
	onCoreUpdated func(core.Version)
	restartCore   func(ctx context.Context) error
}

// startCore builds the supervisor and stops a core a previous daemon left
// running, with the TUN device it may have left behind.
func (d *daemon) startCore(ctx context.Context, in coreInputs) *coreParts {
	logger := d.logger.With("component", "core")
	ageKeys := config.NewAgeKeyStore(layout.AgeKey())
	sup := core.NewSupervisor(core.Options{
		Layout: layout, AgeKey: ageKeys, CitrusLog: in.books.citrus,
		PublishEvent: func(e apiv1.CitrusEvent) { in.events.Publish(apiv1.EventCitrus, e) },
		Links:        core.NetlinkLinks{}, Chown: os.Chown, OnSecret: in.books.redactSecret,
		Logger: logger, Now: time.Now,
	})
	orphanCtx, cancel := context.WithTimeout(ctx, orphanTimeout)
	defer cancel()
	if err := sup.StopOrphan(orphanCtx); err != nil {
		logger.Error("cannot stop the core of a previous daemon", "error", err)
	}
	if err := sup.RemoveTunDevice(); err != nil {
		logger.Warn("cannot remove a stale tun device", "error", err)
	}
	redact := in.books.daemon.Redactor
	parts := &coreParts{supervisor: sup, ageKeys: ageKeys, tool: core.NewTool(layout, ageKeys, redact)}
	parts.updater = core.NewUpdater(core.UpdaterOptions{
		Client:   sup.Client(),
		Publish:  func(p apiv1.CoreUpdateProgress) { in.events.Publish(apiv1.EventCoreUpdate, p) },
		OnDone:   parts.coreUpdated(ctx, logger),
		Rollback: core.BinaryRollback{Layout: layout, RestartCore: func(ctx context.Context) error { return parts.restartCore(ctx) }},
		Redactor: redact,
		Logger:   logger,
	})
	return parts
}

func (p *coreParts) coreUpdated(ctx context.Context, logger *slog.Logger) func(apiv1.CoreUpdateTarget) {
	return func(target apiv1.CoreUpdateTarget) {
		if target != apiv1.UpdateCore || p.onCoreUpdated == nil {
			return
		}
		version, err := p.supervisor.Client().Version(ctx)
		if err != nil {
			logger.Warn("cannot read the version of the updated core", "error", err)
			return
		}
		p.onCoreUpdated(version)
	}
}

type actorInputs struct {
	settings apiv1.Settings
	eng      netengine.Engine
	caps     netengine.Capabilities
	parts    *coreParts
	books    logBooks
	events   *bus.Bus
}

// startActor runs the network monitor and the actor until ctx ends.
func (d *daemon) startActor(ctx context.Context, in actorInputs) *actor.Actor {
	monitor := newMonitor(d.logger.With("component", "netmon"))
	d.monitorDone = make(chan struct{})
	go func() {
		monitor.Run(ctx)
		close(d.monitorDone)
	}()
	a := actor.New(actor.Options{
		Engine: in.eng, Capabilities: in.caps, Backend: in.eng.Backend(),
		Citrus: citrusSupervisor{in.parts.supervisor}, Controller: in.parts.supervisor.Client(), Tool: in.parts.tool,
		Profiles:      config.NewProfileStore(layout.ProfilesDir(), time.Now, rand.Reader),
		SettingsStore: config.NewSettingsStore(layout.SettingsFile()),
		GuardStore:    config.NewGuardStore(layout.GuardFile()),
		AgeKeys:       in.parts.ageKeys, Network: monitor, Packages: newPackageSource(), Updater: in.parts.updater,
		Bus: in.events, DaemonLog: in.books.daemon, CitrusLog: in.books.citrus, LogLevel: in.books.level,
		Settings: in.settings, ControllerSocket: layout.CitrusSocket(),
		Daemon: apiv1.DaemonInfo{Version: version, Commit: commit, APIVersion: apiv1.APIVersion, PID: os.Getpid(), StartedAt: time.Now().UTC()},
		Clock:  actor.SystemClock{}, Logger: d.logger.With("component", "actor"),
	})
	d.actorDone = make(chan struct{})
	go func() {
		a.Run(ctx)
		close(d.actorDone)
	}()
	return a
}
