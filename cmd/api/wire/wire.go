//go:build wireinject

package wire

import (
	"context"

	"github.com/google/wire"
	"go.uber.org/zap"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/bootstrap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/cache"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/messaging"
)

// hàm InitializeAPI sẽ sinh ra code cho file  wire_gen
func InitializeAPI(
	ctx context.Context,
	cfg *config.Config,
	logger *zap.Logger,
) (*bootstrap.API, error) {
	wire.Build(
		ProviderRedisConfig,
		ProviderKafkaConfig,
		cache.NewRedis,
		messaging.NewKafkaWriter,
		bootstrap.NewAPI,
	)

	return nil, nil
}

func ProviderRedisConfig(cfg *config.Config) config.RedisConfig{ return cfg.Redis }
func ProviderKafkaConfig(cfg *config.Config) config.KafkaConfig{ return cfg.Kafka }