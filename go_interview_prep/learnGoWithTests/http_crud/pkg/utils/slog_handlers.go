package utils

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"time"

	"github.com/fatih/color"
)

type PrettySlogHandlerOptions struct {
	SlogOptions slog.HandlerOptions
}

// pretty slog handler
type PrettySlogHandler struct {
	slog.Handler
	l *log.Logger
}

// handle the slog record
func (h *PrettySlogHandler) Handle(ctx context.Context, r slog.Record) error {
	level := r.Level.String()

	// color the level
	switch r.Level {
	case slog.LevelDebug:
		level = color.MagentaString(level)
	case slog.LevelInfo:
		level = color.BlueString(level)
	case slog.LevelWarn:
		level = color.YellowString(level)
	case slog.LevelError:
		level = color.RedString(level)
	}

	// get the fields
	fields := make(map[string]interface{}, r.NumAttrs())
	r.Attrs(func(attr slog.Attr) bool {
		fields[attr.Key] = attr.Value.String()
		return true
	})

	b, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}

	timeStr := r.Time.Format(time.RFC3339)
	msg := color.CyanString(r.Message)

	h.l.Println(timeStr, level, msg, color.WhiteString(string(b)))

	return nil
}

// new pretty slog handler
func NewPrettySlogHandler(w io.Writer, options PrettySlogHandlerOptions) *PrettySlogHandler {
	return &PrettySlogHandler{
		Handler: slog.NewJSONHandler(w, &options.SlogOptions),
		l:       log.New(w, "", 0),
	}
}

// MultiHandler forwards each log record to multiple handlers (e.g. console + file).
type MultiHandler struct {
	handlers []slog.Handler
}

// NewMultiHandler returns a handler that writes each record to all of the given handlers.
func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

// Enabled reports whether any of the handlers would log at the given level.
func (h *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, sub := range h.handlers {
		if sub.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

// Handle forwards the record to all handlers.
func (h *MultiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, sub := range h.handlers {
		if err := sub.Handle(ctx, r.Clone()); err != nil {
			return err
		}
	}
	return nil
}

// WithAttrs returns a new MultiHandler with the same handlers but with attrs applied to each.
func (h *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make([]slog.Handler, len(h.handlers))
	for i, sub := range h.handlers {
		out[i] = sub.WithAttrs(attrs)
	}
	return &MultiHandler{handlers: out}
}

// WithGroup returns a new MultiHandler with the same handlers but with the group applied to each.
func (h *MultiHandler) WithGroup(name string) slog.Handler {
	out := make([]slog.Handler, len(h.handlers))
	for i, sub := range h.handlers {
		out[i] = sub.WithGroup(name)
	}
	return &MultiHandler{handlers: out}
}
