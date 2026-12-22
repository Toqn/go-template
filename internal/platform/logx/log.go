// Package logx configures structured logging. It is named logx rather than
// log so it does not shadow the standard library package.
package logx

import (
	"io"
	"log/slog"
	"strings"
)

// New returns a structured JSON logger writing to w, with level from string.
func New(w io.Writer, level string) *slog.Logger {
	var lv slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lv}))
}

// SetDefault wires this logger as the process-wide default.
func SetDefault(l *slog.Logger) { slog.SetDefault(l) }
