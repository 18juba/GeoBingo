package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"GeoBingo/internal/models"
	"GeoBingo/internal/service"
)

type fakeBoardService struct {
	board  *models.DailyBoard
	result models.GuessResult
	err    error
	guess  models.Guess
	date   string
}

func (f *fakeBoardService) GetTodayBoard(context.Context) (*models.DailyBoard, error) {
	return f.board, f.err
}

func (f *fakeBoardService) GetBoardByDate(_ context.Context, date string) (*models.DailyBoard, error) {
	f.date = date
	return f.board, f.err
}

func (f *fakeBoardService) CheckGuess(_ context.Context, date string, guess models.Guess) (models.GuessResult, error) {
	f.date, f.guess = date, guess
	return f.result, f.err
}

func TestTodayReturnsBoardAsJSON(t *testing.T) {
	fake := &fakeBoardService{board: &models.DailyBoard{ID: 7, PlayDate: time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)}}
	h := NewBoardHandler(fake)
	request := httptest.NewRequest(http.MethodGet, "/boards/today", nil)
	response := httptest.NewRecorder()

	h.Today(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), `"id":7`) {
		t.Fatalf("unexpected response: %s", response.Body.String())
	}
}

func TestGuessReturnsCorrectResult(t *testing.T) {
	fake := &fakeBoardService{result: models.GuessResult{Correct: true}}
	h := NewBoardHandler(fake)
	request := httptest.NewRequest(http.MethodPost, "/boards/2026-08-24/guesses", strings.NewReader(`{"row":0,"column":1,"country_id":"BRA"}`))
	request.SetPathValue("date", "2026-08-24")
	response := httptest.NewRecorder()

	h.Guess(response, request)

	if response.Code != http.StatusOK || response.Body.String() != "{\"correct\":true}\n" {
		t.Fatalf("status/body = %d %q", response.Code, response.Body.String())
	}
	if fake.date != "2026-08-24" || fake.guess.CountryID != "BRA" || fake.guess.Column != 1 {
		t.Fatalf("unexpected service input: date=%q guess=%+v", fake.date, fake.guess)
	}
}

func TestGuessRejectsUnknownJSONField(t *testing.T) {
	h := NewBoardHandler(&fakeBoardService{})
	request := httptest.NewRequest(http.MethodPost, "/boards/2026-08-24/guesses", strings.NewReader(`{"row":0,"column":1,"country_id":"BRA","player_id":"x"}`))
	request.SetPathValue("date", "2026-08-24")
	response := httptest.NewRecorder()

	h.Guess(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestServiceValidationErrorReturnsBadRequest(t *testing.T) {
	h := NewBoardHandler(&fakeBoardService{err: service.ErrInvalidCell})
	request := httptest.NewRequest(http.MethodPost, "/boards/2026-08-24/guesses", strings.NewReader(`{"row":3,"column":0,"country_id":"BRA"}`))
	request.SetPathValue("date", "2026-08-24")
	response := httptest.NewRecorder()

	h.Guess(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestUnexpectedErrorDoesNotLeakDetails(t *testing.T) {
	h := NewBoardHandler(&fakeBoardService{err: errors.New("database password leaked")})
	response := httptest.NewRecorder()

	h.Today(response, httptest.NewRequest(http.MethodGet, "/boards/today", nil))

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "password") {
		t.Fatalf("internal error leaked: %s", response.Body.String())
	}
}
