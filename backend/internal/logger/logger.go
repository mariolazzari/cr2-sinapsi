package logger

import (
	"log/slog"
	"os"

	"github.com/mariolazzari/cr2-sinapsi/internal/config"
)

func New(env config.Environment) *slog.Logger {
	var handler slog.Handler

	if env == config.EnvDev {
		handler = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})
	}

	return slog.New(handler)
}
