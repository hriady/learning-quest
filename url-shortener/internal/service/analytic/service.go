package analytic

import (
	"context"

	analytic_domain "github.com/hriady/url-shortener/internal/domain/analytic"
	"github.com/hriady/url-shortener/pkg/logger"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo   Repository
	logger *logger.Logger
}

func NewService(repo Repository, logger *logger.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

func (s *Service) CreateClickAnalytic(ctx context.Context, data analytic_domain.ClickAnalytic, tx pgx.Tx) error {
	err := s.repo.CreateClickAnalytic(ctx, data, tx)
	if err != nil {
		s.logger.Error("failed to create click analytic", logger.Fields{"error": err})
		return err
	}

	return nil
}
