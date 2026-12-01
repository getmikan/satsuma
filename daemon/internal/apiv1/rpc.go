package apiv1

import (
	"encoding/json"
	"fmt"
	"time"
)

// JSONRPCVersion is the only accepted value of the jsonrpc member.
const JSONRPCVersion = "2.0"

// Method names.
const (
	MethodDaemonStatus        = "daemon.status"
	MethodProxyStart          = "proxy.start"
	MethodProxyStop           = "proxy.stop"
	MethodProxyRestart        = "proxy.restart"
	MethodSettingsGet         = "settings.get"
	MethodSettingsUpdate      = "settings.update"
	MethodProfilesList        = "profiles.list"
	MethodProfilesGet         = "profiles.get"
	MethodProfilesPut         = "profiles.put"
	MethodProfilesDelete      = "profiles.delete"
	MethodProfilesActivate    = "profiles.activate"
	MethodProfilesValidate    = "profiles.validate"
	MethodAppsList            = "apps.list"
	MethodNetworkSnapshot     = "network.snapshot"
	MethodNetworkReport       = "network.report"
	MethodGuardStatus         = "guard.status"
	MethodDNSFlush            = "dns.flush"
	MethodConnectionsCloseAll = "connections.close_all"
	MethodLogsTail            = "logs.tail"
	MethodCitrusCredentials   = "citrus.credentials"
	MethodCoreUpdate          = "core.update"
	MethodSecretsSetAgeKey    = "secrets.set_age_key"
	MethodAuthIssue           = "auth.issue"
	MethodAuthRevokeAll       = "auth.revoke_all"
)

// Channel is the transport a request arrived on.
type Channel uint8

const (
	// ChannelAdmin is the unix socket admin.sock (peer uid 0).
	ChannelAdmin Channel = iota + 1
	// ChannelApp is the loopback TCP port with a bearer token.
	ChannelApp
)

// Methods lists every method of the contract.
var Methods = []string{
	MethodDaemonStatus, MethodProxyStart, MethodProxyStop, MethodProxyRestart,
	MethodSettingsGet, MethodSettingsUpdate,
	MethodProfilesList, MethodProfilesGet, MethodProfilesPut, MethodProfilesDelete, MethodProfilesActivate, MethodProfilesValidate,
	MethodAppsList, MethodNetworkSnapshot, MethodNetworkReport, MethodGuardStatus,
	MethodDNSFlush, MethodConnectionsCloseAll, MethodLogsTail, MethodCitrusCredentials,
	MethodCoreUpdate, MethodSecretsSetAgeKey, MethodAuthIssue, MethodAuthRevokeAll,
}

// AllowedOn reports whether method may be called on channel. auth.* is
// admin-only; unknown methods are allowed here and rejected by dispatch
// with CodeMethodNotFound.
func AllowedOn(method string, ch Channel) bool {
	switch method {
	case MethodAuthIssue, MethodAuthRevokeAll:
		return ch == ChannelAdmin
	}
	return ch == ChannelAdmin || ch == ChannelApp
}

// Error codes.
const (
	CodeParseError        = -32700
	CodeInvalidRequest    = -32600
	CodeMethodNotFound    = -32601
	CodeInvalidParams     = -32602
	CodeInternalError     = -32603
	CodeUnauthorized      = -32001
	CodeForbidden         = -32002
	CodeConflict          = -32010
	CodeBusy              = -32011
	CodeInvalidState      = -32012
	CodeCitrusUnavailable = -32020
	CodeConfigInvalid     = -32021
	CodeNotFound          = -32030
	CodeUnsupported       = -32040
)

// Request is a JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response is a JSON-RPC 2.0 response. ID is nil when the request could not
// be read or was refused before parsing (auth failures).
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// ErrorData is the optional data member of Error.
type ErrorData struct {
	Reason   string `json:"reason,omitempty"`
	Revision int64  `json:"revision,omitempty"`
	Output   string `json:"output,omitempty"`
}

// Error is a JSON-RPC error; it implements error so handlers can return it.
type Error struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    *ErrorData `json:"data,omitempty"`
}

func (e *Error) Error() string {
	if e.Data != nil && e.Data.Reason != "" {
		return fmt.Sprintf("rpc error %d: %s: %s", e.Code, e.Message, e.Data.Reason)
	}
	return fmt.Sprintf("rpc error %d: %s", e.Code, e.Message)
}

// NewError builds an Error with an optional reason.
func NewError(code int, message, reason string) *Error {
	e := &Error{Code: code, Message: message}
	if reason != "" {
		e.Data = &ErrorData{Reason: reason}
	}
	return e
}

// Event types.
const (
	EventStatusChanged   = "status.changed"
	EventSettingsChanged = "settings.changed"
	EventNetworkChanged  = "network.changed"
	EventGuardChanged    = "guard.changed"
	EventProfilesChanged = "profiles.changed"
	EventLog             = "log"
	EventCitrus          = "citrus.event"
	EventCoreUpdate      = "core.update"
	EventDropped         = "dropped"
)

// Event is one message of GET /events.
type Event struct {
	Type string          `json:"type"`
	Time time.Time       `json:"time"`
	Data json.RawMessage `json:"data"`
}

// CitrusEvent is an event of the Citrus GET /events stream, forwarded as is.
type CitrusEvent struct {
	Type string          `json:"type"`
	Time time.Time       `json:"time"`
	Data json.RawMessage `json:"data,omitempty"`
}

// Dropped reports events lost because a subscriber read too slowly.
type Dropped struct {
	Count int64 `json:"count"`
}
