package db

import (
	"context"
	"fmt"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

// NewConDB creates PostgreSQL connection pool, verifies connectivity with Ping,
// runs migrations, and returns initialized pool.a
func NewConDB(ctx context.Context, cfg *config.ServerConfig) (*pgxpool.Pool, error) {
	if cfg.Postgres.DSN == "" {
		return nil, fmt.Errorf("database DSN is empty")
	}
	var pool *pgxpool.Pool

	pgConfig, err := pgxpool.ParseConfig(cfg.Postgres.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database DSN: %w", err)
	}

	pgConfig.MaxConns = cfg.Postgres.MaxConns
	pgConfig.MinConns = cfg.Postgres.MinConns
	pgConfig.MaxConnLifetime = time.Duration(cfg.Postgres.MaxConnLifetime) * time.Minute
	pgConfig.MaxConnIdleTime = time.Duration(cfg.Postgres.MaxConnIdleTime) * time.Minute

	pool, pgErr := pgxpool.NewWithConfig(ctx, pgConfig)
	if pgErr != nil {
		return nil, fmt.Errorf("failed create pool: %w", pgErr)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed ping pool: %w", err)
	}

	m, err := migrate.New(cfg.Postgres.PathMigration, cfg.Postgres.DSN)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed create migration: %w", err)
	}

	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		pool.Close()
		return nil, fmt.Errorf("failed migrate up: %w", err)
	}

	return pool, nil
}
