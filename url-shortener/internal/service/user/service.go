package user_service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hriady/url-shortener/internal/config"
	user_domain "github.com/hriady/url-shortener/internal/domain/user"
	"github.com/hriady/url-shortener/pkg/hash"
	"github.com/hriady/url-shortener/pkg/jwt"
	"github.com/hriady/url-shortener/pkg/logger"
)

type Service struct {
	repo       Repository
	logger     *logger.Logger
	argon2Hash *hash.Argon2Hash
	config     config.AuthConfig
}

func NewService(repo Repository, logger *logger.Logger, config config.AuthConfig) *Service {
	return &Service{
		repo:       repo,
		logger:     logger,
		argon2Hash: hash.NewArgon2Hash(hash.DefaultConfig()),
		config:     config,
	}
}

func (s *Service) Register(ctx context.Context, req user_domain.RegisterUserRequest) error {

	// TODO: validate user

	// save user to db
	password_hash, err := s.argon2Hash.Hash(ctx, req.Password)
	if err != nil {
		s.logger.Error("Failed to hash password", logger.Fields{
			"error": err,
		})
		return err
	}

	newUserParam := user_domain.NewUserParam{
		UUID:      uuid.NewString(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  password_hash,
		CreatedAt: time.Now(),
	}
	err = s.repo.Create(ctx, &newUserParam)
	if err != nil {
		s.logger.Error("Failed to create new user", logger.Fields{
			"error": err,
		})
		return err
	}

	return nil
}

func (s *Service) Login(ctx context.Context, req user_domain.LoginUserRequest) (*user_domain.LoginUserResponse, error) {

	// TODO: validate user

	user, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Error("Failed to find user by email", logger.Fields{
			"error": err,
		})
		return nil, err
	}

	// verify password
	err = s.argon2Hash.Verify(ctx, req.Password, user.Password)
	if err != nil {
		s.logger.Error("Failed to verify password", logger.Fields{
			"error": err,
		})
		return nil, err
	}

	// generate tokens (access & refresh)
	jwtManager := jwt.NewManager(s.config.JWTSecret)

	userIDStr := fmt.Sprintf("%d", user.ID)
	tokenPair, err := jwtManager.GenerateTokenPair(userIDStr)
	if err != nil {
		s.logger.Error("Failed to generate token pair", logger.Fields{
			"error": err,
		})
		return nil, err
	}

	resp := &user_domain.LoginUserResponse{
		Username:     user.Username,
		Email:        user.Email,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}

	return resp, nil
}
