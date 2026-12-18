// Package applog wraps log/slog the way many services do.
package applog

import (
	"context"
	"log/slog"
)

// Logger adds the service name to every line.
type Logger struct {
	l *slog.Logger
}

// New returns a Logger that writes through h.
func New(h slog.Handler) *Logger {
	return &Logger{l: slog.New(h).With("service", "shop")}
}

// Info logs msg with key-value pairs, like slog.Logger.Info.
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.l.InfoContext(ctx, msg, args...)
}

// Warn logs msg with key-value pairs, like slog.Logger.Warn.
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.l.WarnContext(ctx, msg, args...)
}
