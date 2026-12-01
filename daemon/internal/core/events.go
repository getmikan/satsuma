package core

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

const (
	eventsBackoffMin = time.Second
	eventsBackoffMax = 30 * time.Second
	// maxEventLine bounds one event of the stream.
	maxEventLine = 1 << 20
)

// eventStream forwards GET /events of the running core, reconnecting with
// backoff until its context ends (the core exited or was stopped).
type eventStream struct {
	open    func(ctx context.Context) (io.ReadCloser, error)
	publish func(apiv1.CitrusEvent)
	logger  *slog.Logger
}

func (s eventStream) run(ctx context.Context) {
	backoff := eventsBackoffMin
	for ctx.Err() == nil {
		delivered, err := s.consume(ctx)
		if ctx.Err() != nil {
			return
		}
		if delivered {
			backoff = eventsBackoffMin
		}
		s.logger.Debug("citrus event stream ended, reconnecting", "error", err, "in", backoff)
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff = min(backoff*2, eventsBackoffMax)
	}
}

// consume reads one connection of the stream; delivered reports whether any
// event got through, which resets the backoff.
func (s eventStream) consume(ctx context.Context) (delivered bool, err error) {
	body, err := s.open(ctx)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, body.Close()) }()
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxEventLine)
	for scanner.Scan() {
		var event apiv1.CitrusEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil || event.Type == "" {
			s.logger.Warn("citrus sent a malformed event", "error", err)
			continue
		}
		s.publish(event)
		delivered = true
	}
	if err := scanner.Err(); err != nil {
		return delivered, fmt.Errorf("read citrus events: %w", err)
	}
	return delivered, io.EOF
}
