package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core/logs"
)

type fakeLinks struct {
	mu      sync.Mutex
	removed []string
}

func (f *fakeLinks) RemoveLink(name string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removed = append(f.removed, name)
	return true, nil
}

type eventSink struct {
	mu     sync.Mutex
	events []apiv1.CitrusEvent
}

func (s *eventSink) publish(e apiv1.CitrusEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}

func (s *eventSink) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}

type supervisorFixture struct {
	sup    *Supervisor
	layout config.Layout
	log    *logs.Book
	events *eventSink
	// secrets are the ones OnSecret saw, in order; only the test goroutine
	// starts cores, so no lock is needed.
	secrets []string
}

// newSupervisorFixture lays out a root with the test binary as bin/citrus.
// The supervisor runs the core with uid 0 and gid 3005, so it needs root.
func newSupervisorFixture(t *testing.T, behavior string) *supervisorFixture {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("starting the core with its credentials needs root")
	}
	// A short root keeps the unix socket path under the sun_path limit.
	root, err := os.MkdirTemp("/tmp", "sat")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(root); err != nil {
			t.Error(err)
		}
	})
	layout := config.NewLayout(root)
	if err := config.EnsureLayout(layout, func(string, int, int) error { return nil }); err != nil {
		t.Fatal(err)
	}
	copyTestBinary(t, layout.CitrusBin())
	dnsAddr := freeUDPAddr(t)
	runtime := fmt.Sprintf("behavior: %s\ndns:\n  listen: %s\n", behavior, dnsAddr)
	book := logs.NewBook(logs.NewRing(100), nil)
	events := &eventSink{}
	fx := supervisorFixture{layout: layout, log: book, events: events}
	sup := NewSupervisor(Options{
		Layout: layout, AgeKey: config.NewAgeKeyStore(layout.AgeKey()),
		CitrusLog: book, PublishEvent: events.publish, Links: &fakeLinks{},
		Chown: os.Chown, OnSecret: func(s string) { fx.secrets = append(fx.secrets, s) },
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: time.Now,
		ReadyTimeout: 5 * time.Second, StopGrace: time.Second,
	})
	sup.dnsAddr = dnsAddr
	if err := sup.WriteRuntime([]byte(runtime)); err != nil {
		t.Fatal(err)
	}
	fx.sup = sup
	return &fx
}

func copyTestBinary(t *testing.T, dst string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, raw, 0o700); err != nil {
		t.Fatal(err)
	}
}

func freeUDPAddr(t *testing.T) string {
	t.Helper()
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := conn.LocalAddr().String()
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

func TestSupervisorStartAndStop(t *testing.T) {
	fx := newSupervisorFixture(t, "ready")
	ctx := context.Background()
	inst, err := fx.sup.Start(ctx)
	if err != nil {
		t.Fatalf("start: %v\n%v", err, fx.log.Tail(20))
	}
	if inst.Version().Version != "v1.0.0-test" || inst.Version().Core != "citrus" {
		t.Fatalf("version %+v", inst.Version())
	}
	pid, err := os.ReadFile(fx.layout.CitrusPIDFile())
	if err != nil || strings.TrimSpace(string(pid)) != strconv.Itoa(inst.PID()) {
		t.Fatalf("pid file %q %v", pid, err)
	}
	waitFor(t, func() bool { return fx.events.count() > 0 }, "the event stream to deliver")
	if err := fx.sup.CloseConnections(ctx); err == nil {
		t.Fatal("the fake has no DELETE /connections; the error must surface")
	}
	if err := fx.sup.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-inst.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the core is still running after Stop")
	}
	if _, err := os.Stat(fx.layout.CitrusPIDFile()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pid file left behind: %v", err)
	}
	if lines := fx.log.Tail(10); len(lines) == 0 || lines[0].Message != "fake citrus ready" {
		t.Fatalf("citrus log %v", lines)
	}
	if err := fx.sup.Reload(ctx); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("reload after stop: %v", err)
	}
}

// SAT-003: a secret that leaked from one core must not open the next one.
func TestSupervisorRotatesTheSecretOnEveryStart(t *testing.T) {
	fx := newSupervisorFixture(t, "ready")
	ctx := context.Background()
	for range 2 {
		if _, err := fx.sup.Start(ctx); err != nil {
			t.Fatalf("start: %v\n%v", err, fx.log.Tail(20))
		}
		stored, err := os.ReadFile(fx.layout.CitrusSecret())
		if err != nil {
			t.Fatal(err)
		}
		current := fx.secrets[len(fx.secrets)-1]
		if string(stored) != current || fx.sup.Client().Secret() != current {
			t.Fatal("the client, the file and OnSecret must agree on the current secret")
		}
		// The fake core checks the bearer against the file it read at start.
		if _, err := fx.sup.Client().Version(ctx); err != nil {
			t.Fatalf("the current secret was refused: %v", err)
		}
		if err := fx.sup.Stop(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(fx.secrets) != 2 || fx.secrets[0] == fx.secrets[1] {
		t.Fatalf("expected two different secrets, got %d", len(fx.secrets))
	}
}

func TestSupervisorStartReportsCrash(t *testing.T) {
	fx := newSupervisorFixture(t, "crash")
	_, err := fx.sup.Start(context.Background())
	var exited *ExitedError
	if !errors.As(err, &exited) || exited.Exit.Status != "exit status 3" {
		t.Fatalf("error = %v, want ExitedError with exit status 3", err)
	}
	if lines := fx.log.Tail(10); !containsMessage(lines, "panic: fake crash") {
		t.Fatalf("stderr not logged: %v", lines)
	}
}

func TestSupervisorStartTimesOutAndKills(t *testing.T) {
	fx := newSupervisorFixture(t, "never-ready")
	fx.sup.readyTimeout = 700 * time.Millisecond
	_, err := fx.sup.Start(context.Background())
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("error = %v, want ErrNotReady", err)
	}
	if fx.sup.current != nil {
		t.Fatal("a core that never became ready is still tracked")
	}
}

func TestSupervisorStopKillsAfterGrace(t *testing.T) {
	fx := newSupervisorFixture(t, "ignore-term")
	fx.sup.dnsAddr = "127.0.0.1:1" // never answers: Start must fail and kill it
	fx.sup.readyTimeout = 500 * time.Millisecond
	started := time.Now()
	if _, err := fx.sup.Start(context.Background()); !errors.Is(err, ErrNotReady) {
		t.Fatalf("error = %v", err)
	}
	if elapsed := time.Since(started); elapsed < fx.sup.stopGrace {
		t.Fatalf("SIGKILL came before the grace period: %s", elapsed)
	}
}

func TestSupervisorSpawnError(t *testing.T) {
	fx := newSupervisorFixture(t, "ready")
	if err := os.Remove(fx.layout.CitrusBin()); err != nil {
		t.Fatal(err)
	}
	var spawn *SpawnError
	if _, err := fx.sup.Start(context.Background()); !errors.As(err, &spawn) {
		t.Fatalf("error = %v, want SpawnError", err)
	}
}

func TestOrphanFinder(t *testing.T) {
	proc := t.TempDir()
	dir := t.TempDir()
	finder := orphanFinder{procRoot: proc, pidFile: filepath.Join(dir, "citrus.pid"), binary: "/data/adb/satsuma/bin/citrus", config: "/data/adb/satsuma/run/runtime.yaml"}
	makeProc := func(pid int, exe string, args ...string) {
		pdir := filepath.Join(proc, strconv.Itoa(pid))
		if err := os.MkdirAll(pdir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(exe, filepath.Join(pdir, "exe")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pdir, "cmdline"), []byte(strings.Join(args, "\x00")+"\x00"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	makeProc(4290, "/data/adb/satsuma/bin/citrus (deleted)", "/data/adb/satsuma/bin/citrus", "-d", "/data/adb/satsuma/citrus", "-f", "/data/adb/satsuma/run/runtime.yaml")
	makeProc(4291, "/system/bin/toybox", "sleep", "-f", "/data/adb/satsuma/run/runtime.yaml")
	makeProc(4292, "/data/adb/satsuma/bin/citrus", "/data/adb/satsuma/bin/citrus", "-t", "-f", "/tmp/other.yaml")

	if _, ok, err := finder.find(); ok || err != nil {
		t.Fatalf("no pid file: ok=%v err=%v", ok, err)
	}
	for pid, want := range map[int]bool{4290: true, 4291: false, 4292: false, 4293: false} {
		if err := os.WriteFile(finder.pidFile, []byte(strconv.Itoa(pid)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		got, ok, err := finder.find()
		if err != nil || got != pid || ok != want {
			t.Errorf("pid %d: got %d ours=%v err=%v, want ours=%v", pid, got, ok, err, want)
		}
	}
}

func containsMessage(lines []apiv1.LogLine, msg string) bool {
	for _, l := range lines {
		if l.Message == msg {
			return true
		}
	}
	return false
}

func waitFor(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
