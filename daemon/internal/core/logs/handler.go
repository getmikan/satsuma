package logs

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Handler is the slog handler of the daemon: every record becomes a log line
// of the daemon source in a Book, with its attributes as key=value text.
type Handler struct {
	book   *Book
	level  slog.Leveler
	attrs  string
	prefix string
}

// NewHandler returns a handler writing to book at level and above.
func NewHandler(book *Book, level slog.Leveler) *Handler {
	return &Handler{book: book, level: level}
}

// Enabled implements slog.Handler.
func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

// Handle implements slog.Handler.
func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Message)
	b.WriteString(h.attrs)
	r.Attrs(func(a slog.Attr) bool {
		writeAttr(&b, h.prefix, a)
		return true
	})
	h.book.Write(apiv1.LogLine{Time: r.Time.UTC(), Level: contractLevel(r.Level), Source: apiv1.SourceDaemon, Message: b.String()})
	return nil
}

// WithAttrs implements slog.Handler.
func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var b strings.Builder
	b.WriteString(h.attrs)
	for _, a := range attrs {
		writeAttr(&b, h.prefix, a)
	}
	clone := *h
	clone.attrs = b.String()
	return &clone
}

// WithGroup implements slog.Handler.
func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.prefix = h.prefix + name + "."
	return &clone
}

func writeAttr(b *strings.Builder, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		groupPrefix := prefix
		if a.Key != "" { // an empty group key inlines its members
			groupPrefix += a.Key + "."
		}
		for _, member := range a.Value.Group() {
			writeAttr(b, groupPrefix, member)
		}
		return
	}
	value := a.Value.String()
	if strings.ContainsAny(value, " \"=") {
		value = fmt.Sprintf("%q", value)
	}
	fmt.Fprintf(b, " %s%s=%s", prefix, a.Key, value)
}

func contractLevel(level slog.Level) apiv1.LogLevel {
	switch {
	case level >= slog.LevelError:
		return apiv1.LogError
	case level >= slog.LevelWarn:
		return apiv1.LogWarning
	case level >= slog.LevelInfo:
		return apiv1.LogInfo
	}
	return apiv1.LogDebug
}

// SlogLevel maps the contract's level to slog for the daemon's own logger.
// "silent" quiets the core; the daemon still logs its errors, which are what
// a failsafe or a refused config is diagnosed from.
func SlogLevel(level apiv1.LogLevel) slog.Level {
	switch level {
	case apiv1.LogDebug:
		return slog.LevelDebug
	case apiv1.LogWarning:
		return slog.LevelWarn
	case apiv1.LogError, apiv1.LogSilent:
		return slog.LevelError
	}
	return slog.LevelInfo
}
