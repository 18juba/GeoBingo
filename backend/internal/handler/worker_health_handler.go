package handler

import (
	"context"
	"log/slog"
	"net/http"

	"GeoBingo/internal/observability"
)

type WorkerHealthHandler struct {
	status   *observability.WorkerStatus
	database Pinger
	metrics  healthMetrics
}

func NewWorkerHealthHandler(status *observability.WorkerStatus) *WorkerHealthHandler {
	return &WorkerHealthHandler{status: status}
}

func NewWorkerHealthHandlerWithDeps(status *observability.WorkerStatus, database Pinger, metrics healthMetrics) *WorkerHealthHandler {
	return &WorkerHealthHandler{
		status:   status,
		database: database,
		metrics:  metrics,
	}
}

func (h *WorkerHealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *WorkerHealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	checks := map[string]string{}
	ready := h != nil && h.status != nil && h.status.Ready()
	if ready {
		checks["scheduler"] = "ok"
	} else {
		checks["scheduler"] = "starting"
	}

	if h != nil && h.database != nil {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		err := h.database.Ping(ctx)
		cancel()
		if err != nil {
			slog.ErrorContext(r.Context(), "PostgreSQL readiness check do worker falhou", "error", err)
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

	if !ready {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "not_ready", Checks: checks})
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ready", Checks: checks})
}
