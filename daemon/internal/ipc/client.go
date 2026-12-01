package ipc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"syscall"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// ErrDaemonNotRunning means nothing listens on the admin socket.
var ErrDaemonNotRunning = errors.New("satsumad is not running")

// maxResponseBody bounds a response read by the client.
const maxResponseBody = MaxBody

// AdminClient calls the daemon over the admin socket (satsumad ctl,
// auth-issue, diag, the WebUI through ctl).
type AdminClient struct {
	http   *http.Client
	nextID atomic.Int64
}

// NewAdminClient returns a client of the socket at path.
func NewAdminClient(path string) *AdminClient {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, "unix", path)
		},
		DisableCompression: true,
	}
	return &AdminClient{http: &http.Client{Transport: transport}}
}

// Call runs method with params (nil for none) and returns the raw result. A
// JSON-RPC error is returned as *apiv1.Error.
func (c *AdminClient) Call(ctx context.Context, method string, params json.RawMessage) (json.RawMessage, error) {
	req := apiv1.Request{JSONRPC: apiv1.JSONRPCVersion, ID: c.nextID.Add(1), Method: method, Params: params}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://satsumad/rpc", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, dialError(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	var rpcResp apiv1.Response
	if err := json.Unmarshal(raw, &rpcResp); err != nil {
		return nil, fmt.Errorf("decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	if rpcResp.Error != nil {
		return nil, rpcResp.Error
	}
	return rpcResp.Result, nil
}

// dialError maps "nobody listens" to ErrDaemonNotRunning; root reaching the
// socket is assumed, so everything else is reported as is.
func dialError(err error) error {
	if errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("%w: %w", ErrDaemonNotRunning, err)
	}
	return fmt.Errorf("call satsumad: %w", err)
}
