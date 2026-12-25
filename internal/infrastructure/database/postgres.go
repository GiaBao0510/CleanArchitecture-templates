package database

import (
	"context"
	"fmt"
	"strconv"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresDB(
	ctx context.Context, 
	cfg *config.DatabaseConfig,
) (*pgxpool.Pool, error) {

	// Tạo context riêng để quản lý thời gian kết nối đến cơ sở dữ liệu
	connectCTX, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(cfg.DSN) // Thực hiên phân tích DSN để tạo cấu hình kết nối
	if err != nil {
		return nil, fmt.Errorf("failed to parse DSN: %w", err)
	}

	// Tự hủy truy vấn chạy quá lâu
	if cfg.QueryTimeout > 0 {
		if poolConfig.ConnConfig.RuntimeParams == nil {
			poolConfig.ConnConfig.RuntimeParams = map[string]string{}
		}
		poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = strconv.FormatInt(cfg.QueryTimeout.Microseconds(), 10)
	}

	// Cấu hình các tham số kết nối từ cấu hình
	poolConfig.MaxConns = int32(cfg.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.ConnMaxIdleTime
	poolConfig.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	
	// Tạo một pool kết nối mới với cấu hình đã phân tích
	pool, err := pgxpool.NewWithConfig(connectCTX, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(connectCTX); err != nil {
		pool.Close()
		return nil, fmt.Errorf("Ping database failed: %w", err)
	}

	return pool, nil
}	