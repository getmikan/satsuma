package ipc

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net"
	"strconv"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// countingHandler counts the records logged, from any goroutine.
type countingHandler struct {
	slog.Handler
	records *atomic.Int32
}

func (h countingHandler) Handle(ctx context.Context, r slog.Record) error {
	h.records.Add(1)
	return h.Handler.Handle(ctx, r)
}

func countingLogger() (*slog.Logger, *atomic.Int32) {
	records := new(atomic.Int32)
	return slog.New(countingHandler{Handler: discardLogger().Handler(), records: records}), records
}

// occupy holds a loopback port the way a daemon that is still exiting does.
func occupy(t *testing.T, addr string) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

// TestListenRetryingWaitsForThePort: while the port is busy the bind is
// logged and retried on that port only; once it is free it is taken.
func TestListenRetryingWaitsForThePort(t *testing.T) {
	busy := occupy(t, "127.0.0.1:0")
	addr := busy.Addr().String()
	logger, retries := countingLogger()
	type result struct {
		listener net.Listener
		err      error
	}
	done := make(chan result, 1)
	go func() {
		listener, err := listenRetrying(context.Background(), addr, time.Millisecond, 4*time.Millisecond, logger)
		done <- result{listener, err}
	}()
	deadline := time.Now().Add(5 * time.Second)
	for retries.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatal("the busy port was not retried")
		}
		time.Sleep(time.Millisecond)
	}
	select {
	case r := <-done:
		t.Fatalf("returned while the port was busy: %v %v", r.listener, r.err)
	default:
	}
	if err := busy.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatal(r.err)
		}
		defer r.listener.Close()
		if got := r.listener.Addr().String(); got != addr {
			t.Fatalf("listening on %s, want %s", got, addr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the freed port was not taken")
	}
}

// TestListenAppNeverFallsBack: with the app port taken, ListenApp keeps
// waiting for it until the context ends, and listens nowhere else.
func TestListenAppNeverFallsBack(t *testing.T) {
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiv1.DefaultAppPort))
	busy, err := net.Listen("tcp4", addr)
	if errors.Is(err, syscall.EACCES) {
		t.Skip("binding a port below 1024 needs root")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	listener, err := ListenApp(discardLogger())(ctx)
	if err == nil {
		listener.Close()
		t.Fatalf("listening on %s while the app port is taken", listener.Addr())
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error %v, want the context's", err)
	}
}

// TestAppServerShutdownBeforeTheBind: a daemon stopping while it waits for
// the port ends Serve without an error and leaves no listener behind.
func TestAppServerShutdownBeforeTheBind(t *testing.T) {
	listener := occupy(t, "127.0.0.1:0")
	bound := make(chan struct{})
	app := newAppServerListening(context.Background(), func(context.Context) (net.Listener, error) {
		<-bound
		return listener, nil
	})
	served := make(chan error, 1)
	go func() { served <- app.Serve() }()
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	close(bound)
	if err := <-served; err != nil {
		t.Fatalf("serve after shutdown: %v", err)
	}
	if conn, err := net.Dial("tcp4", listener.Addr().String()); err == nil {
		conn.Close()
		t.Fatal("the port bound after the shutdown is still open")
	}
}

// TestAppServerContextEndsTheWait: a context that ends before the port is
// free is not an error.
func TestAppServerContextEndsTheWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	app := newAppServerListening(ctx, func(ctx context.Context) (net.Listener, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	served := make(chan error, 1)
	go func() { served <- app.Serve() }()
	cancel()
	if err := <-served; err != nil {
		t.Fatalf("serve: %v", err)
	}
}

func newAppServerListening(ctx context.Context, listen ListenFunc) *AppServer {
	service := newFakeService()
	tokens := NewTokens(time.Now, rand.Reader)
	return NewAppServer(AppServerOptions{
		Context: ctx, Listen: listen, Resolver: &fakeResolver{}, Tokens: tokens,
		Dispatcher: NewDispatcher(service, tokens, func() int { return apiv1.DefaultAppPort }, discardLogger()),
		Service:    service, Logger: discardLogger(), Now: time.Now,
	})
}
