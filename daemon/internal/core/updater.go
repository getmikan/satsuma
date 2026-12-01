package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
)

const (
	// restartSettle is the pause after a successful core upgrade before the
	// readiness poll: Citrus answers first and re-executes itself right after.
	restartSettle = 2 * time.Second
	// restartReadyTimeout bounds the wait for the re-executed core.
	restartReadyTimeout = 60 * time.Second
	// rollbackTimeout bounds restoring the previous core and restarting it.
	rollbackTimeout = 60 * time.Second
)

// ErrUpdateBusy means an update is already running.
var ErrUpdateBusy = errors.New("an update is already running")

// upgrader is the part of the controller client the updater uses.
type upgrader interface {
	Upgrade(ctx context.Context, target apiv1.CoreUpdateTarget, channel apiv1.CoreUpdateChannel) error
	Ready(ctx context.Context) error
}

// Rollback puts the previous core back when an upgraded one never becomes
// ready.
type Rollback interface {
	// Restore copies the backup Citrus kept of the previous binary over the
	// binary.
	Restore() error
	// Restart runs the core again from its binary.
	Restart(ctx context.Context) error
}

// UpdaterOptions configure NewUpdater.
type UpdaterOptions struct {
	Client  upgrader
	Publish func(apiv1.CoreUpdateProgress)
	// OnDone runs after a successful update.
	OnDone   func(apiv1.CoreUpdateTarget)
	Rollback Rollback
	Redactor func() *logs.Redactor
	Logger   *slog.Logger
}

// Updater runs one core.update at a time in the background and reports its
// progress. Citrus downloads and verifies what it installs; the core
// replaces its binary and re-executes itself under the same pid.
type Updater struct {
	opts         UpdaterOptions
	settle       time.Duration
	readyTimeout time.Duration
	poll         time.Duration
	busy         atomic.Bool
}

// NewUpdater returns an idle updater.
func NewUpdater(opts UpdaterOptions) *Updater {
	return &Updater{opts: opts, settle: restartSettle, readyTimeout: restartReadyTimeout, poll: readyPoll}
}

// Start begins an update unless one is running.
func (u *Updater) Start(params apiv1.CoreUpdateParams) (apiv1.CoreUpdateResult, error) {
	if !u.busy.CompareAndSwap(false, true) {
		return apiv1.CoreUpdateResult{}, ErrUpdateBusy
	}
	go u.run(params)
	return apiv1.CoreUpdateResult{Started: true, Message: "update of " + string(params.Target) + " started"}, nil
}

func (u *Updater) run(params apiv1.CoreUpdateParams) {
	defer u.busy.Store(false)
	u.report(params.Target, apiv1.UpdateStarted, string(params.Channel))
	ctx, cancel := context.WithTimeout(context.Background(), upgradeTimeout+u.settle+u.readyTimeout)
	defer cancel()
	if err := u.opts.Client.Upgrade(ctx, params.Target, params.Channel); err != nil {
		u.report(params.Target, apiv1.UpdateFailed, err.Error())
		return
	}
	if params.Target == apiv1.UpdateCore {
		if err := u.waitRestarted(ctx); err != nil {
			u.rollBack(err)
			return
		}
	}
	u.report(params.Target, apiv1.UpdateDone, "")
	u.opts.OnDone(params.Target)
}

// rollBack restores the previous core after an upgraded one that did not
// come up, and reports the update as failed either way.
func (u *Updater) rollBack(cause error) {
	ctx, cancel := context.WithTimeout(context.Background(), rollbackTimeout)
	defer cancel()
	err := u.opts.Rollback.Restore()
	if err == nil {
		err = u.opts.Rollback.Restart(ctx)
	}
	message := fmt.Sprintf("the new core did not become ready (%v); ", cause)
	if err != nil {
		message += "the rollback failed: " + err.Error()
	} else {
		message += "rolled back to the previous core"
	}
	u.report(apiv1.UpdateCore, apiv1.UpdateFailed, message)
}

func (u *Updater) report(target apiv1.CoreUpdateTarget, state apiv1.CoreUpdateState, message string) {
	message = u.opts.Redactor().Redact(message)
	switch state {
	case apiv1.UpdateFailed:
		u.opts.Logger.Warn("update failed", "target", target, "error", message)
	case apiv1.UpdateDone:
		u.opts.Logger.Info("update done", "target", target)
	}
	u.opts.Publish(apiv1.CoreUpdateProgress{Target: target, State: state, Message: message})
}

func (u *Updater) waitRestarted(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, u.settle+u.readyTimeout)
	defer cancel()
	timer := time.NewTimer(u.settle)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return errors.Join(ErrNotReady, ctx.Err())
		case <-timer.C:
		}
		if u.opts.Client.Ready(ctx) == nil {
			return nil
		}
		timer.Reset(u.poll)
	}
}
