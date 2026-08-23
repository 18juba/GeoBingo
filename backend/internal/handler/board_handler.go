package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/service"
)

const maxGuessBodyBytes = 4 << 10

type boardService interface {
	GetTodayBoard(context.Context) (*models.DailyBoard, error)
	GetBoardByDate(context.Context, string) (*models.DailyBoard, error)
	CheckGuess(context.Context, string, models.Guess) (models.GuessResult, error)
}

type BoardHandler struct {
	service boardService
}

func NewBoardHandler(boardService boardService) *BoardHandler {
	return &BoardHandler{service: boardService}
}

func (h *BoardHandler) Today(w http.ResponseWriter, r *http.Request) {
	board, err := h.service.GetTodayBoard(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) ByDate(w http.ResponseWriter, r *http.Request) {
	board, err := h.service.GetBoardByDate(r.Context(), r.PathValue("date"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) Guess(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxGuessBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var guess models.Guess
	if err := decoder.Decode(&guess); err != nil {
		writeError(w, http.StatusBadRequest, "corpo JSON inválido")
		return
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		writeError(w, http.StatusBadRequest, "o corpo deve conter um único objeto JSON")
		return
	}

	result, err := h.service.CheckGuess(r.Context(), r.PathValue("date"), guess)
	if err != nil {
		writeServiceError(w, err)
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

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrInvalidCell),
		errors.Is(err, service.ErrInvalidCountry):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrBoardNotFound),
		errors.Is(err, repository.ErrCountryNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno do servidor")
	}
}
