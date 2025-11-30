package url_mapping

import (
	"context"

	"github.com/hriady/url-shortener/internal/domain/url_mapping"
	"github.com/hriady/url-shortener/pkg/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
func (r *PostgresRepository) Create(ctx context.Context, url *url_mapping.URLMapping) error {
	query := `
		INSERT INTO url_mappings (user_id, short_code, original_url, active, click_count, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	err := r.dbPool.QueryRow(ctx, query,
		url.UserID,
		url.ShortCode,
		url.OriginalURL,
		url.Active,
		url.ClickCount,
		url.CreatedAt,
		url.ExpiresAt,
	).Scan(&url.ID)
	if err != nil {
		r.logger.Error("failed to create URL mapping", logger.Fields{"error": err})
		return err
	}

	r.logger.Info("created URL Mapping", logger.Fields{
		"url_mapping_id": url.ID,
		"short_code":     url.ShortCode,
		"user_id":        url.UserID,
	})

	return nil
}

func (r *PostgresRepository) GetByShortCode(ctx context.Context, shortCode string) (*url_mapping.URLMapping, error) {
	query := `
		SELECT id, user_id, short_code, original_url, active, click_count, created_at, expires_at
		FROM url_mappings
		WHERE short_code = $1
	`

	url := &url_mapping.URLMapping{}
	err := r.dbPool.QueryRow(ctx, query, shortCode).Scan(
		&url.ID,
		&url.UserID,
		&url.ShortCode,
		&url.OriginalURL,
		&url.Active,
		&url.ClickCount,
		&url.CreatedAt,
		&url.ExpiresAt,
	)
	if err != nil {
		r.logger.Error("failed to get URL mapping by short code", logger.Fields{"error": err})
		return nil, err
	}

	return url, nil
}

func (r *PostgresRepository) GetNextID(ctx context.Context) (int64, error) {
	query := `SELECT nextval('url_mappings_id_seq')`

	var id int64
	err := r.dbPool.QueryRow(ctx, query).Scan(&id)
	if err != nil {
		r.logger.Error("failed to get next URL mapping ID", logger.Fields{"error": err})
		return 0, err
	}
	return id, nil
}

func (r *PostgresRepository) IncrementClickCount(ctx context.Context, shortCode string, tx pgx.Tx) error {
	query := `
		UPDATE url_mappings
		SET click_count = click_count + 1
		WHERE short_code = $1
	`

	_, err := tx.Exec(ctx, query, shortCode)
	if err != nil {
		r.logger.Error("failed to increment click count", logger.Fields{"error": err})
		return err
	}
	return nil
}

func (r *PostgresRepository) BeginTransaction(ctx context.Context) (pgx.Tx, error) {
	tx, err := r.dbPool.Begin(ctx)
	if err != nil {
		r.logger.Error("failed to begin transaction", logger.Fields{"error": err})
		return nil, err
	}
	return tx, nil
}

func (r *PostgresRepository) CommitTransaction(ctx context.Context, tx pgx.Tx) error {
	err := tx.Commit(ctx)
	if err != nil {
		r.logger.Error("failed to commit transaction", logger.Fields{"error": err})
		return err
	}
	return nil
}

func (r *PostgresRepository) RollbackTransaction(ctx context.Context, tx pgx.Tx) error {
	err := tx.Rollback(ctx)
	if err != nil {
		r.logger.Error("failed to rollback transaction", logger.Fields{"error": err})
		return err
	}
	return nil
}
