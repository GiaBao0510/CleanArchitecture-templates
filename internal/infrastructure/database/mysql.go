package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	mysqldriver "github.com/go-sql-driver/mysql"
)

func NewMySQLDB(
	ctx context.Context,
	cfg *config.DatabaseConfig,
) (*sql.DB, error) {

	dsnCfg, err := mysqldriver.ParseDSN(cfg.DSN)
	if cfg.QueryTimeout > 0 {
		if dsnCfg.ReadTimeout == 0 {
			dsnCfg.ReadTimeout = cfg.QueryTimeout
		}
		if dsnCfg.WriteTimeout == 0 {
			dsnCfg.WriteTimeout = cfg.QueryTimeout
		}
	}
	connector, err := mysqldriver.NewConnector(dsnCfg)

	db := sql.OpenDB(connector)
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
