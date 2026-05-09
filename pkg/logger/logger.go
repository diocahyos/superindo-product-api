package logger

import (
	"log/slog"
	"os"
)

// NewLogger creates a new structured logger.
// Set isJSON to true for production (machine-readable),
// false for development (human-readable).
func NewLogger(service string, isJSON bool) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	var handler slog.Handler
	if isJSON {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler).With("service", service)
}
