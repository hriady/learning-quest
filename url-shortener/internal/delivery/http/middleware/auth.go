package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/hriady/url-shortener/internal/delivery/http/response"
	contextkey "github.com/hriady/url-shortener/pkg/contextKey"
	"github.com/hriady/url-shortener/pkg/jwt"
)

func (m *Middleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Unauthorized(w, "Missing or invalid Authorization header", nil)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		jwtManager := jwt.NewManager(m.config.Auth.JWTSecret)

		claims, err := jwtManager.ValidateAccessToken(tokenStr)
		if err != nil {
			response.Unauthorized(w, "Invalid or expired token", nil)
			return
		}

		ctx := context.WithValue(r.Context(), contextkey.UserIDContextKey, claims.Subject)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
