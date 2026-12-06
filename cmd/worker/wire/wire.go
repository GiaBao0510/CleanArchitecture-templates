//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"go.uber.org/zap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/bootstrap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/consumer"
)

func InitializeWorker(
	cfg *config.Config,
	logger *zap.Logger,
) (*bootstrap.Worker, func(), error) {
	wire.Build(
		// Provider này lấy KafkaConfig và group ID từ *config.Config.
		bootstrap.ProvideKafkaReader,
		bootstrap.ProvideEventConsumer,
		bootstrap.NewWorker,
	)
	return nil, nil, nil
}


