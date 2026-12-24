package jobs

import (
	"context"
	"log/slog"
)

// riverLogger is base limited to warnings and errors, so River's routine
// Info lines (client started, poll mode) stay out of the logs.
func riverLogger(base *slog.Logger) *slog.Logger {
	return slog.New(warnHandler{handler: base.Handler()})
}

// warnHandler drops records below Warn and passes the rest to handler.
type warnHandler struct {
	handler slog.Handler
}

func (h warnHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelWarn && h.handler.Enabled(ctx, level)
}

func (h warnHandler) Handle(ctx context.Context, record slog.Record) error {
	return h.handler.Handle(ctx, record)
}

func (h warnHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return warnHandler{handler: h.handler.WithAttrs(attrs)}
}

func (h warnHandler) WithGroup(name string) slog.Handler {
	return warnHandler{handler: h.handler.WithGroup(name)}
}
