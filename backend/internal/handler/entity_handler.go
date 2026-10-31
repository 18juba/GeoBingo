package handler

import (
	"GeoBingo/internal/models"
	"context"
	"net/http"
)

type entityCatalog interface {
	ListEntities(context.Context, string) ([]models.Entity, error)
}
type EntityHandler struct{ catalog entityCatalog }

func NewEntityHandler(catalog entityCatalog) *EntityHandler { return &EntityHandler{catalog: catalog} }
func (h *EntityHandler) Entities(w http.ResponseWriter, r *http.Request) {
	if h.catalog == nil {
		writeError(w, http.StatusServiceUnavailable, "catálogo não configurado")
		return
	}
	theme := r.PathValue("theme")
	entities, err := h.catalog.ListEntities(r.Context(), theme)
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
