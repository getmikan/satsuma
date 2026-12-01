package actor

import (
	"errors"
	"net/http"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Contract errors (x-errors of ipc_schema.json); the message is the error's
// name there.
func errBusy() *apiv1.Error {
	return apiv1.NewError(apiv1.CodeBusy, "busy", "another state transition is running")
}

func errInvalidState(reason string) *apiv1.Error {
	return apiv1.NewError(apiv1.CodeInvalidState, "invalid_state", reason)
}

func errCitrusUnavailable(reason string) *apiv1.Error {
	return apiv1.NewError(apiv1.CodeCitrusUnavailable, "citrus_unavailable", reason)
}

func errNotFound(reason string) *apiv1.Error {
	return apiv1.NewError(apiv1.CodeNotFound, "not_found", reason)
}

func errInvalidParams(reason string) *apiv1.Error {
	return apiv1.NewError(apiv1.CodeInvalidParams, "invalid_params", reason)
}

func errUnsupported(reason string) *apiv1.Error {
	return apiv1.NewError(apiv1.CodeUnsupported, "unsupported", reason)
}

func errConfigInvalid(output string) *apiv1.Error {
	return &apiv1.Error{Code: apiv1.CodeConfigInvalid, Message: "config_invalid", Data: &apiv1.ErrorData{Output: output}}
}

func errConflict(current int64) *apiv1.Error {
	return &apiv1.Error{Code: apiv1.CodeConflict, Message: "conflict", Data: &apiv1.ErrorData{Reason: config.ErrStaleRevision.Error(), Revision: current}}
}

// contractError maps the errors of planning and starting the proxy to the
// contract; anything unknown stays as is and becomes internal_error.
func contractError(err error) error {
	var rpcErr *apiv1.Error
	var spawn *core.SpawnError
	var field *config.FieldError
	var conflict *config.ConflictError
	var api *core.APIError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &rpcErr):
		return rpcErr
	case errors.As(err, &api) && api.Status == http.StatusBadRequest:
		// The core refused the config on reload.
		return errConfigInvalid(api.Message)
	case errors.As(err, &conflict):
		return errConflict(conflict.Current)
	case errors.As(err, &field):
		return errInvalidParams(field.Error())
	case errors.Is(err, netengine.ErrUnsupported):
		return errUnsupported(err.Error())
	case errors.Is(err, core.ErrNoUpstreamDNS):
		return errInvalidState(err.Error())
	case errors.Is(err, core.ErrAgeKeyMissing), errors.Is(err, core.ErrProfileNotMapping):
		return errConfigInvalid(err.Error())
	case errors.As(err, &spawn), errors.Is(err, core.ErrNotRunning):
		return errCitrusUnavailable(err.Error())
	}
	return err
}
