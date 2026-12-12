package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	mysql "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/mysql"
	postgresql "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/postgresql"
	redisRepo "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/redis"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/cache"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/database"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/messaging"

	orderUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	productUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	userUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"

	kafkaPublisher "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/publisher/kafka"

	orderDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	productDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	userDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
)

// NewRepositoryBundle tạo các Repository dựa trên Database driver.
//
// Hàm này là nơi lựa chọn PostgreSQL hoặc MySQL.
// Database connection chỉ được khởi tạo một lần.
func NewRepositoryBundle(ctx context.Context,cfg *config.Config, logger *zap.Logger) (*RepositoryBundle, func(), error) {

	// Dựa vào driver được cấu hình trong cfg.Database.Driver để chọn implementation phù hợp
	switch cfg.Database.Driver {

	case "postgres":
		// Khởi tạo postgresql & bao gồm ping bên trong
		pool, err := database.NewPostgresDB(ctx, &cfg.Database)
		if err != nil {
			return nil, nil, fmt.Errorf("create postgres pool: %w", err)
		}

		return &RepositoryBundle{
			User:    postgresql.NewUserRepository(pool),
			Order:   postgresql.NewOrderRepository(pool),
			Product: postgresql.NewProductRepository(pool),
		}, func() {logger.Info("Closing PostgreSQL connection"); pool.Close()}, nil



	case "mysql":
		db, err := database.NewMySQLDB(ctx, &cfg.Database)
		if err != nil {
			return nil, nil, fmt.Errorf("connect mysql: %w", err)
		}

		// Khởi tạo repository mysql
		return &RepositoryBundle{
			User:    mysql.NewUserRepository(db),
			Order:   mysql.NewOrderRepository(db),
			Product: mysql.NewProductRepository(db),
		}, func() {
			logger.Info("Closing MySQL connection")

			if err := db.Close(); err != nil {
				logger.Error("Failed to close MySQL connection", zap.Error(err))
			}
		}, nil
	}
	return nil, nil, fmt.Errorf("unsupported database driver: %s", cfg.Database.Driver)
}

// Thiết lập redis cache cho mỗi repo: User, Order, Product,....
func ProvideUserRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
	logger *slog.Logger,
) userUC.Repository {

	userCache := redisRepo.NewUserCache(redisClient, redisConfig.CacheTTL)

	return redisRepo.NewCachedUserRepository(repositories.User, userCache, logger)
}

func ProvideOrderRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
	logger *slog.Logger,
) orderUC.Repository {
	orderCache := redisRepo.NewOrderCache(redisClient, redisConfig.CacheTTL)
	return redisRepo.NewCachedOrderRepository(repositories.Order, orderCache, logger)
}

func ProvideProductRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
	logger *slog.Logger,
) productUC.Repository {
	productCache := redisRepo.NewProductCache(redisClient, redisConfig.CacheTTL)
	return redisRepo.NewCachedProductRepository(repositories.Product, productCache, logger)
}

// Tạo cấu hình redis và redis client
func ProvideRedisConfig(cfg *config.Config) *config.RedisConfig {
	return &cfg.Redis
}

func ProvideRedisClient(ctx context.Context, cfg *config.Config, logger *zap.Logger) (*redis.Client, func(), error){
	client, err := cache.NewRedis(ctx, cfg.Redis)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func(){
		if err := client.Close(); err != nil {
			 logger.Error("close Redis client", zap.Error(err))
		}
	}
	return client, cleanup, nil
}

// Tạo Kafka writer dựa trên cáu hình chung của app
func ProvideKafkaWriter(cfg *config.Config, logger *zap.Logger) (*kafka.Writer, func(), error) {
	writer := messaging.NewKafkaWriter(cfg.Kafka)

	cleanup := func(){
		if err := writer.Close(); err != nil {
			logger.Error("close Kafka writer", zap.Error(err))
		}
	}

	return writer, cleanup, nil
}

// ProvideGRPCServerOptions cung cấp list liên quan đến thông tin cấu hình option cho gRPC
func ProvideGRPCServerOptions(cfg *config.Config) []grpc.ServerOption {
	var options []grpc.ServerOption

	if cfg.GRPC.MaxRecvMsgSize > 0 {
		options = append(options, grpc.MaxRecvMsgSize(cfg.GRPC.MaxRecvMsgSize))
	}
	if cfg.GRPC.MaxSendMsgSize > 0 {
		options = append(options, grpc.MaxSendMsgSize(cfg.GRPC.MaxSendMsgSize))
	}

	return options
}

func ProvideSlog(cfg *config.Config) *slog.Logger{
	level := slog.LevelInfo
	_ = level.UnmarshalText([]byte(cfg.Log.Level)) // "debug" | "info" | "warn" | "error"
	opts := &slog.HandlerOptions{Level: level}
	if cfg.Log.Format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}

	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}

// Định nghĩa các Provider Event cho từng Domain
func ProvideUserEventPublisher(writer *kafka.Writer, cfg *config.Config) userUC.EventPublisher {
	return kafkaPublisher.NewDomainEventPublisher[userDomain.UserSnapshot](writer, cfg.Kafka.Topics.User)
}

func ProvideOrderEventPublisher(writer *kafka.Writer, cfg *config.Config) orderUC.EventPublisher {
	return kafkaPublisher.NewDomainEventPublisher[orderDomain.OrderSnapshot](writer, cfg.Kafka.Topics.Order)
}

func ProvideProductEventPublisher(writer *kafka.Writer, cfg *config.Config) productUC.EventPublisher {
	return kafkaPublisher.NewDomainEventPublisher[productDomain.ProductSnapshot](writer, cfg.Kafka.Topics.Product)
}

// Định nghĩa Provider để cung cấp DLQ
func ProviderDLQWriter(cfg *config.Config, logger *zap.Logger) (*kafka.Writer, func(), error) {
	writer := messaging.NewDLQWriter(cfg.Kafka)
	cleanup := func(){
		if err := writer.Close(); err != nil {
			logger.Error("close Kafka DLQ writer", zap.Error(err))
		}
	}
	return writer, cleanup, nil
}