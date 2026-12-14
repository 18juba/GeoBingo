package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	readinessTimeout     = 2 * time.Second
	optionalRedisTimeout = 500 * time.Millisecond
)

type Pinger interface {
	Ping(context.Context) error
}

type HealthHandler struct {
	database Pinger
	redis    Pinger
	metrics  healthMetrics
}

type healthMetrics interface {
	SetDependency(string, bool)
}

type healthResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

type redisPinger struct {
	client *redis.Client
}

func NewHealthHandler(database Pinger, redisClient *redis.Client) *HealthHandler {
	return NewHealthHandlerWithMetrics(database, redisClient, nil)
}

func NewHealthHandlerWithMetrics(database Pinger, redisClient *redis.Client, metrics healthMetrics) *HealthHandler {
	var redisChecker Pinger
	if redisClient != nil {
		redisChecker = redisPinger{client: redisClient}
	}
	return &HealthHandler{
		database: database,
		redis:    redisChecker,
		metrics:  metrics,
	}
}

func (p redisPinger) Ping(ctx context.Context) error {
	return p.client.Ping(ctx).Err()
}

func (h *HealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	checks := make(map[string]string, 2)
	ready := true

	if h == nil || h.database == nil {
		checks["postgres"] = "unavailable"
		ready = false
		if h != nil && h.metrics != nil {
			h.metrics.SetDependency("postgres", false)
		}
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		err := h.database.Ping(ctx)
		cancel()
		if err != nil {
			slog.ErrorContext(r.Context(), "PostgreSQL readiness check falhou", "error", err)
			checks["postgres"] = "error"
			ready = false
			if h.metrics != nil {
				h.metrics.SetDependency("postgres", false)
			}
		} else {
			checks["postgres"] = "ok"
			if h.metrics != nil {
				h.metrics.SetDependency("postgres", true)
			}
		}
	}

	if h == nil || h.redis == nil {
		checks["redis"] = "disabled"
		if h != nil && h.metrics != nil {
			h.metrics.SetDependency("redis", false)
		}
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), optionalRedisTimeout)
		err := h.redis.Ping(ctx)
		cancel()
		if err != nil {
			slog.WarnContext(r.Context(), "Redis readiness check degradado", "error", err)
			checks["redis"] = "degraded"
			if h.metrics != nil {
				h.metrics.SetDependency("redis", false)
			}
		} else {
			checks["redis"] = "ok"
			if h.metrics != nil {
				h.metrics.SetDependency("redis", true)
			}
		}
	}

	if !ready {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{
			Status: "not_ready",
			Checks: checks,
		})
		return
	}

	writeJSON(w, http.StatusOK, healthResponse{
		Status: "ready",
		Checks: checks,
	})
}
