package analytic

import (
	"context"

	analytic_domain "github.com/hriady/url-shortener/internal/domain/analytic"
	"github.com/jackc/pgx/v5"
)

type Repository interface {
	CreateClickAnalytic(ctx context.Context, data analytic_domain.ClickAnalytic, tx pgx.Tx) error
}
