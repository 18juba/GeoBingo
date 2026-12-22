package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(context.Context) error { return s.err }

func TestWorkerHealthReadyChangesAfterSchedulerStarts(t *testing.T) {
	status := NewWorkerStatus()
	handler := NewWorkerHealthHandler(status, nil)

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

func TestWorkerHealthReadyChecksPostgres(t *testing.T) {
	status := NewWorkerStatus()
	status.MarkReady()

	okHandler := NewWorkerHealthHandler(status, stubPinger{})
	rec := httptest.NewRecorder()
	okHandler.Ready(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 com DB saudável, recebeu %d", rec.Code)
	}

	failHandler := NewWorkerHealthHandler(status, stubPinger{err: errors.New("connection refused")})
	rec = httptest.NewRecorder()
	failHandler.Ready(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava 503 com DB indisponível, recebeu %d", rec.Code)
	}
	var payload healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Checks["postgres"] != "error" || payload.Checks["scheduler"] != "ok" {
		t.Fatalf("checks inesperados: %+v", payload.Checks)
	}
}

func TestAPIHealthReadyAllowsDisabledRedis(t *testing.T) {
	handler := NewHealthHandler(stubPinger{}, nil)
	rec := httptest.NewRecorder()
	handler.Ready(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 sem redis configurado, recebeu %d", rec.Code)
	}
	var payload healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Checks["postgres"] != "ok" || payload.Checks["redis"] != "disabled" {
		t.Fatalf("checks inesperados: %+v", payload.Checks)
	}
}
