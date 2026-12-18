package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"app/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Open initializes a PostgreSQL *sql.DB connection pool using the pgx stdlib driver.
func Open(cfg config.DBConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	return db, nil
}

// Ping verifies database connectivity with a short timeout.
func Ping(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("database is not configured")
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return db.PingContext(pingCtx)
}
