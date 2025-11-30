package user_repository

import (
	"context"

	user_domain "github.com/hriady/url-shortener/internal/domain/user"
	"github.com/hriady/url-shortener/pkg/logger"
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

func (r *PostgresRepository) Create(ctx context.Context, user *user_domain.NewUserParam) error {
	r.logger.Info("Creating new user", logger.Fields{
		"username": user.Username,
	})

	query := `
		INSERT INTO users (uuid, username, email, password, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.dbPool.Exec(ctx, query, user.UUID, user.Username, user.Email, user.Password, user.CreatedAt)
	if err != nil {
		r.logger.Error("Failed to create new user", logger.Fields{
			"error": err,
		})
		return err
	}

	r.logger.Info("Successfully created new user", nil)
	return nil
}

func (r *PostgresRepository) FindByEmail(ctx context.Context, email string) (*user_domain.User, error) {
	query := `
		SELECT id, uuid, username, email, password, created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1
	`

	var user user_domain.User
	err := r.dbPool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.UUID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		r.logger.Error("Failed to find user by email", logger.Fields{
			"error": err,
			"email": email,
		})
		return nil, err
	}

	return &user, nil
}
