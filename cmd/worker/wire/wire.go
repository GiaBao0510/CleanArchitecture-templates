//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"go.uber.org/zap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/bootstrap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
)

func InitializeWorker(
	cfg *config.Config,
	logger *zap.Logger,
) *bootstrap.Worker {
	wire.Build(bootstrap.NewWorker)
	return nil
}


