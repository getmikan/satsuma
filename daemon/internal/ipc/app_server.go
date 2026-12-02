package ipc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Binding the app port: the app only ever connects to DefaultAppPort, so the
// daemon listens nowhere else and retries while the port is busy.
const (
	appBindFirstRetry = time.Second
	appBindMaxRetry   = 30 * time.Second
)

// AppServer serves the app on loopback TCP, HTTP/1.1 and h2c on one port.
type AppServer struct {
	ctx    context.Context
	listen ListenFunc
	server *http.Server
}

// ListenFunc binds the app port; it returns an error only when ctx ends.
type ListenFunc func(ctx context.Context) (net.Listener, error)

// peerKey keys the peer of a connection in its context.
type peerKey struct{}

var errNoPeer = errors.New("the connection has no resolved peer")

// peer is the owner of the client socket, resolved once per connection.
type peer struct {
	uid uint32
	err error
}

func (p peer) limiterKey() string {
	if p.err != nil {
		return "unknown"
	}
	return strconv.FormatUint(uint64(p.uid), 10)
}

// ListenApp returns the ListenFunc of 127.0.0.1:DefaultAppPort. While the
// port is busy (a daemon that is still exiting) it logs and retries with
// backoff; it never falls back to another port, where the app would not
// look and a grant would point at whoever takes the old one.
func ListenApp(logger *slog.Logger) ListenFunc {
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiv1.DefaultAppPort))
	return func(ctx context.Context) (net.Listener, error) {
		return listenRetrying(ctx, addr, appBindFirstRetry, appBindMaxRetry, logger)
	}
}

func listenRetrying(ctx context.Context, addr string, first, limit time.Duration, logger *slog.Logger) (net.Listener, error) {
	var lc net.ListenConfig
	wait := first
	for retried := false; ; retried = true {
		listener, err := lc.Listen(ctx, "tcp4", addr)
		if err == nil {
			if retried {
				logger.Info("the app port is free again", "addr", addr)
			}
			return listener, nil
		}
		if ctx.Err() == nil {
			logger.Error("cannot listen on the app port; retrying", "addr", addr, "retry_in", wait, "error", err)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, fmt.Errorf("listen on the app port %s: %w", addr, ctx.Err())
		case <-timer.C:
		}
		wait = min(2*wait, limit)
	}
}

// AppServerOptions configure NewAppServer.
type AppServerOptions struct {
	// Context ends every request (and event stream) when it ends, and the
	// wait for the port.
	Context    context.Context
	Listen     ListenFunc
	Resolver   PeerResolver
	Tokens     *Tokens
	Dispatcher *Dispatcher
	Service    Service
	Logger     *slog.Logger
	Now        func() time.Time
}

// NewAppServer wires the handlers: every request needs the bearer token of
// an app whose uid owns the client socket.
func NewAppServer(opts AppServerOptions) *AppServer {
	auth := &appAuth{tokens: opts.Tokens, limiter: newFailureLimiter(opts.Now), logger: opts.Logger}
	mux := http.NewServeMux()
	mux.Handle("POST /rpc", auth.wrap(rpcHandler(opts.Dispatcher, apiv1.ChannelApp, opts.Logger)))
	mux.Handle("GET /events", auth.wrap(websocketEvents(opts.Service, opts.Logger)))
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	resolver := opts.Resolver
	server := &http.Server{
		Handler:           mux,
		Protocols:         &protocols,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(opts.Logger.Handler(), slog.LevelDebug),
		BaseContext:       func(net.Listener) context.Context { return opts.Context },
		ConnContext: func(ctx context.Context, conn net.Conn) context.Context {
			uid, err := resolver.PeerUID(conn.LocalAddr(), conn.RemoteAddr())
			return context.WithValue(ctx, peerKey{}, peer{uid: uid, err: err})
		},
	}
	return &AppServer{ctx: opts.Context, listen: opts.Listen, server: server}
}

// Serve binds the port, waiting while it is busy, and accepts connections
// until Shutdown. The daemon runs without the app port meanwhile; a context
// that ends first is not an error.
func (s *AppServer) Serve() error {
	listener, err := s.listen(s.ctx)
	if err != nil {
		if s.ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("app port: %w", err)
	}
	// After a Shutdown, Serve closes the listener and returns at once.
	if err := s.server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("app port: %w", err)
	}
	return nil
}

// Shutdown stops accepting and waits for running requests.
func (s *AppServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// appAuth checks the bearer token and the peer uid of every request.
type appAuth struct {
	tokens  *Tokens
	limiter *failureLimiter
	logger  *slog.Logger
}

func (a *appAuth) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, found := r.Context().Value(peerKey{}).(peer)
		if !found {
			p = peer{err: errNoPeer}
		}
		key := p.limiterKey()
		if a.limiter.Blocked(key) {
			unauthorized(w, a.logger)
			return
		}
		if !a.authorized(r, p) {
			a.limiter.Fail(key)
			if p.err != nil {
				a.logger.Warn("refused an app request", "peer", key, "path", r.URL.Path, "peer_error", p.err)
			} else {
				a.logger.Warn("refused an app request", "peer", key, "path", r.URL.Path)
			}
			unauthorized(w, a.logger)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// authorized requires a live token in the header, never in the URL, issued
// to the app id of the uid that owns the client socket.
func (a *appAuth) authorized(r *http.Request, p peer) bool {
	if r.URL.Query().Has("token") || p.err != nil {
		return false
	}
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	appID, valid := a.tokens.Verify(token)
	return valid && int(p.uid%netengine.PerUserRange) == appID
}
