package ipc

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

const (
	// pingInterval keeps the app's WebSocket alive and detects dead peers.
	pingInterval = 30 * time.Second
	writeTimeout = 10 * time.Second
)

var eventTypes = []string{
	apiv1.EventStatusChanged, apiv1.EventSettingsChanged, apiv1.EventNetworkChanged, apiv1.EventGuardChanged,
	apiv1.EventProfilesChanged, apiv1.EventLog, apiv1.EventCitrus, apiv1.EventCoreUpdate, apiv1.EventDropped,
}

// parseEventTypes reads ?types=a,b; empty means every type.
func parseEventTypes(raw string) ([]string, error) {
	var types []string
	for _, t := range strings.Split(raw, ",") {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if !slices.Contains(eventTypes, t) {
			return nil, fmt.Errorf("unknown event type %q", t)
		}
		types = append(types, t)
	}
	return types, nil
}

// ndjsonEvents serves GET /events on the admin socket: one JSON event per
// line until the client goes away.
func ndjsonEvents(service Service, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		types, err := parseEventTypes(r.URL.Query().Get("types"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		events, cancel := service.Subscribe(types)
		defer cancel()
		controller := http.NewResponseController(w)
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		if err := controller.Flush(); err != nil {
			logger.Debug("events client gone", "error", err)
			return
		}
		for {
			select {
			case <-r.Context().Done():
				return
			case event, open := <-events:
				if !open || !writeNDJSON(w, controller, event, logger) {
					return
				}
			}
		}
	})
}

func writeNDJSON(w http.ResponseWriter, controller *http.ResponseController, event apiv1.Event, logger *slog.Logger) bool {
	raw, err := json.Marshal(event)
	if err != nil {
		logger.Error("cannot encode an event", "error", err)
		return true
	}
	if err := controller.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		logger.Debug("cannot set the write deadline", "error", err)
	}
	if _, err := w.Write(append(raw, '\n')); err != nil {
		return false
	}
	return controller.Flush() == nil
}

// websocketEvents serves GET /events on the app port: a WebSocket (HTTP/1.1
// upgrade, authenticated by the header before it gets here) with one event
// per text message and a ping every 30 s.
func websocketEvents(service Service, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		types, err := parseEventTypes(r.URL.Query().Get("types"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			logger.Debug("websocket handshake failed", "error", err)
			return
		}
		defer func() {
			if err := conn.CloseNow(); err != nil {
				logger.Debug("websocket close", "error", err)
			}
		}()
		events, cancel := service.Subscribe(types)
		defer cancel()
		streamWebSocket(conn.CloseRead(r.Context()), conn, events, logger)
	})
}

func streamWebSocket(ctx context.Context, conn *websocket.Conn, events <-chan apiv1.Event, logger *slog.Logger) {
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case event, open := <-events:
			if !open || !writeWebSocket(ctx, conn, event, logger) {
				return
			}
		case <-ping.C:
			pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				logger.Debug("websocket peer did not answer the ping", "error", err)
				return
			}
		}
	}
}

func writeWebSocket(ctx context.Context, conn *websocket.Conn, event apiv1.Event, logger *slog.Logger) bool {
	raw, err := json.Marshal(event)
	if err != nil {
		logger.Error("cannot encode an event", "error", err)
		return true
	}
	writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return conn.Write(writeCtx, websocket.MessageText, raw) == nil
}
