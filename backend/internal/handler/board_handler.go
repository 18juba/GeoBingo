package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/service"
)

const maxJSONBodyBytes = 4 << 10

type boardService interface {
	GetTodayBoard(context.Context, string) (*models.DailyBoard, error)
	GetBoardByDate(context.Context, string, string) (*models.DailyBoard, error)
	GetAvailableBoardDates(context.Context, string) (models.AvailableBoardDates, error)
}

type BoardHandler struct {
	service boardService
}

func NewBoardHandler(boardService boardService) *BoardHandler {
	return &BoardHandler{service: boardService}
}

func (h *BoardHandler) Today(w http.ResponseWriter, r *http.Request) {
	board, err := h.service.GetTodayBoard(r.Context(), r.PathValue("theme"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) ByDate(w http.ResponseWriter, r *http.Request) {
	board, err := h.service.GetBoardByDate(r.Context(), r.PathValue("theme"), r.PathValue("date"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) AvailableDates(w http.ResponseWriter, r *http.Request) {
	dates, err := h.service.GetAvailableBoardDates(r.Context(), r.PathValue("theme"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dates)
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
	case errors.Is(err, engine.ErrNoValidBoard), errors.Is(err, engine.ErrInsufficientCategories):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, engine.ErrInvalidAnswer), errors.Is(err, engine.ErrInvalidDifficulty), errors.Is(err, service.ErrInvalidSessionRequest), errors.Is(err, engine.ErrUnsupportedTheme), errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrInvalidCell),
		errors.Is(err, service.ErrInvalidTheme):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, engine.ErrUnknownEntity), errors.Is(err, repository.ErrSessionNotFound), errors.Is(err, repository.ErrBoardNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		slog.ErrorContext(r.Context(), "falha interna ao processar requisição", "route", r.Pattern, "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno do servidor")
	}
}
