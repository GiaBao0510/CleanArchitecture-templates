package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	_ "github.com/go-sql-driver/mysql"
)

func NewMySQLDB(
	ctx context.Context,
	cfg *config.DatabaseConfig,
) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open MySQL connection: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	connectCTX, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	if err := db.PingContext(connectCTX); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping MySQL database: %w", err)
	}

	return db, nil
}