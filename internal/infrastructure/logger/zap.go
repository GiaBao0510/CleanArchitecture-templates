package logger

import (
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"go.uber.org/zap"
)

// Khởi tạo một logger mới dựa trên môi trường (production hoặc development).
func New(cfg config.LogConfig ,environment string) (*zap.Logger, error){
	
	level, err := zap.ParseAtomicLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", cfg.Level, err)
	}

	var zc zap.Config
	if cfg.Format == "text" {
		zc = zap.NewDevelopmentConfig() // dễ đọc cho người dùng
	} else {
		zc = zap.NewProductionConfig() // JSON cho Loki/ELK
	}

	zc.Level = level
	zc.Development = environment != "production"
	zc.OutputPaths = []string{cfg.Output}
	zc.ErrorOutputPaths = []string{"stderr"}
	return zc.Build()
}