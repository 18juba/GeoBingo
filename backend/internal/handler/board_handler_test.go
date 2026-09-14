package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
)

type boardHandlerServiceStub struct {
	validateCalls  int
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

func (s *boardHandlerServiceStub) CheckGuess(context.Context, string, string, models.Guess) (models.GuessResult, error) {
	return models.GuessResult{}, nil
}

func (s *boardHandlerServiceStub) CheckFullBoard(context.Context, string, string, models.BoardSubmission) (models.BoardValidationResult, error) {
	s.validateCalls++
	return models.BoardValidationResult{Won: true}, nil
}

func TestValidateBoardRejectsOversizedBody(t *testing.T) {
	service := &boardHandlerServiceStub{}
	handler := NewBoardHandler(service)
	body := `{"matrix":[["AAA","BBB","CCC"],["DDD","EEE","FFF"],["GGG","HHH","III"]]}` + strings.Repeat(" ", maxJSONBodyBytes)

	request := httptest.NewRequest(http.MethodPost, "/boards/2026-08-29/validate", strings.NewReader(body))
	response := httptest.NewRecorder()

	handler.ValidateBoard(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("esperava status 400, recebeu %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), "excede o limite") {
		t.Fatalf("esperava mensagem de limite excedido, recebeu %q", response.Body.String())
	}
	if service.validateCalls != 0 {
		t.Fatal("o serviço não deveria ser chamado para um corpo acima do limite")
	}
}

func TestAvailableDatesReturnsDatesForRequestedMode(t *testing.T) {
	service := &boardHandlerServiceStub{
		availableDates: models.AvailableBoardDates{
			GameMode: "geography",
			Dates:    []string{"2026-08-27", "2026-08-29"},
		},
	}
	handler := NewBoardHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/boards/geography/dates", nil)
	request.SetPathValue("game_mode", "geography")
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
	request := httptest.NewRequest(http.MethodGet, "/boards/geography/today", nil)
	request.SetPathValue("game_mode", "geography")
	response := httptest.NewRecorder()

	handler.Today(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("esperava status 404, recebeu %d", response.Code)
	}
}
