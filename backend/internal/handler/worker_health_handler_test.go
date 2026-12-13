package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"GeoBingo/internal/observability"
)

func TestWorkerHealthReadyChangesAfterSchedulerStarts(t *testing.T) {
	status := observability.NewWorkerStatus()
	handler := NewWorkerHealthHandler(status)

	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()
	handler.Ready(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava status 503 antes do scheduler, recebeu %d", response.Code)
	}

	status.MarkReady()
	response = httptest.NewRecorder()
	handler.Ready(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200 após iniciar scheduler, recebeu %d", response.Code)
	}
}
