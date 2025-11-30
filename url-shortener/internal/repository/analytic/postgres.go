package analytic

import (
	"context"

	analytic_domain "github.com/hriady/url-shortener/internal/domain/analytic"
	"github.com/hriady/url-shortener/pkg/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/*
CREATE TABLE IF NOT EXISTS click_analytics (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(10) NOT NULL,
    clicked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip_address VARCHAR(45),
    user_agent TEXT,
    referer TEXT
);
*/

type PostgresRepository struct {
	dbPool *pgxpool.Pool
	logger *logger.Logger
}

func NewPostgresRepository(dbPool *pgxpool.Pool, logger *logger.Logger) *PostgresRepository {
	return &PostgresRepository{
		dbPool: dbPool,
		logger: logger,
	}
}
func (r *PostgresRepository) CreateClickAnalytic(ctx context.Context, data analytic_domain.ClickAnalytic, tx pgx.Tx) error {
	query := `
		INSERT INTO click_analytics (short_code, clicked_at, ip_address, user_agent, referer)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := tx.Exec(ctx, query,
		data.ShortCode,
		data.ClickedAt,
		data.IPAddress,
		data.UserAgent,
		data.Referer,
	)
	if err != nil {
		r.logger.Error("failed to create click analytic", logger.Fields{"error": err})
		return err
	}

	return nil
}
