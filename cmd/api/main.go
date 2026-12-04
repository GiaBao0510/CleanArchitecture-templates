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

	apiwire "github.com/GiaBao0510/CleanArchitecture-templates/cmd/api/wire"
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

	logger, err := logger.New(cfg.App.Environment)
	if err != nil {
		return err
	}
	defer logger.Sync()

	// phát hiện tín hiệu yêu cầu dừng ứng dụng từ hệ điều hành và thông báo cho các thành phần trong ứng dụng
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	app, cleanup, err := apiwire.InitializeAPI(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer cleanup()

	logger.Info("starting API",
		zap.String("http", cfg.Http.Address),
		zap.String("grpc", cfg.GRPC.Address),
	)

	return app.Run(ctx, cfg.App.ShutdownTimeout)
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