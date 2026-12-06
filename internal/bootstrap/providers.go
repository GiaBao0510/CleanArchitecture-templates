package bootstrap

import (
	"context"
	"fmt"

	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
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
func NewRepositoryBundle(cfg *config.Config, logger *zap.Logger) (*RepositoryBundle, func(), error) {

	// Dựa vào driver được cấu hình trong cfg.Database.Driver để chọn implementation phù hợp
	switch cfg.Database.Driver {

	case "postgres":
		// Khởi tạo postgresql
		db, err := database.NewPostgresDB(context.Background(), &cfg.Database)
		if err != nil {
			return nil, nil, fmt.Errorf("create postgres pool: %w", err)
		}

		// Kiểm tra kết nối ngay khi khởi động
		if err := db.Ping(context.Background()); err != nil {
			db.Close()
			return nil, nil, fmt.Errorf("ping postgres: %w", err)
		}

		// Khởi tạo repository postgresql
		repositories := &RepositoryBundle{
			User:    postgresql.NewUserRepository(db),
			Order:   postgresql.NewOrderRepository(db),
			Product: postgresql.NewProductRepository(db),
		}

		cleanup := func() {
			logger.Info("Closing PostgreSQL connection")
			db.Close()
		}

		return repositories, cleanup, nil

	case "mysql":
		db, err := sql.Open("mysql", cfg.Database.DSN)
		if err != nil {
			return nil, nil, fmt.Errorf("connect mysql: %w", err)
		}

		// Khởi tạo repository mysql
		repositories := &RepositoryBundle{
			User:    mysql.NewUserRepository(db),
			Order:   mysql.NewOrderRepository(db),
			Product: mysql.NewProductRepository(db),
		}

		cleanup := func() {
			logger.Info("Closing MySQL connection")

			if err := db.Close(); err != nil {
				logger.Error("Failed to close MySQL connection", zap.Error(err))
			}
		}
		return repositories, cleanup, nil

	default:
		return nil, nil, fmt.Errorf("unsupported database driver: %s", cfg.Database.Driver)
	}
}

// Thiết lập redis cache cho mỗi repo: User, Order, Product,....
func ProvideUserRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
) userUC.Repository {

	userCache := redisRepo.NewUserCache(redisClient, redisConfig.CacheTTL)

	return redisRepo.NewCachedUserRepository(repositories.User, userCache)
}

func ProvideOrderRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
) orderUC.Repository {
	orderCache := redisRepo.NewOrderCache(redisClient, redisConfig.CacheTTL)
	return redisRepo.NewCachedOrderRepository(repositories.Order, orderCache)
}

func ProvideProductRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
) productUC.Repository {
	productCache := redisRepo.NewProductCache(redisClient, redisConfig.CacheTTL)
	return redisRepo.NewCachedProductRepository(repositories.Product, productCache)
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