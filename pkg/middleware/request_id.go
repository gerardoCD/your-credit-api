// Package middleware provides HTTP middleware for the application.
package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/darient/credit-service/pkg/logger"
)

// RequestID injects a unique request ID into the request context and response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.New().String()
		}
		ctx := context.WithValue(r.Context(), logger.RequestIDKey, id)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
