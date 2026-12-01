package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Timeouts of the controller calls. A reload re-parses the whole config and
// may load providers; an upgrade downloads and verifies a release.
const (
	readyTimeout       = 2 * time.Second
	versionTimeout     = 3 * time.Second
	reloadTimeout      = 30 * time.Second
	connectionsTimeout = 5 * time.Second
	flushTimeout       = 5 * time.Second
	upgradeTimeout     = 10 * time.Minute
	idleConnTimeout    = 30 * time.Second
	maxIdleConns       = 2
	// maxErrorBody bounds what is read of an error response.
	maxErrorBody = 4 << 10
)

// controllerHost is the Host of requests over the unix socket; Citrus does
// not check it.
const controllerHost = "http://citrus"

// APIError is a non-2xx answer of the controller.
type APIError struct {
	Method, Path string
	Status       int
	Message      string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("citrus %s %s: %d %s", e.Method, e.Path, e.Status, e.Message)
}

// Client calls the Citrus controller over its owner-only unix socket with
// the bearer secret. It is safe for concurrent use; the secret changes with
// every core start.
type Client struct {
	http   *http.Client
	secret atomic.Pointer[string]
}

// NewClient returns a client of the controller at socketPath.
func NewClient(socketPath, secret string) *Client {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, "unix", socketPath)
		},
		MaxIdleConns:       maxIdleConns,
		IdleConnTimeout:    idleConnTimeout,
		DisableCompression: true,
	}
	c := &Client{http: &http.Client{Transport: transport}}
	c.SetSecret(secret)
	return c
}

// SetSecret switches to the secret of a newly started core.
func (c *Client) SetSecret(secret string) { c.secret.Store(&secret) }

// Secret is the controller secret of the current core (citrus.credentials).
func (c *Client) Secret() string { return *c.secret.Load() }

// Version is the answer of GET /version.
type Version struct {
	Version string `json:"version"`
	Core    string `json:"core"`
}

// Ready reports nil when GET /readyz answers 200.
func (c *Client) Ready(ctx context.Context) error {
	return c.call(ctx, readyTimeout, http.MethodGet, "/readyz", nil, nil)
}

// Version returns the core version; Core is "mihomo" for a core that does
// not name itself.
func (c *Client) Version(ctx context.Context) (Version, error) {
	var v Version
	if err := c.call(ctx, versionTimeout, http.MethodGet, "/version", nil, &v); err != nil {
		return Version{}, err
	}
	if v.Core == "" {
		v.Core = "mihomo"
	}
	return v, nil
}

// Reload makes Citrus re-read its -f file (an empty path means the config
// file it was started with) and apply it with force.
func (c *Client) Reload(ctx context.Context) error {
	return c.call(ctx, reloadTimeout, http.MethodPut, "/configs?force=true", map[string]string{"path": ""}, nil)
}

// CloseConnections closes every connection of the core.
func (c *Client) CloseConnections(ctx context.Context) error {
	return c.call(ctx, connectionsTimeout, http.MethodDelete, "/connections", nil, nil)
}

// FlushDNS empties the DNS cache and the fake-ip pool.
func (c *Client) FlushDNS(ctx context.Context) error {
	if err := c.call(ctx, flushTimeout, http.MethodPost, "/cache/dns/flush", nil, nil); err != nil {
		return err
	}
	return c.call(ctx, flushTimeout, http.MethodPost, "/cache/fakeip/flush", nil, nil)
}

// Upgrade asks Citrus to update itself (core, with the channel), the
// dashboard or the geodata. Citrus verifies what it downloads.
func (c *Client) Upgrade(ctx context.Context, target apiv1.CoreUpdateTarget, channel apiv1.CoreUpdateChannel) error {
	path := "/upgrade?channel=" + url.QueryEscape(string(channel))
	switch target {
	case apiv1.UpdateUI:
		path = "/upgrade/ui"
	case apiv1.UpdateGeo:
		path = "/upgrade/geo"
	}
	return c.call(ctx, upgradeTimeout, http.MethodPost, path, nil, nil)
}

// Events opens GET /events (newline-delimited JSON); the caller closes the
// body and ends the stream with ctx.
func (c *Client) Events(ctx context.Context) (io.ReadCloser, error) {
	req, err := c.request(ctx, http.MethodGet, "/events", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("citrus GET /events: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Join(apiError(req, resp), resp.Body.Close())
	}
	return resp.Body, nil
}

func (c *Client) call(ctx context.Context, timeout time.Duration, method, path string, body, out any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := c.request(ctx, method, path, body)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("citrus %s %s: %w", method, req.URL.Path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return apiError(req, resp)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("citrus %s %s: decode: %w", method, req.URL.Path, err)
	}
	return nil
}

func (c *Client) request(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode %s body: %w", path, err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, controllerHost+path, reader)
	if err != nil {
		return nil, fmt.Errorf("build %s %s: %w", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Secret())
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// apiError reads the {"message": ...} body Citrus answers errors with.
func apiError(req *http.Request, resp *http.Response) error {
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	message := strings.TrimSpace(string(raw))
	var parsed struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &parsed) == nil && parsed.Message != "" {
		message = parsed.Message
	}
	apiErr := &APIError{Method: req.Method, Path: req.URL.Path, Status: resp.StatusCode, Message: message}
	if err != nil {
		return errors.Join(apiErr, fmt.Errorf("read error body: %w", err))
	}
	return apiErr
}
