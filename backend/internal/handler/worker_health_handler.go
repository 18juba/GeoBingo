package handler

import (
	"net/http"

	"GeoBingo/internal/observability"
)

type WorkerHealthHandler struct {
	status *observability.WorkerStatus
}

func NewWorkerHealthHandler(status *observability.WorkerStatus) *WorkerHealthHandler {
	return &WorkerHealthHandler{status: status}
}

func (h *WorkerHealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *WorkerHealthHandler) Ready(w http.ResponseWriter, _ *http.Request) {
	if h == nil || h.status == nil || !h.status.Ready() {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "not_ready"})
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ready"})
}
