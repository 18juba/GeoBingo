package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"

	"testing"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
)

type healthPingerStub struct {
	err   error
	calls int
}

func (s *healthPingerStub) Ping(ctx context.Context) error {
	s.calls++
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("esperava timeout no contexto")
	}
	return s.err
}

type boardHandlerServiceStub struct {
	availableDates models.AvailableBoardDates
	availableMode  string
	todayErr       error
}

func (s *boardHandlerServiceStub) GetTodayBoard(context.Context, string) (*models.DailyBoard, error) {
	return nil, s.todayErr
}

func (s *boardHandlerServiceStub) GetBoardByDate(context.Context, string, string) (*models.DailyBoard, error) {
	return nil, nil
}

func (s *boardHandlerServiceStub) GetAvailableBoardDates(_ context.Context, mode string) (models.AvailableBoardDates, error) {
	s.availableMode = mode
	return s.availableDates, nil
}

func TestAvailableDatesReturnsDatesForRequestedMode(t *testing.T) {
	service := &boardHandlerServiceStub{
		availableDates: models.AvailableBoardDates{
			Theme: "geography",
			Dates: []string{"2026-08-27", "2026-08-29"},
		},
	}
	handler := NewBoardHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/themes/geography/daily/dates", nil)
	request.SetPathValue("theme", "geography")
	response := httptest.NewRecorder()

	handler.AvailableDates(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebeu %d", response.Code)
	}
	var result models.AvailableBoardDates
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("resposta JSON inválida: %v", err)
	}
	if service.availableMode != "geography" {
		t.Fatalf("esperava modo geography, recebeu %q", service.availableMode)
	}
	if len(result.Dates) != 2 || result.Dates[0] != "2026-08-27" || result.Dates[1] != "2026-08-29" {
		t.Fatalf("datas inesperadas: %#v", result.Dates)
	}
}

func TestTodayReturnsNotFoundWhenBoardDoesNotExist(t *testing.T) {
	service := &boardHandlerServiceStub{todayErr: repository.ErrBoardNotFound}
	handler := NewBoardHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/themes/geography/daily/today", nil)
	request.SetPathValue("theme", "geography")
	response := httptest.NewRecorder()

	handler.Today(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("esperava status 404, recebeu %d", response.Code)
	}
}

func TestLiveReturnsOKWithoutCheckingDependencies(t *testing.T) {
	database := &healthPingerStub{}
	health := NewHealthHandler(database, nil)
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	response := httptest.NewRecorder()

	health.Live(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebeu %d", response.Code)
	}
	var result healthResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("resposta JSON inválida: %v", err)
	}
	if result.Status != "ok" {
		t.Fatalf("status inesperado: %q", result.Status)
	}
	if database.calls != 0 {
		t.Fatalf("liveness não deveria consultar dependências, recebeu %d chamadas", database.calls)
	}
}

func TestReadyReturnsOKWhenPostgresIsAvailableAndRedisIsOptional(t *testing.T) {
	database := &healthPingerStub{}
	health := NewHealthHandler(database, nil)
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()

	health.Ready(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebeu %d", response.Code)
	}
	var result healthResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("resposta JSON inválida: %v", err)
	}
	if result.Status != "ready" || result.Checks["postgres"] != "ok" || result.Checks["redis"] != "disabled" {
		t.Fatalf("resposta inesperada: %#v", result)
	}
	if database.calls != 1 {
		t.Fatalf("esperava um ping no PostgreSQL, recebeu %d", database.calls)
	}
}

func TestReadyReturnsServiceUnavailableWhenPostgresFails(t *testing.T) {
	database := &healthPingerStub{err: errors.New("banco indisponível")}
	redis := &healthPingerStub{err: errors.New("redis indisponível")}
	health := &HealthHandler{database: database, redis: redis}
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()

	health.Ready(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava status 503, recebeu %d", response.Code)
	}
	var result healthResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("resposta JSON inválida: %v", err)
	}
	if result.Status != "not_ready" || result.Checks["postgres"] != "error" || result.Checks["redis"] != "degraded" {
		t.Fatalf("resposta inesperada: %#v", result)
	}
}

func TestReadyStaysAvailableWhenOptionalRedisFails(t *testing.T) {
	database := &healthPingerStub{}
	redis := &healthPingerStub{err: errors.New("redis indisponível")}
	health := &HealthHandler{database: database, redis: redis}
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()

	health.Ready(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebeu %d", response.Code)
	}
	var result healthResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("resposta JSON inválida: %v", err)
	}
	if result.Status != "ready" || result.Checks["redis"] != "degraded" {
		t.Fatalf("resposta inesperada: %#v", result)
	}
}
