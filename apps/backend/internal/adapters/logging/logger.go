// Package logging constructs the application's structured logger. It is
// the single place that knows about log/slog's concrete handler types, so
// the rest of the app only ever depends on the standard *slog.Logger type.
package logging

import (
	"log/slog"
	"os"
	"strings"
)

// New builds a *slog.Logger writing to stdout.
//
// level is one of "debug", "info", "warn", "error" (defaults to "info" on
// an unrecognized value). format is "json" (default, for log aggregation
// in production) or "text" (more readable for local development).
func New(level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}

	var handler slog.Handler
	if strings.EqualFold(format, "text") {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
