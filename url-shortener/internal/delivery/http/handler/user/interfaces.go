package user_handler

import (
	"context"

	"github.com/hriady/url-shortener/internal/domain/user"
)

type Service interface {
	Register(ctx context.Context, req user.RegisterUserRequest) error
	Login(ctx context.Context, req user.LoginUserRequest) (*user.LoginUserResponse, error)
}
