package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {

	config, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	if cfg.MaxPoolSize <= 0 || cfg.MinPoolSize < 0 {
		return nil, fmt.Errorf("invalid pool size config: %w", err)
	}
	if cfg.MinPoolSize > cfg.MaxPoolSize {
		return nil, fmt.Errorf("invalid pool size config: %w", err)
	}
	config.MinConns = int32(cfg.MinPoolSize)
	config.MaxConns = int32(cfg.MaxPoolSize)

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres pool: %w", err)
	}
	return pool, nil
}
