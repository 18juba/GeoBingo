package server

import (
	"net/http"
	"time"

	"GeoBingo/internal/handler"
)

func New(address string, boardHandler *handler.BoardHandler) *http.Server {
	return NewWithHealth(address, boardHandler, handler.NewHealthHandler(nil, nil))
}

func NewWithHealth(address string, boardHandler *handler.BoardHandler, healthHandler *handler.HealthHandler) *http.Server {
	if healthHandler == nil {
		healthHandler = handler.NewHealthHandler(nil, nil)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", healthHandler.Live)
	mux.HandleFunc("GET /health/ready", healthHandler.Ready)
	mux.HandleFunc("GET /boards/{game_mode}/today", boardHandler.Today)
	mux.HandleFunc("GET /boards/{game_mode}/dates", boardHandler.AvailableDates)
	mux.HandleFunc("GET /boards/{game_mode}/{date}", boardHandler.ByDate)
	mux.HandleFunc("POST /boards/{game_mode}/{date}/guesses", boardHandler.Guesses)
	mux.HandleFunc("POST /boards/{game_mode}/{date}/validate", boardHandler.ValidateBoard)

	return &http.Server{
		Addr:              address,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
