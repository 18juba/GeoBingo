package server

import (
	"context"
	"net/http"
	"time"
)

const requestTimeout = 10 * time.Second

// Cancel downstream database work, including pool acquisition and row-lock waits.
func requestDeadline(timeout time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
