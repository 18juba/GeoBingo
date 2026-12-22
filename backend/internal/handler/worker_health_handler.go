package handler

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
)

type WorkerStatus struct {
	ready atomic.Bool
}

func NewWorkerStatus() *WorkerStatus {
	return &WorkerStatus{}
}

func (s *WorkerStatus) MarkReady() {
	if s != nil {
		s.ready.Store(true)
	}
}

func (s *WorkerStatus) MarkUnready() {
	if s != nil {
		s.ready.Store(false)
	}
}

func (s *WorkerStatus) Ready() bool {
	return s != nil && s.ready.Load()
}

type WorkerHealthHandler struct {
	status   *WorkerStatus
	database Pinger
}

func NewWorkerHealthHandler(status *WorkerStatus, database Pinger) *WorkerHealthHandler {
	return &WorkerHealthHandler{
		status:   status,
		database: database,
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
		} else {
			checks["postgres"] = "ok"
		}
	}

	if !ready {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "not_ready", Checks: checks})
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ready", Checks: checks})
}
