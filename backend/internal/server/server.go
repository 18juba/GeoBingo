package server

import (
	"log/slog"
	"net/http"
	"time"

	"GeoBingo/internal/handler"
	"GeoBingo/internal/observability"
)

type Handlers struct {
	Boards   *handler.BoardHandler
	Entities *handler.EntityHandler
	Sessions *handler.SessionHandler
	Ranking  *handler.RankingHandler
	Health   *handler.HealthHandler
}

func New(address string, handlers Handlers) *http.Server {
	return NewWithObservability(address, handlers, nil, nil)
}

func NewWithObservability(address string, handlers Handlers, metrics *observability.Metrics, logger *slog.Logger) *http.Server {
	if handlers.Health == nil {
		handlers.Health = handler.NewHealthHandler(nil, nil)
	}
	if handlers.Boards == nil {
		handlers.Boards = handler.NewBoardHandler(nil)
	}
	if handlers.Entities == nil {
		handlers.Entities = handler.NewEntityHandler(nil)
	}

	mux := http.NewServeMux()
	if handlers.Sessions != nil {
		mux.HandleFunc("POST /themes/{theme}/sessions", handlers.Sessions.Create)
		mux.HandleFunc("POST /themes/{theme}/challenges", handlers.Sessions.CreateChallenge)
		mux.HandleFunc("GET /themes/{theme}/challenges/{code}", handlers.Sessions.GetChallenge)
		mux.HandleFunc("POST /themes/{theme}/challenges/{code}/join", handlers.Sessions.JoinChallenge)
		mux.HandleFunc("POST /themes/{theme}/challenges/{code}/start", handlers.Sessions.StartChallenge)
		mux.HandleFunc("POST /themes/{theme}/challenges/{code}/progress", handlers.Sessions.UpdateChallengeProgress)
		mux.HandleFunc("GET /challenges/{code}", handlers.Sessions.GetChallenge)
		mux.HandleFunc("POST /challenges/{code}/join", handlers.Sessions.JoinChallenge)
		mux.HandleFunc("POST /challenges/{code}/start", handlers.Sessions.StartChallenge)
		mux.HandleFunc("POST /challenges/{code}/progress", handlers.Sessions.UpdateChallengeProgress)
		mux.HandleFunc("POST /backups", handlers.Sessions.CreateBackup)
		mux.HandleFunc("GET /backups/{code}", handlers.Sessions.GetBackup)
		mux.HandleFunc("GET /sessions/{id}", handlers.Sessions.Get)
		mux.HandleFunc("POST /sessions/{id}/guesses", handlers.Sessions.Guess)
		mux.HandleFunc("POST /sessions/{id}/submit", handlers.Sessions.Submit)
		mux.HandleFunc("GET /sessions/{id}/result", handlers.Sessions.Result)
		mux.HandleFunc("POST /sessions/{id}/result", handlers.Sessions.PublishResult)
		mux.HandleFunc("GET /sessions/{id}/facts", handlers.Sessions.Facts)
		mux.HandleFunc("GET /sessions/{id}/preview-facts", handlers.Sessions.PreviewFacts)
		mux.HandleFunc("GET /sessions/{id}/review", handlers.Sessions.Review)
	}
	if handlers.Ranking != nil {
		mux.HandleFunc("GET /themes/{theme}/daily/today/leaderboard", handlers.Ranking.Leaderboard)
		mux.HandleFunc("GET /themes/{theme}/daily/{date}/leaderboard", handlers.Ranking.LeaderboardByDate)
	}
	mux.HandleFunc("GET /health/live", handlers.Health.Live)
	mux.HandleFunc("GET /health/ready", handlers.Health.Ready)
	mux.HandleFunc("GET /themes/{theme}/entities", handlers.Entities.Entities)
	mux.HandleFunc("GET /themes/{theme}/facts", handlers.Entities.Facts)
	mux.HandleFunc("GET /themes/{theme}/daily/today", handlers.Boards.Today)
	mux.HandleFunc("GET /themes/{theme}/daily/dates", handlers.Boards.AvailableDates)
	mux.HandleFunc("GET /themes/{theme}/daily/{date}", handlers.Boards.ByDate)
	limiter := newIPRateLimiter(RateLimitConfigFromEnv())
	return &http.Server{
		Addr:              address,
		Handler:           requestDeadline(requestTimeout, observability.HTTPMiddleware(metrics, logger)(rateLimitMiddleware(limiter, securityHeaders(mux)))),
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
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
