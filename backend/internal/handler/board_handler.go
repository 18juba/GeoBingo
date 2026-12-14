package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/boards"
)

type boardService interface {
	GetTodayBoard(context.Context, string) (*models.DailyBoard, error)
	GetBoardByDate(context.Context, string, string) (*models.DailyBoard, error)
	GetAvailableBoardDates(context.Context, string) (models.AvailableBoardDates, error)
	CheckGuess(context.Context, string, string, models.Guess) (models.GuessResult, error)
	CheckFullBoard(context.Context, string, string, models.BoardSubmission) (models.BoardValidationResult, error)
}

type BoardHandler struct{ service boardService }

type cellErrorResponse struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type invalidBoardAnswerResponse struct {
	Error string            `json:"error"`
	Cell  cellErrorResponse `json:"cell"`
}

func NewBoardHandler(service boardService) *BoardHandler { return &BoardHandler{service: service} }

func (h *BoardHandler) unavailable(w http.ResponseWriter) bool {
	if h == nil || h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "serviço de tabuleiros não configurado")
		return true
	}
	return false
}

func (h *BoardHandler) Today(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	board, err := h.service.GetTodayBoard(r.Context(), r.PathValue("theme"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) ByDate(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	board, err := h.service.GetBoardByDate(r.Context(), r.PathValue("theme"), r.PathValue("date"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (h *BoardHandler) AvailableDates(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	dates, err := h.service.GetAvailableBoardDates(r.Context(), r.PathValue("theme"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dates)
}

func (h *BoardHandler) Guesses(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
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

	result, err := h.service.CheckGuess(r.Context(), r.PathValue("theme"), r.PathValue("date"), guess)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *BoardHandler) ValidateBoard(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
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

	result, err := h.service.CheckFullBoard(r.Context(), r.PathValue("theme"), date, submission)
	if err != nil {
		var invalidAnswerError *boards.InvalidBoardAnswerError
		if errors.As(err, &invalidAnswerError) {
			writeJSON(w, http.StatusBadRequest, invalidBoardAnswerResponse{
				Error: invalidAnswerError.Error(),
				Cell: cellErrorResponse{
					Row: invalidAnswerError.Row, Column: invalidAnswerError.Column,
				},
			})
			return
		}

		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
