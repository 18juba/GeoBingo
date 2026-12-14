package handler

import (
	"GeoBingo/internal/models"
	"context"
	"net/http"
)

type rankingService interface {
	TodayLeaderboard(context.Context, string) (*models.Leaderboard, error)
}
type RankingHandler struct{ service rankingService }

func NewRankingHandler(service rankingService) *RankingHandler {
	return &RankingHandler{service: service}
}
func (h *RankingHandler) unavailable(w http.ResponseWriter) bool {
	if h == nil || h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "serviço de ranking não configurado")
		return true
	}
	return false
}
func (h *RankingHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	result, err := h.service.TodayLeaderboard(r.Context(), r.PathValue("theme"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
