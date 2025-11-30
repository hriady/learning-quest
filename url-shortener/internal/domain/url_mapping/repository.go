package url_mapping

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	Create(ctx context.Context, url *URLMapping) error
	GetByShortCode(ctx context.Context, shortCode string) (*URLMapping, error)
	GetNextID(ctx context.Context) (int64, error)
	IncrementClickCount(ctx context.Context, shortCode string, tx pgx.Tx) error
	BeginTransaction(ctx context.Context) (pgx.Tx, error)
	CommitTransaction(ctx context.Context, tx pgx.Tx) error
	RollbackTransaction(ctx context.Context, tx pgx.Tx) error
}
