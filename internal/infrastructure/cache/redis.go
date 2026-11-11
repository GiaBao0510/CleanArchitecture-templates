package cache

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/redis/go-redis/v9"
)

func NewRedis(ctx context.Context, cfg config.RedisConfig) (*redis.Client, error) {
	options := redis.Options{
		Addr:         cfg.Address,
        Username:     cfg.Username,
        Password:     cfg.Password,
        DB:           cfg.DB,
        PoolSize:     cfg.PoolSize,
        MinIdleConns: cfg.MinIdleConns,
        DialTimeout:  cfg.DialTimeout,
        ReadTimeout:  cfg.ReadTimeout,
        WriteTimeout: cfg.WriteTimeout,
	}

	if cfg.TLS.Enable {
		options.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			InsecureSkipVerify: cfg.TLS.InsecureSkipVerify,
		}
	}

	connectCTX, cancel := context.WithTimeout(ctx, cfg.DialTimeout)
	defer cancel()

	client := redis.NewClient(&options)
	
	if err := client.Ping(connectCTX).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("failed to ping Redis: %w", err)
	}

	return client, nil
}