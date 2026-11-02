package util

import (
	"log/slog"
	"os"
	"uuid"
)

func NewID() string {
	return uuid.NewV7().String()
}

func SetLogger(environment string) {

	var level slog.Level

	switch environment {
	case "dev", "development", "test":
		level = slog.LevelDebug
	case "prod", "production":
		level = slog.LevelWarn
	default:
		level = slog.LevelInfo

	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))

	slog.SetDefault(logger)

}
