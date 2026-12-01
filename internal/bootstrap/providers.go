package bootstrap

import (
	"context"
	"fmt"

	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	mysql "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/mysql"
	postgresql "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/postgresql"
	redisRepo "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/redis"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"

	//orderUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	//productUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	userUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
)

// NewRepositoryBundle tạo các Repository dựa trên Database driver.
//
// Hàm này là nơi lựa chọn PostgreSQL hoặc MySQL.
// Database connection chỉ được khởi tạo một lần.
func NewRepositoryBundle( cfg *config.Config, logger *zap.Logger) (*RepositoryBundle, func(), error){

	// Dựa vào driver được cấu hình trong cfg.Database.Driver để chọn implementation phù hợp
	switch cfg.Database.Driver {
	
	case "postgres":
		// Khởi tạo postgresql
		db, err := pgxpool.New(context.Background(), cfg.Database.DSN)
		if err != nil {
			return nil, nil, fmt.Errorf("create postgres pool: %w", err )
		}

		// Kiểm tra kết nối ngay khi khởi động
		if err := db.Ping(context.Background()); err != nil {
			db.Close()
			return nil, nil, fmt.Errorf( "ping postgres: %w", err)
		}

		// Khởi tạo repository postgresql
		repositories := &RepositoryBundle{
			User: postgresql.NewUserRepository(db),
			Order: postgresql.NewOrderRepository(db),
			Product: postgresql.NewProductRepository(db),
		}

		cleanup := func(){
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
			User: mysql.NewUserRepository(db),
			Order: mysql.NewOrderRepository(db),
			Product: mysql.NewProductRepository(db),
		}

		cleanup := func(){
			logger.Info("Closing MySQL connection")

			if err := db.Close(); err != nil {
				logger.Error("Failed to close MySQL connection",zap.Error(err),)
			}
		}
		return repositories, cleanup, nil

	default:
		return nil, nil, fmt.Errorf("unsupported database driver: %s", cfg.Database.Driver,) 
	}
}

func ProvideUserRepository(
	repositories *RepositoryBundle,
	redisClient *redis.Client,
	redisConfig *config.RedisConfig,
) userUC.Repository {

	userCache := redisRepo.NewUserCache(redisClient, redisConfig.CacheTTL)

	return redisRepo.NewCachedUserRepository(repositories.User, userCache)
}

// Order chần cache thì thêm ở đây ....
// Product chần cache thì thêm ở đây ....
