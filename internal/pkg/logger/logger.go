package logger

import (
	"log/slog"
	"os"
)

func New(level string) *slog.Logger {
	var opts slog.HandlerOptions

	switch level {
	case "debug":
		opts.Level = slog.LevelDebug
	case "warn":
		opts.Level = slog.LevelWarn
	case "error":
		opts.Level = slog.LevelError
	default:
		opts.Level = slog.LevelInfo
	}

	// В dev используем текст, в prod можно переключить на JSON
	handler := slog.NewTextHandler(os.Stdout, &opts)
	return slog.New(handler)
}
