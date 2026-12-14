package handler

import (
	"context"
	"net/http"

	"GeoBingo/internal/models"
)

type boardService interface {
	GetTodayBoard(context.Context, string) (*models.DailyBoard, error)
	GetBoardByDate(context.Context, string, string) (*models.DailyBoard, error)
	GetAvailableBoardDates(context.Context, string) (models.AvailableBoardDates, error)
}

type BoardHandler struct{ service boardService }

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
