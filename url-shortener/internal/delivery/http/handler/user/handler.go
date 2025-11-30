package user_handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/hriady/url-shortener/internal/delivery/http/response"
	"github.com/hriady/url-shortener/internal/domain/user"
	"github.com/hriady/url-shortener/pkg/logger"
	jsoniter "github.com/json-iterator/go"
)

type Handler struct {
	service Service
	logger  *logger.Logger
}

func NewHandler(service Service, logger *logger.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Post("/users/register", h.Register)
	r.Post("/users/login", h.Login)
}

func (h *Handler) RegisterProtectedRoutes(r chi.Router) {
	r.Post("/users/me", nil)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	// Get User Request from Body
	ctx := r.Context()
	registerRequest := user.RegisterUserRequest{}
	err := jsoniter.NewDecoder(r.Body).Decode(&registerRequest)
	if err != nil {
		h.logger.Error("Failed to decode register request", logger.Fields{
			"error": err,
		})
		response.BadRequest(w, "Invalid request payload", nil)
		return
	}

	err = h.service.Register(ctx, registerRequest)
	if err != nil {
		h.logger.Error("Failed to register user", logger.Fields{
			"error": err,
		})
		response.InternalServerError(w, "Failed to register user", nil)
		return
	}

	response.Created(w, "User registered successfully", nil)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	loginRequest := user.LoginUserRequest{}
	err := jsoniter.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		h.logger.Error("Failed to decode login request", logger.Fields{
			"error": err,
		})
		response.BadRequest(w, "Invalid request payload", nil)
		return
	}

	user, err := h.service.Login(ctx, loginRequest)
	if err != nil {
		h.logger.Error("Failed to login user", logger.Fields{
			"error": err,
		})
		response.InternalServerError(w, "Failed to login user", nil)
		return
	}

	response.Success(w, "User logged in successfully", user)
}
