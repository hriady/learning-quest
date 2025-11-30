package url_mapping

import (
	"context"
	"time"

	analytic_domain "github.com/hriady/url-shortener/internal/domain/analytic"
	url_domain "github.com/hriady/url-shortener/internal/domain/url_mapping"
	"github.com/hriady/url-shortener/pkg/base62"
	contextkey "github.com/hriady/url-shortener/pkg/contextKey"
	"github.com/hriady/url-shortener/pkg/errors"
	"github.com/hriady/url-shortener/pkg/logger"
)

type Service struct {
	repo            Repository
	analyticService AnalyticService
	cache           CacheStore
	logger          *logger.Logger
}

func NewService(repo Repository, analyticService AnalyticService, cache CacheStore, logger *logger.Logger) *Service {
	return &Service{
		repo:            repo,
		analyticService: analyticService,
		cache:           cache,
		logger:          logger,
	}
}

func (s *Service) CreateShortURL(ctx context.Context, param url_domain.CreateShortURLRequest) (*url_domain.URLMapping, error) {

	userID, ok := contextkey.GetUserIDFromContext(ctx)
	if !ok || userID == 0 {
		s.logger.Warn("unauthorized attempt to create short url")
		return nil, errors.NewUnauthorizedError(errors.ErrorCodeUnauthorized, "unauthorized to create short url", nil)
	}

	// TODO: validate original URL format

	nextID, err := s.repo.GetNextID(ctx)
	if err != nil {
		s.logger.Error("failed to get next ID for URL mapping", logger.Fields{"error": err})
		return nil, errors.NewInternalError(errors.ErrorCodeInternalError, "failed to create short url", nil)
	}

	shortCode := base62.Encode(nextID)

	var (
		now = time.Now().Local()
	)

	urlMapping := &url_domain.URLMapping{
		UserID:      userID,
		ShortCode:   shortCode,
		OriginalURL: param.OriginalURL,
		Active:      true,
		ClickCount:  0,
		CreatedAt:   now,
	}
	err = s.repo.Create(ctx, urlMapping)
	if err != nil {
		s.logger.Error("failed to create URL mapping", logger.Fields{"error": err})
		return nil, errors.NewInternalError(errors.ErrorCodeInternalError, "failed to create short url", nil)
	}

	return urlMapping, nil
}

func (s *Service) RedirectShortURL(ctx context.Context, param url_domain.RedirectShortURLRequest) (*url_domain.RedirectShortURLResponse, error) {

	// TODO: Validate and cache

	urlMapping, err := s.repo.GetByShortCode(ctx, param.ShortCode)
	if err != nil {
		s.logger.Error("failed to get URL mapping by short code", logger.Fields{"error": err})
		return nil, errors.NewNotFoundError(errors.ErrorCodeInvalidShortCode, "invalid short code", nil)
	}

	if urlMapping == nil || !urlMapping.Active {
		s.logger.Warn("attempt to access inactive or non-existing short code", logger.Fields{"short_code": param.ShortCode})
		return nil, errors.NewNotFoundError(errors.ErrorCodeInvalidShortCode, "url not found", nil)
	}

	resp := &url_domain.RedirectShortURLResponse{
		OriginalURL: urlMapping.OriginalURL,
	}

	// Track click count and analytics asynchronously (non-blocking)
	go s.urlTracking(context.Background(), param)

	return resp, nil
}

func (s *Service) urlTracking(ctx context.Context, param url_domain.RedirectShortURLRequest) {

	tx, err := s.repo.BeginTransaction(ctx)
	if err != nil {
		s.logger.Error("failed to begin transaction for url tracking", logger.Fields{"error": err})
		return
	}

	defer func() {
		if recover() != nil {
			_ = s.repo.RollbackTransaction(ctx, tx)
		} else if err != nil {
			_ = s.repo.RollbackTransaction(ctx, tx)
		}
	}()

	err = s.repo.IncrementClickCount(ctx, param.ShortCode, tx)
	if err != nil {
		s.logger.Error("failed to increment click count for url tracking", logger.Fields{"error": err})
	}

	err = s.analyticService.CreateClickAnalytic(ctx, analytic_domain.ClickAnalytic{
		ShortCode: param.ShortCode,
		ClickedAt: param.AnalyticsData.AccessedAt.Format(time.RFC3339Nano),
		IPAddress: param.AnalyticsData.IPAddress,
		UserAgent: param.AnalyticsData.UserAgent,
		Referer:   param.AnalyticsData.Referrer,
	}, tx)
	if err != nil {
		s.logger.Error("failed to create click analytic for url tracking", logger.Fields{"error": err})
	}

	err = s.repo.CommitTransaction(ctx, tx)
	if err != nil {
		s.logger.Error("failed to commit transaction for url tracking", logger.Fields{"error": err})
	}

	return
}
