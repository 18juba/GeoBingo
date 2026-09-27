package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/service"
)

const maxJSONBodyBytes = 4 << 10

type boardService interface {
	GetTodayBoard(context.Context, string) (*models.DailyBoard, error)
	GetBoardByDate(context.Context, string, string) (*models.DailyBoard, error)
	GetAvailableBoardDates(context.Context, string) (models.AvailableBoardDates, error)
	CheckGuess(context.Context, string, string, models.Guess) (models.GuessResult, error)
	CheckFullBoard(context.Context, string, string, models.BoardSubmission) (models.BoardValidationResult, error)
}

type BoardHandler struct {
	service boardService
}

type cellErrorResponse struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type invalidBoardCountryResponse struct {
	Error string            `json:"error"`
	Cell  cellErrorResponse `json:"cell"`
}

func NewBoardHandler(boardService boardService) *BoardHandler {
	return &BoardHandler{service: boardService}
}

func (h *BoardHandler) Today(w http.ResponseWriter, r *http.Request) {
	board, err := h.service.GetTodayBoard(r.Context(), r.PathValue("game_mode"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) ByDate(w http.ResponseWriter, r *http.Request) {
	board, err := h.service.GetBoardByDate(r.Context(), r.PathValue("game_mode"), r.PathValue("date"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) AvailableDates(w http.ResponseWriter, r *http.Request) {
	dates, err := h.service.GetAvailableBoardDates(r.Context(), r.PathValue("game_mode"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dates)
}

func (h *BoardHandler) Guesses(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var guess models.Guess
	if err := decoder.Decode(&guess); err != nil {
		writeError(w, http.StatusBadRequest, requestBodyErrorMessage(err, "corpo JSON inválido"))
		return
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		writeError(w, http.StatusBadRequest, requestBodyErrorMessage(err, "o corpo deve conter um único objeto JSON"))
		return
	}

	result, err := h.service.CheckGuess(r.Context(), r.PathValue("game_mode"), r.PathValue("date"), guess)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func ensureSingleJSONValue(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errors.New("valor JSON adicional")
	}
	return err
}

func requestBodyErrorMessage(err error, fallback string) string {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		return fmt.Sprintf("o corpo da requisição excede o limite de %d bytes", maxJSONBodyBytes)
	}
	return fallback
}

func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrInvalidCell),
		errors.Is(err, service.ErrInvalidCountry),
		errors.Is(err, service.ErrInvalidGameMode):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrBoardNotFound),
		errors.Is(err, repository.ErrCountryNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		slog.ErrorContext(r.Context(), "falha interna ao processar requisição", "route", r.Pattern, "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno do servidor")
	}
}

func (h *BoardHandler) ValidateBoard(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var submission models.BoardSubmission
	if err := decoder.Decode(&submission); err != nil {
		writeError(w, http.StatusBadRequest, requestBodyErrorMessage(err, "corpo da requisição inválido"))
		return
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		writeError(w, http.StatusBadRequest, requestBodyErrorMessage(err, "o corpo deve conter um único objeto JSON"))
		return
	}

	result, err := h.service.CheckFullBoard(r.Context(), r.PathValue("game_mode"), date, submission)
	if err != nil {
		var invalidCountryError *service.InvalidBoardCountryError
		if errors.As(err, &invalidCountryError) {
			writeJSON(w, http.StatusBadRequest, invalidBoardCountryResponse{
				Error: invalidCountryError.Error(),
				Cell: cellErrorResponse{
					Row: invalidCountryError.Row, Column: invalidCountryError.Column,
				},
			})
			return
		}

		if errors.Is(err, repository.ErrBoardNotFound) {
			http.Error(w, `{"error": "tabuleiro não encontrado para esta data"}`, http.StatusNotFound)
			return
		}

		if errors.Is(err, service.ErrInvalidDate) ||
			errors.Is(err, service.ErrInvalidCountry) ||
			errors.Is(err, service.ErrInvalidMatrix) ||
			errors.Is(err, service.ErrInvalidGameMode) {
			http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
			return
		}

		slog.ErrorContext(r.Context(), "falha interna ao validar tabuleiro", "route", r.Pattern, "error", err)
		http.Error(w, `{"error": "erro interno no servidor"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		slog.ErrorContext(r.Context(), "falha interna ao validar tabuleiro", "route", r.Pattern, "error", err)
		http.Error(w, `{"error": "erro interno no servidor"}`, http.StatusInternalServerError)
	}
}
