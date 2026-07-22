// Package logger is a thin, slog-based structured logging wrapper with
// consistent field names across every service (06-monorepo-structure.md
// §3.4, 12-observability.md — structured logging, no PII in log fields).
package logger

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey struct{}

// New builds the service-wide *slog.Logger. Output is always JSON — human
// formatting is a local-dev concern handled by piping through a formatter,
// never a runtime branch in application code.
func New(serviceName string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	return slog.New(handler).With(slog.String("service", serviceName))
}

// WithContext attaches a request-scoped logger (e.g. one already carrying
// x-request-id) to ctx, retrievable via FromContext.
func WithContext(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext returns the request-scoped logger, falling back to the
// package default if none was attached.
func FromContext(ctx context.Context, fallback *slog.Logger) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return fallback
}

// Fatal logs at error level and exits — reserved for unrecoverable startup
// failures in cmd/main.go, never used inside request-handling code paths.
func Fatal(ctx context.Context, l *slog.Logger, msg string, args ...any) {
	l.ErrorContext(ctx, msg, args...)
	os.Exit(1)
}
