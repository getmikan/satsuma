package ipc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// MaxBody is the body limit of POST /rpc on both channels: a profile of
// apiv1.MaxProfileBytes at most doubles under JSON escaping, plus room for
// the rest of the request.
const MaxBody = 2*apiv1.MaxProfileBytes + 1<<20

// rpcHandler serves POST /rpc: one JSON-RPC request per HTTP request.
func rpcHandler(d *Dispatcher, ch apiv1.Channel, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			reason := fmt.Sprintf("the body exceeds %d bytes", MaxBody)
			writeRPC(w, http.StatusRequestEntityTooLarge, errorResponse(nil, apiv1.NewError(apiv1.CodeInvalidRequest, "invalid_request", reason)), logger)
		case err != nil:
			writeRPC(w, http.StatusBadRequest, errorResponse(nil, apiv1.NewError(apiv1.CodeParseError, "parse_error", "cannot read the body")), logger)
		default:
			writeRPC(w, http.StatusOK, d.Handle(r.Context(), ch, body), logger)
		}
	})
}

// unauthorized answers an authentication failure: HTTP 401 and -32001 with a
// null id, whatever the request was.
func unauthorized(w http.ResponseWriter, logger *slog.Logger) {
	writeRPC(w, http.StatusUnauthorized, errorResponse(nil, apiv1.NewError(apiv1.CodeUnauthorized, "unauthorized", "")), logger)
}

func writeRPC(w http.ResponseWriter, status int, resp apiv1.Response, logger *slog.Logger) {
	raw, err := json.Marshal(resp)
	if err != nil {
		logger.Error("cannot encode a response", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if _, err := w.Write(append(raw, '\n')); err != nil {
		logger.Debug("client went away before the response", "error", err)
	}
}
