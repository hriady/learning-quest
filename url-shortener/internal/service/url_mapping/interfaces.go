package url_mapping

import (
	"context"
	"time"

	analytic_domain "github.com/hriady/url-shortener/internal/domain/analytic"
	url_domain "github.com/hriady/url-shortener/internal/domain/url_mapping"
	"github.com/jackc/pgx/v5"
)

type Repository interface {
	Create(ctx context.Context, url *url_domain.URLMapping) error
	GetNextID(ctx context.Context) (int64, error)
	GetByShortCode(ctx context.Context, shortCode string) (*url_domain.URLMapping, error)
	IncrementClickCount(ctx context.Context, shortCode string, tx pgx.Tx) error
	BeginTransaction(ctx context.Context) (pgx.Tx, error)
	CommitTransaction(ctx context.Context, tx pgx.Tx) error
	RollbackTransaction(ctx context.Context, tx pgx.Tx) error
}

type CacheStore interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
}

type AnalyticService interface {
	CreateClickAnalytic(ctx context.Context, data analytic_domain.ClickAnalytic, tx pgx.Tx) error
}
