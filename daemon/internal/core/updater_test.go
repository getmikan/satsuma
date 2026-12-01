package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
)

type fakeUpgrader struct {
	err error
	// readyAt is the Ready call that first succeeds; 0 never succeeds.
	readyAt atomic.Int32
	calls   atomic.Int32
}

func (f *fakeUpgrader) Upgrade(context.Context, apiv1.CoreUpdateTarget, apiv1.CoreUpdateChannel) error {
	return f.err
}

func (f *fakeUpgrader) Ready(context.Context) error {
	call := f.calls.Add(1)
	if at := f.readyAt.Load(); at == 0 || call < at {
		return errors.New("restarting")
	}
	return nil
}

type fakeRollback struct {
	restored, restarted atomic.Int32
}

func (r *fakeRollback) Restore() error {
	r.restored.Add(1)
	return nil
}

func (r *fakeRollback) Restart(context.Context) error {
	r.restarted.Add(1)
	return nil
}

// progressLog records progress and signals the first terminal state.
type progressLog struct {
	mu       sync.Mutex
	progress []apiv1.CoreUpdateProgress
	finished chan struct{}
	once     sync.Once
}

func (p *progressLog) publish(progress apiv1.CoreUpdateProgress) {
	p.mu.Lock()
	p.progress = append(p.progress, progress)
	p.mu.Unlock()
	if progress.State != apiv1.UpdateStarted {
		p.once.Do(func() { close(p.finished) })
	}
}

func (p *progressLog) wait(t *testing.T) []apiv1.CoreUpdateProgress {
	t.Helper()
	select {
	case <-p.finished:
	case <-time.After(5 * time.Second):
		t.Fatal("the update did not finish")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]apiv1.CoreUpdateProgress(nil), p.progress...)
}

func newTestUpdater(client upgrader, rollback Rollback, log *progressLog) *Updater {
	u := NewUpdater(UpdaterOptions{
		Client: client, Publish: log.publish, OnDone: func(apiv1.CoreUpdateTarget) {}, Rollback: rollback,
		Redactor: func() *logs.Redactor { return logs.NewRedactor() },
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	u.settle = time.Millisecond
	u.poll = time.Millisecond
	u.readyTimeout = 300 * time.Millisecond
	return u
}

func TestUpdater(t *testing.T) {
	for name, tt := range map[string]struct {
		err   error
		state apiv1.CoreUpdateState
	}{
		"done":   {nil, apiv1.UpdateDone},
		"failed": {errors.New("signature of https://example.com/x?sig=abc invalid"), apiv1.UpdateFailed},
	} {
		t.Run(name, func(t *testing.T) {
			client := &fakeUpgrader{err: tt.err}
			client.readyAt.Store(3)
			log := &progressLog{finished: make(chan struct{})}
			rollback := &fakeRollback{}
			updater := newTestUpdater(client, rollback, log)
			if _, err := updater.Start(apiv1.CoreUpdateParams{Target: apiv1.UpdateCore, Channel: apiv1.ChannelRelease}); err != nil {
				t.Fatal(err)
			}
			if _, err := updater.Start(apiv1.CoreUpdateParams{Target: apiv1.UpdateGeo}); !errors.Is(err, ErrUpdateBusy) {
				t.Fatalf("second update: %v", err)
			}
			progress := log.wait(t)
			last := progress[len(progress)-1]
			if progress[0].State != apiv1.UpdateStarted || last.State != tt.state {
				t.Fatalf("progress %+v", progress)
			}
			if strings.Contains(last.Message, "sig=abc") {
				t.Fatalf("a URL leaked into the progress: %q", last.Message)
			}
			if rollback.restored.Load() != 0 {
				t.Fatal("a core that came up or never installed was rolled back")
			}
		})
	}
}

// SAT-016: an installed core that never becomes ready is replaced by the
// previous one and the core restarted.
func TestUpdaterRollsBackACoreThatNeverBecomesReady(t *testing.T) {
	client := &fakeUpgrader{} // Upgrade succeeds, Ready never does
	log := &progressLog{finished: make(chan struct{})}
	rollback := &fakeRollback{}
	updater := newTestUpdater(client, rollback, log)
	if _, err := updater.Start(apiv1.CoreUpdateParams{Target: apiv1.UpdateCore, Channel: apiv1.ChannelRelease}); err != nil {
		t.Fatal(err)
	}
	progress := log.wait(t)
	last := progress[len(progress)-1]
	if last.State != apiv1.UpdateFailed || !strings.Contains(last.Message, "rolled back") {
		t.Fatalf("final progress %+v", last)
	}
	if rollback.restored.Load() != 1 || rollback.restarted.Load() != 1 {
		t.Fatalf("restored %d, restarted %d", rollback.restored.Load(), rollback.restarted.Load())
	}
}

func TestBinaryRollbackRestoresTheBackup(t *testing.T) {
	layout := config.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.BinDir()+"/citrus-backup", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.CitrusBackup(), []byte("previous core"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.CitrusBin(), []byte("broken new core"), 0o700); err != nil {
		t.Fatal(err)
	}
	restarted := false
	rollback := BinaryRollback{Layout: layout, RestartCore: func(context.Context) error { restarted = true; return nil }}
	if err := rollback.Restore(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(layout.CitrusBin())
	if err != nil || string(got) != "previous core" {
		t.Fatalf("binary %q %v", got, err)
	}
	if info, err := os.Stat(layout.CitrusBin()); err != nil || info.Mode().Perm() != binaryMode {
		t.Fatalf("mode %v %v", info.Mode(), err)
	}
	if err := rollback.Restart(context.Background()); err != nil || !restarted {
		t.Fatalf("restart %v %v", restarted, err)
	}
	if err := os.Remove(layout.CitrusBackup()); err != nil {
		t.Fatal(err)
	}
	if err := rollback.Restore(); err == nil {
		t.Fatal("a missing backup must be an error")
	}
}
