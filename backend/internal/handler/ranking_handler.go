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
func (h *RankingHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.TodayLeaderboard(r.Context(), r.PathValue("theme"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
