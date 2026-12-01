package ipc

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// HTTP limits shared by both servers.
const (
	readHeaderTimeout = 5 * time.Second
	idleTimeout       = 2 * time.Minute
	maxHeaderBytes    = 16 << 10
	adminSocketMode   = 0o600
	rootUID           = 0
)

// AdminServer serves the admin socket: only peers with uid 0 get a single
// byte read from them.
type AdminServer struct {
	listener net.Listener
	server   *http.Server
}

// ListenAdmin replaces a stale socket at path, listens, and restricts the
// socket to its owner before any connection is accepted. Requests live in
// base: when it ends, open event streams end with it.
func ListenAdmin(base context.Context, path string, creds PeerCredentials, d *Dispatcher, service Service, logger *slog.Logger) (*AdminServer, error) {
	if err := removeStaleSocket(path); err != nil {
		return nil, err
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", path, err)
	}
	if err := os.Chmod(path, adminSocketMode); err != nil {
		return nil, errors.Join(fmt.Errorf("chmod %s: %w", path, err), listener.Close())
	}
	mux := http.NewServeMux()
	mux.Handle("POST /rpc", rpcHandler(d, apiv1.ChannelAdmin, logger))
	mux.Handle("GET /events", ndjsonEvents(service, logger))
	return &AdminServer{
		listener: &rootOnlyListener{Listener: listener, creds: creds, logger: logger},
		server: &http.Server{
			Handler:           mux,
			ReadHeaderTimeout: readHeaderTimeout,
			IdleTimeout:       idleTimeout,
			MaxHeaderBytes:    maxHeaderBytes,
			ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelDebug),
			BaseContext:       func(net.Listener) context.Context { return base },
		},
	}, nil
}

// Serve accepts connections until Shutdown.
func (s *AdminServer) Serve() error {
	if err := s.server.Serve(s.listener); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("admin socket: %w", err)
	}
	return nil
}

// Shutdown stops accepting and waits for running requests.
func (s *AdminServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// removeStaleSocket deletes a socket left by a previous daemon; anything
// else at the path is an error rather than something to delete.
func removeStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if info.Mode().Type() != fs.ModeSocket {
		return fmt.Errorf("%s exists and is not a socket", path)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove stale socket: %w", err)
	}
	return nil
}

// rootOnlyListener closes every connection whose peer is not root before
// the HTTP server reads anything from it.
type rootOnlyListener struct {
	net.Listener
	creds  PeerCredentials
	logger *slog.Logger
}

func (l *rootOnlyListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		uid, err := l.creds.PeerUID(conn)
		if err == nil && uid == rootUID {
			return conn, nil
		}
		l.logger.Warn("refused an admin connection", "uid", uid, "error", err)
		if err := conn.Close(); err != nil {
			l.logger.Debug("close refused connection", "error", err)
		}
	}
}
