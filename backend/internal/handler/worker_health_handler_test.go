package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"GeoBingo/internal/observability"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(context.Context) error { return s.err }

type stubHealthMetrics struct {
	statuses map[string]bool
}

func (s *stubHealthMetrics) SetDependency(name string, up bool) {
	if s.statuses == nil {
		s.statuses = map[string]bool{}
	}
	s.statuses[name] = up
}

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

	status.MarkUnready()
	response = httptest.NewRecorder()
	handler.Ready(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava status 503 após MarkUnready, recebeu %d", response.Code)
	}
}

func TestWorkerHealthReadyChecksPostgresAndUpdatesMetrics(t *testing.T) {
	status := observability.NewWorkerStatus()
	status.MarkReady()
	metrics := &stubHealthMetrics{}

	okHandler := NewWorkerHealthHandlerWithDeps(status, stubPinger{}, metrics)
	rec := httptest.NewRecorder()
	okHandler.Ready(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 com DB saudável, recebeu %d", rec.Code)
	}
	if !metrics.statuses["postgres"] {
		t.Fatalf("esperava métrica postgres=true, recebeu %+v", metrics.statuses)
	}

	failHandler := NewWorkerHealthHandlerWithDeps(status, stubPinger{err: errors.New("connection refused")}, metrics)
	rec = httptest.NewRecorder()
	failHandler.Ready(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava 503 com DB indisponível, recebeu %d", rec.Code)
	}
	if metrics.statuses["postgres"] {
		t.Fatalf("esperava métrica postgres=false, recebeu %+v", metrics.statuses)
	}
	var payload healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Checks["postgres"] != "error" || payload.Checks["scheduler"] != "ok" {
		t.Fatalf("checks inesperados: %+v", payload.Checks)
	}
}

func TestAPIHealthReadyReportsDisabledRedisMetric(t *testing.T) {
	metrics := &stubHealthMetrics{}
	handler := NewHealthHandlerWithMetrics(stubPinger{}, nil, metrics)
	rec := httptest.NewRecorder()
	handler.Ready(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 sem redis configurado, recebeu %d", rec.Code)
	}
	if !metrics.statuses["postgres"] {
		t.Fatalf("esperava postgres=true, recebeu %+v", metrics.statuses)
	}
	up, exists := metrics.statuses["redis"]
	if !exists || up {
		t.Fatalf("esperava métrica redis=false quando redis=nil, recebeu %+v", metrics.statuses)
	}
}
