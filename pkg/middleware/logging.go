package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"time"

	"github.com/darient/credit-service/pkg/logger"
)

const maxBodyLog = 1024 // max bytes of response body to log

// responseWriter wraps http.ResponseWriter to capture the status code and response body.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (w *responseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.body.Len() < maxBodyLog {
		remaining := maxBodyLog - w.body.Len()
		if len(b) <= remaining {
			w.body.Write(b)
		} else {
			w.body.Write(b[:remaining])
		}
	}
	return w.ResponseWriter.Write(b)
}

// Logging returns middleware that logs each HTTP request with structured fields.
func Logging(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(ww, r)

			reqID, _ := r.Context().Value(logger.RequestIDKey).(string)
			log.Info("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.statusCode,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", reqID,
				"remote_addr", r.RemoteAddr,
				"response_body", ww.body.String(),
			)
		})
	}
}
