package user_service

import (
	"context"

	user_domain "github.com/hriady/url-shortener/internal/domain/user"
)

type Repository interface {
	Create(ctx context.Context, user *user_domain.NewUserParam) error
	FindByEmail(ctx context.Context, email string) (*user_domain.User, error)
}
