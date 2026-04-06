package config

import (
	"log/slog"
	"os"
)

// NewLogger initializes and returns a new structured logger using slog with JSON output.
func NewLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}
