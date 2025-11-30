package database

import (
	"context"
	"fmt"
	"time"

	"github.com/hriady/url-shortener/internal/config"
	"github.com/hriady/url-shortener/pkg/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(cfg config.DatabaseConfig, log *logger.Logger) (*pgxpool.Pool, error) {
	dsn := cfg.DSN()

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Error("failed to parse postgres config", logger.Fields{"error": err})
		return nil, fmt.Errorf("failed to parse postgres config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	poolConfig.PrepareConn = func(ctx context.Context, c *pgx.Conn) (bool, error) {
		log.Debug("preparing connection", logger.Fields{"pid": c.PgConn().PID()})
		return true, nil
	}

	poolConfig.AfterRelease = func(c *pgx.Conn) bool {
		log.Debug("connection released", logger.Fields{"pid": c.PgConn().PID()})
		return false
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		log.Error("failed to create postgres pool", logger.Fields{"error": err})
		return nil, fmt.Errorf("failed to create postgres pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		log.Error("failed to ping postgres", logger.Fields{"error": err})
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	log.Info("postgres pool created successfully", logger.Fields{
		"max_conns":         poolConfig.MaxConns,
		"min_conns":         poolConfig.MinConns,
		"max_conn_lifetime": poolConfig.MaxConnLifetime,
	})

	return pool, nil
}

func HealthCheck(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return pool.Ping(ctx)
}

func ClosePool(pool *pgxpool.Pool, log *logger.Logger) {
	log.Info("closing postgres pool", nil)
	pool.Close()
	log.Info("postgres pool closed", nil)
}
