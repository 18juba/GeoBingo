package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"GeoBingo/internal/models"
)

type boardHandlerServiceStub struct {
	validateCalls int
}

func (s *boardHandlerServiceStub) GetTodayBoard(context.Context) (*models.DailyBoard, error) {
	return nil, nil
}

func (s *boardHandlerServiceStub) GetBoardByDate(context.Context, string) (*models.DailyBoard, error) {
	return nil, nil
}

func (s *boardHandlerServiceStub) CheckGuess(context.Context, string, models.Guess) (models.GuessResult, error) {
	return models.GuessResult{}, nil
}

func (s *boardHandlerServiceStub) CheckFullBoard(context.Context, string, models.BoardSubmission) (models.BoardValidationResult, error) {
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
