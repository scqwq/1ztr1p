package logging

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

func NewLogger(cfg config.LoggingConfig) (*slog.Logger, error) {
	if err := ensureLogDir(cfg.File); err != nil {
		return nil, err
	}

	fileWriter := &lumberjack.Logger{
		Filename:   cfg.File,
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAgeDays,
		Compress:   cfg.Compress,
	}

	options := &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
	}
	terminalHandler := slog.NewTextHandler(os.Stdout, options)
	fileHandler := slog.NewJSONHandler(fileWriter, options)

	return slog.New(newFanoutHandler(terminalHandler, fileHandler)), nil
}

func ensureLogDir(file string) error {
	dir := filepath.Dir(file)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0755)
}

func parseLevel(level string) slog.Leveler {
	switch strings.ToLower(strings.TrimSpace(level)) {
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
