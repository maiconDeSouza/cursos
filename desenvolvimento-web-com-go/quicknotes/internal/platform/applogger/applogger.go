package applogger

import (
	"log/slog"
	"os"
)

var (
	InfoLogger  *slog.Logger
	ErrorLogger *slog.Logger
)

func InitLogger() {
	InfoLogger = slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)

	ErrorLogger = slog.New(
		slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level:     slog.LevelError,
			AddSource: true,
		}),
	)
}
