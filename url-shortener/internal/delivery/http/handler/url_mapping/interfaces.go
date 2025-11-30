package url_mapping

import (
	"context"

	url_domain "github.com/hriady/url-shortener/internal/domain/url_mapping"
)

type Service interface {
	CreateShortURL(ctx context.Context, param url_domain.CreateShortURLRequest) (*url_domain.URLMapping, error)
	RedirectShortURL(ctx context.Context, param url_domain.RedirectShortURLRequest) (*url_domain.RedirectShortURLResponse, error)
}
