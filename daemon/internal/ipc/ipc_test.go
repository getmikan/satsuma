package ipc

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

const telegramUID = 1010321 // user 10, app id 10321

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// testClock is shared with the server goroutines.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type servers struct {
	service  *fakeService
	tokens   *Tokens
	resolver *fakeResolver
	app      *AppServer
	appPort  int
	appURL   string
	admin    string
	clock    *testClock
}

// startServers runs both servers; creds decides who the admin socket sees.
func startServers(t *testing.T, creds PeerCredentials) *servers {
	t.Helper()
	s := &servers{service: newFakeService(), resolver: &fakeResolver{}, clock: &testClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}}
	clock := s.clock.Now
	s.tokens = NewTokens(clock, rand.Reader)
	s.resolver.uid.Store(telegramUID)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.appPort = listener.Addr().(*net.TCPAddr).Port
	dispatcher := NewDispatcher(s.service, s.tokens, func() int { return s.appPort }, discardLogger())
	s.app = NewAppServer(AppServerOptions{
		Context: context.Background(), Listen: func(context.Context) (net.Listener, error) { return listener, nil },
		Resolver: s.resolver, Tokens: s.tokens, Dispatcher: dispatcher, Service: s.service, Logger: discardLogger(), Now: clock,
	})
	s.appURL = "http://" + listener.Addr().String()
	s.admin = filepath.Join(t.TempDir(), "admin.sock")
	admin, err := ListenAdmin(context.Background(), s.admin, creds, dispatcher, s.service, discardLogger())
	if err != nil {
		t.Fatal(err)
	}
	for _, serve := range []func() error{s.app.Serve, admin.Serve} {
		go func() {
			if err := serve(); err != nil {
				t.Error(err)
			}
		}()
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := errors.Join(s.app.Shutdown(ctx), admin.Shutdown(ctx)); err != nil {
			t.Error(err)
		}
	})
	return s
}

// grant issues a token over the admin socket like "satsumad auth-issue".
func (s *servers) grant(t *testing.T) apiv1.AuthGrant {
	t.Helper()
	raw, err := NewAdminClient(s.admin).Call(context.Background(), apiv1.MethodAuthIssue, json.RawMessage(`{"package":"org.getmikan.satsuma"}`))
	if err != nil {
		t.Fatal(err)
	}
	var g apiv1.AuthGrant
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

// post sends one request on a new connection: the peer uid is resolved
// once per connection, so reusing one would hide a changed owner.
func (s *servers) post(t *testing.T, token, url string, body string) (int, apiv1.Response) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out apiv1.Response
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode (HTTP %d): %v", resp.StatusCode, err)
	}
	return resp.StatusCode, out
}

func statusRequest(id int) string {
	return `{"jsonrpc":"2.0","id":` + strconv.Itoa(id) + `,"method":"daemon.status"}`
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func assertUnauthorized(t *testing.T, code int, resp apiv1.Response) {
	t.Helper()
	if code != http.StatusUnauthorized || resp.ID != nil || resp.Error == nil || resp.Error.Code != apiv1.CodeUnauthorized {
		t.Fatalf("HTTP %d %+v, want 401 with -32001 and id null", code, resp)
	}
}

func TestAppAcceptsTheGrantedApp(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	g := s.grant(t)
	if g.AppID != 10321 || g.Port != s.appPort || !apiv1.TokenRE.MatchString(g.Token) || !g.ExpiresAt.Equal(s.clock.Now().Add(TokenTTL)) {
		t.Fatalf("grant %+v", g)
	}
	code, resp := s.post(t, g.Token, s.appURL+"/rpc", statusRequest(7))
	if code != http.StatusOK || resp.Error != nil || *resp.ID != 7 {
		t.Fatalf("HTTP %d %+v", code, resp)
	}
}

func TestAppRefusals(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	g := s.grant(t)
	t.Run("no token", func(t *testing.T) {
		code, resp := s.post(t, "", s.appURL+"/rpc", statusRequest(1))
		assertUnauthorized(t, code, resp)
	})
	t.Run("wrong token", func(t *testing.T) {
		code, resp := s.post(t, strings.Repeat("A", 43), s.appURL+"/rpc", statusRequest(1))
		assertUnauthorized(t, code, resp)
	})
	t.Run("token in the query", func(t *testing.T) {
		code, resp := s.post(t, "", s.appURL+"/rpc?token="+g.Token, statusRequest(1))
		assertUnauthorized(t, code, resp)
	})
	t.Run("token in the query next to the header", func(t *testing.T) {
		code, resp := s.post(t, g.Token, s.appURL+"/rpc?token="+g.Token, statusRequest(1))
		assertUnauthorized(t, code, resp)
	})
	t.Run("socket owned by another app", func(t *testing.T) {
		s.resolver.uid.Store(10999)
		defer s.resolver.uid.Store(telegramUID)
		code, resp := s.post(t, g.Token, s.appURL+"/rpc", statusRequest(1))
		assertUnauthorized(t, code, resp)
	})
	t.Run("auth.issue over tcp", func(t *testing.T) {
		code, resp := s.post(t, g.Token, s.appURL+"/rpc", `{"jsonrpc":"2.0","id":3,"method":"auth.issue","params":{"package":"org.getmikan.satsuma"}}`)
		if code != http.StatusOK || resp.Error == nil || resp.Error.Code != apiv1.CodeForbidden || *resp.ID != 3 {
			t.Fatalf("HTTP %d %+v", code, resp)
		}
	})
	t.Run("expired token", func(t *testing.T) {
		s.clock.Advance(TokenTTL)
		defer s.clock.Advance(-TokenTTL)
		code, resp := s.post(t, g.Token, s.appURL+"/rpc", statusRequest(1))
		assertUnauthorized(t, code, resp)
	})
}

func TestAppRateLimitsFailures(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	g := s.grant(t)
	for range failureLimit {
		s.post(t, strings.Repeat("B", 43), s.appURL+"/rpc", statusRequest(1))
	}
	code, resp := s.post(t, g.Token, s.appURL+"/rpc", statusRequest(1))
	assertUnauthorized(t, code, resp)
	s.clock.Advance(blockDuration + time.Second)
	if code, resp := s.post(t, g.Token, s.appURL+"/rpc", statusRequest(1)); code != http.StatusOK {
		t.Fatalf("still blocked after the block: %d %+v", code, resp)
	}
}

func TestAppRejectsLargeBodies(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	g := s.grant(t)
	body := `{"jsonrpc":"2.0","id":1,"method":"profiles.validate","params":{"content":"` + strings.Repeat("x", MaxBody) + `"}}`
	code, resp := s.post(t, g.Token, s.appURL+"/rpc", body)
	if code != http.StatusRequestEntityTooLarge || resp.Error == nil || resp.Error.Code != apiv1.CodeInvalidRequest {
		t.Fatalf("HTTP %d %+v", code, resp.Error)
	}
}

func TestAppSpeaksH2C(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	g := s.grant(t)
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	client := &http.Client{Transport: &http.Transport{Protocols: &protocols}}
	req := must(http.NewRequest(http.MethodPost, s.appURL+"/rpc", strings.NewReader(statusRequest(5))))
	req.Header.Set("Authorization", "Bearer "+g.Token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.ProtoMajor != 2 || resp.StatusCode != http.StatusOK {
		t.Fatalf("proto %s status %d", resp.Proto, resp.StatusCode)
	}
}

func TestAppEventsOverWebSocket(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	g := s.grant(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, resp, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(s.appURL, "http")+"/events", nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a websocket without the header must get 401: %v %v", resp, err)
	}
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(s.appURL, "http")+"/events?types=log", &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": []string{"Bearer " + g.Token}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.CloseNow(); err != nil {
			t.Log(err)
		}
	}()
	s.service.events <- apiv1.Event{Type: apiv1.EventLog, Time: s.clock.Now(), Data: json.RawMessage(`{"message":"hi"}`)}
	_, raw, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"type":"log"`)) {
		t.Fatalf("event %s", raw)
	}
}

func TestAdminRefusesNonRootPeers(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 2000})
	_, err := NewAdminClient(s.admin).Call(context.Background(), apiv1.MethodDaemonStatus, nil)
	if err == nil {
		t.Fatal("a shell-uid peer got an answer from the admin socket")
	}
	info, err := os.Stat(s.admin)
	if err != nil || info.Mode().Perm() != adminSocketMode {
		t.Fatalf("admin socket mode %v %v", info.Mode(), err)
	}
}

func TestAdminReportsNotRunning(t *testing.T) {
	_, err := NewAdminClient(filepath.Join(t.TempDir(), "none.sock")).Call(context.Background(), apiv1.MethodDaemonStatus, nil)
	if !errors.Is(err, ErrDaemonNotRunning) {
		t.Fatalf("error %v", err)
	}
}

func TestAdminEventsAreNDJSON(t *testing.T) {
	s := startServers(t, fakeCreds{uid: 0})
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", s.admin)
	}}}
	resp, err := client.Get("http://satsumad/events?types=status.changed")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "application/x-ndjson" {
		t.Fatalf("content type %q", ct)
	}
	s.service.events <- apiv1.Event{Type: apiv1.EventStatusChanged, Time: s.clock.Now(), Data: json.RawMessage(`{}`)}
	line, err := readLine(resp.Body)
	if err != nil || !strings.Contains(line, `"type":"status.changed"`) {
		t.Fatalf("line %q %v", line, err)
	}
	bad, err := client.Get("http://satsumad/events?types=nope")
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Body.Close()
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown type answered %d", bad.StatusCode)
	}
}

func readLine(r io.Reader) (string, error) {
	var line []byte
	buf := make([]byte, 1)
	for {
		if _, err := r.Read(buf); err != nil {
			return string(line), err
		}
		if buf[0] == '\n' {
			return string(line), nil
		}
		line = append(line, buf[0])
	}
}
