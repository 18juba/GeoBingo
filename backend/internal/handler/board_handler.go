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
	"github.com/jackc/pgx/v5/pgconn"
)

const maxJSONBodyBytes = 4 << 10

type boardService interface {
	GetTodayBoard(context.Context, string) (*models.DailyBoard, error)
	GetBoardByDate(context.Context, string, string) (*models.DailyBoard, error)
	GetAvailableBoardDates(context.Context, string) (models.AvailableBoardDates, error)
	CheckGuess(context.Context, string, string, models.Guess) (models.GuessResult, error)
	CheckFullBoard(context.Context, string, string, models.BoardSubmission) (models.BoardValidationResult, error)
}

type entityRepository interface {
	ListEntities(context.Context, string) ([]models.Entity, error)
}
type BoardHandler struct {
	service  boardService
	entities entityRepository
}

type cellErrorResponse struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type invalidBoardAnswerResponse struct {
	Error string            `json:"error"`
	Cell  cellErrorResponse `json:"cell"`
}

func NewBoardHandler(boardService boardService, entities ...entityRepository) *BoardHandler {
	h := &BoardHandler{service: boardService}
	if len(entities) > 0 {
		h.entities = entities[0]
	}
	return h
}

func (h *BoardHandler) Entities(w http.ResponseWriter, r *http.Request) {
	if h.entities == nil {
		writeError(w, http.StatusServiceUnavailable, "catálogo não configurado")
		return
	}
	theme := r.PathValue("theme")
	entities, err := h.entities.ListEntities(r.Context(), theme)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	if entities == nil {
		entities = []models.Entity{}
	}
	writeJSON(w, http.StatusOK, struct {
		Theme    string          `json:"theme"`
		Entities []models.Entity `json:"entities"`
	}{theme, entities})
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

	result, err := h.service.CheckGuess(r.Context(), r.PathValue("theme"), r.PathValue("date"), guess)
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
	var postgresError *pgconn.PgError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "tempo limite da operação excedido")
	case errors.As(err, &postgresError) && (postgresError.Code == "55P03" || postgresError.Code == "57014"):
		writeError(w, http.StatusServiceUnavailable, "banco temporariamente ocupado; tente novamente")
	case errors.Is(err, repository.ErrResultNotReady), errors.Is(err, repository.ErrResultPublished):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, repository.ErrInvalidPlayerName):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, engine.ErrNoValidBoard), errors.Is(err, engine.ErrInsufficientCategories):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, engine.ErrInvalidAnswer), errors.Is(err, engine.ErrInvalidDifficulty), errors.Is(err, service.ErrInvalidSessionRequest), errors.Is(err, engine.ErrUnsupportedTheme), errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrInvalidCell), errors.Is(err, service.ErrInvalidMatrix),
		errors.Is(err, service.ErrInvalidTheme):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, engine.ErrUnknownEntity), errors.Is(err, repository.ErrSessionNotFound), errors.Is(err, repository.ErrBoardNotFound):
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

	result, err := h.service.CheckFullBoard(r.Context(), r.PathValue("theme"), date, submission)
	if err != nil {
		var invalidAnswerError *service.InvalidBoardAnswerError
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
