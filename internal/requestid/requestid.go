// Package requestid provides functions to carry requestID to the
// context and add it to slog messages.
package requestid

import (
	"context"
	"log/slog"
)

type requestIDKey struct{}

// NewContext returns a new context with id set as a value.  To access
// the id use [FromContext] function.
func NewContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// FromContext tries to fetch requestID from the provided ctx and
// return it as a string.  If value is missing or cannot be coerced to
// a string, the second returned value is false.
func FromContext(ctx context.Context) (string, bool) {
	requestID, ok := ctx.Value(requestIDKey{}).(string)
	return requestID, ok
}

// LogHandler is a thin wrapper for [slog.Handler] that tries to add a
// requestID from the context to all context aware logging functions.
type LogHandler struct {
	handler slog.Handler
}

// NewLogHandler returns a new [LogHandler].  All methods except
// [slog.Handler.Handle] delegate to h.
func NewLogHandler(h slog.Handler) *LogHandler {
	if lh, ok := h.(*LogHandler); ok {
		h = lh.Handler()
	}
	return &LogHandler{
		handler: h,
	}
}

// Enabled implements [slog.Handler.Enabled].
func (h *LogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

// Handle implements [slog.Handler.Handle].
func (h *LogHandler) Handle(ctx context.Context, record slog.Record) error {
	if requestID, ok := FromContext(ctx); ok {
		record.Add("requestID", requestID)
	}
	return h.handler.Handle(ctx, record)
}

// WithAttrs implements [slog.Handler.WithAttrs].
func (h *LogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &LogHandler{handler: h.handler.WithAttrs(attrs)}
}

// WithGroup implements [slog.Handler.WithGroup].
func (h *LogHandler) WithGroup(name string) slog.Handler {
	return &LogHandler{handler: h.handler.WithGroup(name)}
}

// Handler returns [slog.Handler] wrapped by h.
func (h *LogHandler) Handler() slog.Handler {
	return h.handler
}
