package logger

import (
	"io"
	"log/slog"
	"os"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
)

// Logger chuẩn cho tầng usecase
func NewSlog(cfg config.LogConfig) *slog.Logger {
	level := slog.LevelInfo
	_ = level.UnmarshalText([]byte(cfg.Level))
	return newSlogTo(cfg, level, outputWriter(cfg.Output))
}

func newSlogTo(cfg config.LogConfig, level slog.Level, w io.Writer) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}
	if cfg.Format == "json"{
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

func outputWriter(output string) io.Writer {
	if output == "stderr" {
		return os.Stderr
	}
	return os.Stdout
}