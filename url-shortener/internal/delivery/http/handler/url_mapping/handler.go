package url_mapping

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hriady/url-shortener/internal/delivery/http/response"
	url_domain "github.com/hriady/url-shortener/internal/domain/url_mapping"
	"github.com/hriady/url-shortener/internal/service/url_mapping"
	"github.com/hriady/url-shortener/pkg/helpers"
	"github.com/hriady/url-shortener/pkg/logger"
	jsoniter "github.com/json-iterator/go"
)

type Handler struct {
	service *url_mapping.Service
	logger  *logger.Logger
}

func NewHandler(service *url_mapping.Service, logger *logger.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
}

func (h *Handler) RegisterProtectedRoutes(r chi.Router) {
	r.Post("/urls", h.CreateShortURL)
}

func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	req := url_domain.CreateShortURLRequest{}
	err := jsoniter.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Error("Failed to decode create short URL request", logger.Fields{
			"error": err,
		})
		response.BadRequest(w, "Invalid request payload", nil)
		return
	}

	urlMapping, err := h.service.CreateShortURL(ctx, req)
	if err != nil {
		h.logger.Error("Failed to create short URL", logger.Fields{
			"error": err,
		})
		response.InternalServerError(w, "Failed to create short URL", nil)
		return
	}

	resp := url_domain.CreateShortURLResponse{
		ShortCode:   urlMapping.ShortCode,
		OriginalURL: urlMapping.OriginalURL,
	}

	response.Created(w, "Short URL created successfully", resp)
}

func (h *Handler) RedirectShortURL(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	shortCode := chi.URLParam(r, "shortCode")

	// get analytics data
	analyticsData := url_domain.AnalyticsData{
		IPAddress:  helpers.GetIPAddress(r),
		UserAgent:  helpers.GetUserAgent(r),
		Referrer:   helpers.GetReferrer(r),
		AccessedAt: time.Now().Local(),
	}

	req := url_domain.RedirectShortURLRequest{
		ShortCode:     shortCode,
		AnalyticsData: analyticsData,
	}

	redirectResp, err := h.service.RedirectShortURL(ctx, req)
	if err != nil {
		h.logger.Error("Failed to get original URL by short code", logger.Fields{
			"error": err,
		})
		response.URLNotFound(w, "Short URL not found", nil)
		return
	}

	http.Redirect(w, r, redirectResp.OriginalURL, http.StatusFound)
}
