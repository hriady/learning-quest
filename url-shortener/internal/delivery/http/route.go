package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/hriady/url-shortener/internal/config"
	customMiddleware "github.com/hriady/url-shortener/internal/delivery/http/middleware"
	"github.com/hriady/url-shortener/pkg/logger"
)

type HandlerRegistrar interface {
	RegisterPublicRoutes(r chi.Router)
	RegisterProtectedRoutes(r chi.Router)
}

type RedirectHandlerRegistrar interface {
	RedirectShortURL(w http.ResponseWriter, r *http.Request)
}

type Router struct {
	mux      *chi.Mux
	logger   *logger.Logger
	handlers []HandlerRegistrar
	config   *config.Config
}

func NewRouter(logger *logger.Logger, cfg *config.Config) *Router {
	return &Router{
		mux:      chi.NewRouter(),
		logger:   logger,
		handlers: make([]HandlerRegistrar, 0),
		config:   cfg,
	}
}

func (router *Router) RegisterHandler(handler HandlerRegistrar) {
	router.handlers = append(router.handlers, handler)
}

func (router *Router) InitMiddleware() {
	router.mux.Use(middleware.RequestID)
	router.mux.Use(middleware.RealIP)
	router.mux.Use(middleware.Recoverer)
	router.mux.Use(middleware.Timeout(60 * time.Second))

}

func (router *Router) InitRoutes() {
	m := customMiddleware.NewMiddleware(router.config)
	router.mux.Use(m.LogMiddleware)
	router.mux.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			for _, handler := range router.handlers {
				handler.RegisterPublicRoutes(r)
			}
		})

		r.Group(func(r chi.Router) {
			r.Use(m.AuthMiddleware)
			for _, handler := range router.handlers {
				handler.RegisterProtectedRoutes(r)
			}
		})
	})

	for _, handler := range router.handlers {
		if redirectHandler, ok := handler.(RedirectHandlerRegistrar); ok {
			router.mux.Get("/{shortCode}", redirectHandler.RedirectShortURL)
		}
	}

	// TODO: Add health check route
}

func (router *Router) GetMux() *chi.Mux {
	return router.mux
}
