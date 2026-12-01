package ipc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
)

// Dispatcher turns one JSON-RPC request into one response.
type Dispatcher struct {
	service Service
	tokens  *Tokens
	appPort func() int
	logger  *slog.Logger
	methods map[string]method
}

// NewDispatcher returns a dispatcher over service; appPort reports the
// port auth.issue hands out.
func NewDispatcher(service Service, tokens *Tokens, appPort func() int, logger *slog.Logger) *Dispatcher {
	return &Dispatcher{service: service, tokens: tokens, appPort: appPort, logger: logger, methods: registry()}
}

// rawRequest keeps the members undecoded so each can be checked on its own.
type rawRequest struct {
	JSONRPC *string         `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  *string         `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// Handle answers one request that arrived on channel ch.
func (d *Dispatcher) Handle(ctx context.Context, ch apiv1.Channel, body []byte) apiv1.Response {
	body = bytes.TrimSpace(body)
	if len(body) > 0 && body[0] == '[' {
		return errorResponse(nil, apiv1.NewError(apiv1.CodeInvalidRequest, "invalid_request", "batches are not supported"))
	}
	var req rawRequest
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return errorResponse(nil, decodeRequestError(err))
	}
	if decoder.More() {
		return errorResponse(nil, apiv1.NewError(apiv1.CodeParseError, "parse_error", "more than one JSON value"))
	}
	id, rpcErr := checkEnvelope(req)
	if rpcErr != nil {
		return errorResponse(id, rpcErr)
	}
	result, err := d.call(ctx, ch, *req.Method, req.Params)
	if err != nil {
		return errorResponse(id, d.contractError(*req.Method, err))
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return errorResponse(id, d.contractError(*req.Method, fmt.Errorf("encode result: %w", err)))
	}
	return apiv1.Response{JSONRPC: apiv1.JSONRPCVersion, ID: id, Result: raw}
}

// decodeRequestError tells malformed JSON (-32700) from a well-formed value
// that is not a request object (-32600).
func decodeRequestError(err error) *apiv1.Error {
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return apiv1.NewError(apiv1.CodeParseError, "parse_error", err.Error())
	}
	return apiv1.NewError(apiv1.CodeInvalidRequest, "invalid_request", err.Error())
}

// checkEnvelope validates jsonrpc, id and method; the id is returned as soon
// as it is known so later errors carry it.
func checkEnvelope(req rawRequest) (*int64, *apiv1.Error) {
	invalid := func(reason string) *apiv1.Error {
		return apiv1.NewError(apiv1.CodeInvalidRequest, "invalid_request", reason)
	}
	if len(req.ID) == 0 || string(req.ID) == "null" {
		return nil, invalid("id: an integer is required (notifications are not supported)")
	}
	id, err := strconv.ParseInt(string(req.ID), 10, 64)
	if err != nil {
		return nil, invalid("id: must be an integer")
	}
	if req.JSONRPC == nil || *req.JSONRPC != apiv1.JSONRPCVersion {
		return &id, invalid(`jsonrpc: must be "2.0"`)
	}
	if req.Method == nil || *req.Method == "" {
		return &id, invalid("method: required")
	}
	return &id, nil
}

func (d *Dispatcher) call(ctx context.Context, ch apiv1.Channel, name string, rawParams json.RawMessage) (result any, err error) {
	m, known := d.methods[name]
	if !known {
		return nil, apiv1.NewError(apiv1.CodeMethodNotFound, "method_not_found", name)
	}
	if !apiv1.AllowedOn(name, ch) {
		return nil, apiv1.NewError(apiv1.CodeForbidden, "forbidden", name+" is not allowed on this channel")
	}
	params, err := decodeParams(m, rawParams)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			// Only the type: a panic value may carry request data.
			d.logger.Error("rpc handler panicked", "method", name, "panic_type", fmt.Sprintf("%T", r))
			result, err = nil, apiv1.NewError(apiv1.CodeInternalError, "internal_error", "")
		}
	}()
	return m.call(ctx, d, params)
}

// decodeParams decodes params strictly: unknown fields and wrong types are
// -32602 with the field in data.reason, as are the schema checks.
func decodeParams(m method, raw json.RawMessage) (any, error) {
	absent := len(raw) == 0 || string(raw) == "null"
	if m.newParams == nil {
		if absent || string(bytes.Join(bytes.Fields(raw), nil)) == "{}" {
			return nil, nil
		}
		return nil, invalidParams("params: the method takes no params")
	}
	if absent {
		return nil, invalidParams("params: required")
	}
	params := m.newParams()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(params); err != nil {
		return nil, invalidParams("params: " + err.Error())
	}
	if err := m.validate(params); err != nil {
		return nil, invalidParams(err.Error())
	}
	return params, nil
}

func invalidParams(reason string) *apiv1.Error {
	return apiv1.NewError(apiv1.CodeInvalidParams, "invalid_params", reason)
}

// contractError passes contract errors through; anything else is internal
// and logged here, once.
func (d *Dispatcher) contractError(name string, err error) *apiv1.Error {
	var rpcErr *apiv1.Error
	if errors.As(err, &rpcErr) {
		return rpcErr
	}
	var field *config.FieldError
	if errors.As(err, &field) {
		return invalidParams(field.Error())
	}
	d.logger.Error("rpc failed", "method", name, "error", err)
	return apiv1.NewError(apiv1.CodeInternalError, "internal_error", "")
}

func errorResponse(id *int64, err *apiv1.Error) apiv1.Response {
	return apiv1.Response{JSONRPC: apiv1.JSONRPCVersion, ID: id, Error: err}
}
