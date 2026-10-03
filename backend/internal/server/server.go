package server

import (
	"log/slog"
	"net/http"
	"time"

	"GeoBingo/internal/handler"
	"GeoBingo/internal/observability"
)

func New(address string, boardHandler *handler.BoardHandler) *http.Server {
	return NewWithHealth(address, boardHandler, handler.NewHealthHandler(nil, nil))
}

func NewWithHealth(address string, boardHandler *handler.BoardHandler, healthHandler *handler.HealthHandler) *http.Server {
	return NewWithObservability(address, boardHandler, healthHandler, nil, nil)
}

func NewWithObservability(address string, boardHandler *handler.BoardHandler, healthHandler *handler.HealthHandler, metrics *observability.Metrics, logger *slog.Logger, sessions ...*handler.SessionHandler) *http.Server {
	if healthHandler == nil {
		healthHandler = handler.NewHealthHandler(nil, nil)
	}
	if boardHandler == nil {
		boardHandler = handler.NewBoardHandler(nil)
	}

	mux := http.NewServeMux()
	if len(sessions) > 0 && sessions[0] != nil {
		mux.HandleFunc("POST /themes/{theme}/sessions", sessions[0].Create)
		mux.HandleFunc("GET /sessions/{id}", sessions[0].Get)
		mux.HandleFunc("POST /sessions/{id}/guesses", sessions[0].Guess)
	}
	mux.HandleFunc("GET /health/live", healthHandler.Live)
	mux.HandleFunc("GET /health/ready", healthHandler.Ready)
	// Explicit theme + modality routes, with legacy /boards routes retained.
	withTheme := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r.SetPathValue("game_mode", r.PathValue("theme"))
			next(w, r)
		}
	}
	mux.HandleFunc("GET /themes/{theme}/daily/today", withTheme(boardHandler.Today))
	mux.HandleFunc("GET /themes/{theme}/daily/dates", withTheme(boardHandler.AvailableDates))
	mux.HandleFunc("GET /themes/{theme}/daily/{date}", withTheme(boardHandler.ByDate))
	mux.HandleFunc("POST /themes/{theme}/daily/{date}/guesses", withTheme(boardHandler.Guesses))
	mux.HandleFunc("POST /themes/{theme}/daily/{date}/validate", withTheme(boardHandler.ValidateBoard))
	mux.HandleFunc("GET /boards/{game_mode}/today", boardHandler.Today)
	mux.HandleFunc("GET /boards/{game_mode}/dates", boardHandler.AvailableDates)
	mux.HandleFunc("GET /boards/{game_mode}/{date}", boardHandler.ByDate)
	mux.HandleFunc("POST /boards/{game_mode}/{date}/guesses", boardHandler.Guesses)
	mux.HandleFunc("POST /boards/{game_mode}/{date}/validate", boardHandler.ValidateBoard)

	return &http.Server{
		Addr:              address,
		Handler:           observability.HTTPMiddleware(metrics, logger)(securityHeaders(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func NewMetricsServer(address string, metrics *observability.Metrics) *http.Server {
	mux := http.NewServeMux()
	if metrics == nil {
		metrics = observability.NewMetrics("unknown")
	}
	mux.Handle("GET /metrics", metrics.Handler())
	return operationalServer(address, mux)
}

func NewWorkerAdminServer(address string, healthHandler *handler.WorkerHealthHandler, metrics *observability.Metrics) *http.Server {
	mux := http.NewServeMux()
	if healthHandler == nil {
		healthHandler = handler.NewWorkerHealthHandler(nil)
	}
	if metrics == nil {
		metrics = observability.NewMetrics("unknown")
	}
	mux.HandleFunc("GET /health/live", healthHandler.Live)
	mux.HandleFunc("GET /health/ready", healthHandler.Ready)
	mux.Handle("GET /metrics", metrics.Handler())
	return operationalServer(address, mux)
}

func operationalServer(address string, mux http.Handler) *http.Server {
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
