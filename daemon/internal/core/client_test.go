package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

const testSecret = "test-secret-test-secret-test-secret-test-12"

type recordedRequest struct {
	Method, Path, Query, Body, Auth string
}

// controllerStub serves a controller on a unix socket and records requests.
type controllerStub struct {
	mu       sync.Mutex
	requests []recordedRequest
	status   int
}

func startControllerStub(t *testing.T) (*controllerStub, *Client) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "c.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	stub := &controllerStub{status: http.StatusNoContent}
	server := &http.Server{Handler: stub, ReadHeaderTimeout: time.Second}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
	}()
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Error(err)
		}
	})
	return stub, NewClient(path, testSecret)
}

func (s *controllerStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.requests = append(s.requests, recordedRequest{r.Method, r.URL.Path, r.URL.RawQuery, string(body), r.Header.Get("Authorization")})
	status := s.status
	s.mu.Unlock()
	switch {
	case r.URL.Path == "/version":
		_, err = io.WriteString(w, `{"meta":true,"version":"v1.0.0-beta.4"}`)
	case status >= http.StatusBadRequest:
		w.WriteHeader(status)
		_, err = io.WriteString(w, `{"message":"path is not subpath of home directory"}`)
	default:
		w.WriteHeader(status)
	}
	if err != nil {
		panic(err)
	}
}

func (s *controllerStub) recorded() []recordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]recordedRequest(nil), s.requests...)
}

func TestClientRequests(t *testing.T) {
	stub, client := startControllerStub(t)
	ctx := context.Background()
	if err := client.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.FlushDNS(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.CloseConnections(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.Upgrade(ctx, apiv1.UpdateCore, apiv1.ChannelMain); err != nil {
		t.Fatal(err)
	}
	if err := client.Upgrade(ctx, apiv1.UpdateUI, apiv1.ChannelRelease); err != nil {
		t.Fatal(err)
	}
	version, err := client.Version(ctx)
	if err != nil || version.Core != "mihomo" || version.Version != "v1.0.0-beta.4" {
		t.Fatalf("version %+v %v", version, err)
	}
	want := []recordedRequest{
		{"PUT", "/configs", "force=true", `{"path":""}`, "Bearer " + testSecret},
		{"POST", "/cache/dns/flush", "", "", "Bearer " + testSecret},
		{"POST", "/cache/fakeip/flush", "", "", "Bearer " + testSecret},
		{"DELETE", "/connections", "", "", "Bearer " + testSecret},
		{"POST", "/upgrade", "channel=main", "", "Bearer " + testSecret},
		{"POST", "/upgrade/ui", "", "", "Bearer " + testSecret},
		{"GET", "/version", "", "", "Bearer " + testSecret},
	}
	got := stub.recorded()
	if len(got) != len(want) {
		t.Fatalf("requests %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d: got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestClientReportsAPIErrors(t *testing.T) {
	stub, client := startControllerStub(t)
	stub.status = http.StatusBadRequest
	err := client.Reload(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest || apiErr.Message != "path is not subpath of home directory" {
		t.Fatalf("error = %v", err)
	}
	if err := NewClient(filepath.Join(t.TempDir(), "missing.sock"), testSecret).Ready(context.Background()); err == nil {
		t.Fatal("a missing socket must be an error")
	}
}

func TestEventStreamReconnectsAndForwards(t *testing.T) {
	var opens atomic.Int32
	sink := &eventSink{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream := eventStream{
		open: func(context.Context) (io.ReadCloser, error) {
			if opens.Add(1) == 1 {
				return nil, errors.New("socket not there yet")
			}
			return io.NopCloser(strings.NewReader("{\"type\":\"chain.health\",\"time\":\"2026-12-01T10:00:03Z\",\"data\":{\"alive\":false}}\nnot json\n")), nil
		},
		publish: sink.publish,
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	done := make(chan struct{})
	go func() {
		stream.run(ctx)
		close(done)
	}()
	waitFor(t, func() bool { return sink.count() >= 1 }, "an event after the reconnect")
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not stop with its context")
	}
	if e := sink.events[0]; e.Type != "chain.health" || string(e.Data) != `{"alive":false}` {
		t.Fatalf("event %+v", e)
	}
}

func TestDNSProbePacket(t *testing.T) {
	id, query, err := newProbeQuery()
	if err != nil {
		t.Fatal(err)
	}
	wantTail := "\x09localhost\x00\x00\x01\x00\x01"
	if len(query) != dnsHeaderLen+len(wantTail) || string(query[dnsHeaderLen:]) != wantTail {
		t.Fatalf("query %q", query)
	}
	answer := append([]byte(nil), query...)
	if err := checkProbeAnswer(answer, id); !errors.Is(err, errBadDNSAnswer) {
		t.Fatal("a query (QR unset) was accepted as an answer")
	}
	answer[2] |= 0x80
	if err := checkProbeAnswer(answer, id); err != nil {
		t.Fatal(err)
	}
	if err := checkProbeAnswer(answer, id+1); err == nil {
		t.Fatal("an answer with another id was accepted")
	}
	if err := checkProbeAnswer(answer[:5], id); err == nil {
		t.Fatal("a short packet was accepted")
	}
}

func TestLineWriter(t *testing.T) {
	var lines []string
	w := newLineWriter(func(s string) { lines = append(lines, s) })
	for _, chunk := range []string{"first\r\nsec", "ond\n\n", strings.Repeat("x", maxLogLine+3), "\ntail"} {
		if _, err := w.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}
	w.Flush()
	want := []string{"first", "second", strings.Repeat("x", maxLogLine), "xxx", "tail"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("lines %d: %q", len(lines), lines)
	}
}

func TestLimitedBuffer(t *testing.T) {
	b := &limitedBuffer{limit: 5}
	for _, chunk := range []string{"abc", "defg", "h"} {
		if n, err := b.Write([]byte(chunk)); err != nil || n != len(chunk) {
			t.Fatalf("write %q: %d %v", chunk, n, err)
		}
	}
	if b.String() != "abcde" || !b.truncated {
		t.Fatalf("buffer %q truncated=%v", b.String(), b.truncated)
	}
}
