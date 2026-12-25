package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/joho/godotenv"
	"go.uber.org/zap"

	workerwire "github.com/GiaBao0510/CleanArchitecture-templates/cmd/worker/wire"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	logger, err := logger.New(cfg.Log, cfg.App.Environment)
	if err != nil {
		return err
	}
	defer logger.Sync()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	worker, cleanup, err := workerwire.InitializeWorker(cfg, logger)
	if err != nil {
		return err
	}
	defer cleanup()

	logger.Info("starting Kafka worker",
		zap.String("group_id", cfg.Kafka.WorkerGroupID),
	)

	return worker.Run(ctx)
}

func loadConfig() (*config.Config, error) {
	// Cho phép thiếu .env vì production thường truyền biến môi trường từ bên ngoài.
	// Tuy nhiên, các lỗi khác (ví dụ .env sai cú pháp) cần được báo rõ.
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = filepath.Join("configs", "local.yaml")
	}

	// LoadConfig tiếp tục áp dụng thứ tự: mặc định → YAML → biến môi trường.
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config from %q: %w", configPath, err)
	}

	return cfg, nil
}
