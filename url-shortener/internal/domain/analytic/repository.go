package analytic

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	CreateClickAnalytic(ctx context.Context, data ClickAnalytic, tx pgx.Tx) error
}
