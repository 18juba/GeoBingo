package handler

import (
	"GeoBingo/internal/models"
	"context"
	"net/http"
	"strings"
)

const (
	maxPublicFactLookupIDs  = 50
	maxAchievementLookupIDs = 400
)

type entityCatalog interface {
	ListEntities(context.Context, string) ([]models.Entity, error)
	ListEntityFacts(context.Context, string, string, []string) (map[string][]models.EntityFact, error)
	GroupAchievements(context.Context, string, []string) (*models.AchievementsResponse, error)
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

func (h *EntityHandler) Facts(w http.ResponseWriter, r *http.Request) {
	if h.catalog == nil {
		writeError(w, http.StatusServiceUnavailable, "catálogo não configurado")
		return
	}
	theme := r.PathValue("theme")
	query := r.URL.Query()
	locale := strings.TrimSpace(query.Get("locale"))
	if locale == "" {
		locale = "pt-BR"
	}
	if locale != "pt-BR" && locale != "en-US" && locale != "es-ES" {
		writeError(w, http.StatusBadRequest, "locale inválido")
		return
	}
	rawIDs := strings.TrimSpace(query.Get("ids"))
	if rawIDs == "" {
		writeError(w, http.StatusBadRequest, "informe ao menos um identificador em ids")
		return
	}
	parts := strings.Split(rawIDs, ",")
	ids := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if theme == "geography" {
			trimmed = strings.ToUpper(trimmed)
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		ids = append(ids, trimmed)
	}
	if len(ids) == 0 || len(ids) > maxPublicFactLookupIDs {
		writeError(w, http.StatusBadRequest, "quantidade de identificadores inválida")
		return
	}
	facts, err := h.catalog.ListEntityFacts(r.Context(), theme, locale, ids)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	if facts == nil {
		facts = map[string][]models.EntityFact{}
	}
	writeJSON(w, http.StatusOK, models.SessionFactsResponse{
		Theme:  theme,
		Locale: locale,
		Facts:  facts,
	})
}

func (h *EntityHandler) Achievements(w http.ResponseWriter, r *http.Request) {
	if h.catalog == nil {
		writeError(w, http.StatusServiceUnavailable, "catálogo não configurado")
		return
	}
	var request models.AchievementsRequest
	if !decodeJSONBodyWithLimit(w, r, &request, 16<<10) {
		return
	}
	if len(request.IDs) > maxAchievementLookupIDs {
		writeError(w, http.StatusBadRequest, "quantidade de identificadores inválida")
		return
	}
	resp, err := h.catalog.GroupAchievements(r.Context(), r.PathValue("theme"), request.IDs)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
