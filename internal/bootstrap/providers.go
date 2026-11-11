package bootstrap

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/database"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	mysql "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/mysql"
	postgresql "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/postgresql"
	redisrepo "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/persistence/redis"
)

type DatabaseCleanup func()

// NewUserRepository chọn implementation theo cònig
func NewUserRepository(
	ctx context.Context,
	cfg *config.Config,
	redisClient *redis.Client,
	logger *zap.Logger,
) (user.UserRepository, DatabaseCleanup, error){
	var repository user.UserRepository
	var cleanup DatabaseCleanup

	// Dựa vào driver được cấu hình trong cfg.Database.Driver để chọn implementation phù hợp
	switch cfg.Database.Driver {
	case "mysql":
		db, err := database.NewMySQLDB(ctx, cfg.Database)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create MySQL connection pool: %w", err)
		}
		repository = mysql.NewRepository(db)
		cleanup = func(){_ = db.Close()}

	case "postgresql":
		pool, err := database.NewPostgresDB(ctx, &cfg.Database)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create PostgreSQL connection pool: %w", err)
		}
		repository = postgresql.NewRepository(pool)
		cleanup = pool.Close

	default:
		return nil, nil, fmt.Errorf(
			"unsupported database: %s",
			cfg.Database.Driver,
		)
	}

	// thiết lâp cache cho user repository
	cache := redisrepo.NewUserCache(
		redisClient,
		cfg.Redis.CacheTTL,
	)

	logger.Info("repository initialized",
		zap.String("driver", cfg.Database.Driver),
	)

	// trả về repository được cache, hàm cleanup và nil error
	return redisrepo.NewCachedUserRepository(repository, cache), cleanup, nil
}

