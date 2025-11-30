package middleware

import (
	"net/http"
	"time"

	"github.com/hriady/url-shortener/pkg/logger"
)

// responseWriter wraps http.ResponseWriter to capture status code and bytes written
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	wroteHeader  bool
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (rw *responseWriter) WriteHeader(code int) {
	if !rw.wroteHeader {
		rw.statusCode = code
		rw.wroteHeader = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += n
	return n, err
}

func (m *Middleware) LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()

		wrappedWriter := newResponseWriter(w)
		next.ServeHTTP(wrappedWriter, r)
		duration := time.Since(startTime)
		fields := logger.Fields{
			"method":      r.Method,
			"path":        r.URL.Path,
			"status":      wrappedWriter.statusCode,
			"duration_ms": duration.Milliseconds(),
			"bytes":       wrappedWriter.bytesWritten,
			"remote_addr": r.RemoteAddr,
			"user_agent":  r.UserAgent(),
		}

		if r.URL.RawQuery != "" {
			fields["query"] = r.URL.RawQuery
		}

		if referer := r.Header.Get("Referer"); referer != "" {
			fields["referer"] = referer
		}

		if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
			fields["request_id"] = requestID
		}

		msg := "HTTP Request"
		switch {
		case wrappedWriter.statusCode >= 500:
			logger.Error(msg, fields)
		case wrappedWriter.statusCode >= 400:
			logger.Warn(msg, fields)
		default:
			logger.Info(msg, fields)
		}
	})
}
