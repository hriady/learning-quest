package middleware

import "github.com/hriady/url-shortener/internal/config"

type Middleware struct {
	config *config.Config
}

func NewMiddleware(cfg *config.Config) *Middleware {
	return &Middleware{
		config: cfg,
	}
}
