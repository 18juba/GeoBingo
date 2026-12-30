package catalog

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"strings"
)

const maxAchievementLookupIDs = 400

// GroupAchievements computes aggregate badge progress for active membership categories
// without revealing which entities belong to any category.
func (r *Service) GroupAchievements(ctx context.Context, theme string, ids []string) (*models.AchievementsResponse, error) {
	loaded, err := r.LoadCatalog(ctx, theme)
	if err != nil {
		return nil, err
	}
	unlocked := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		if len(unlocked) >= maxAchievementLookupIDs {
			break
		}
		trimmed := strings.TrimSpace(raw)
		if theme == "geography" {
			trimmed = strings.ToUpper(trimmed)
		}
		if trimmed != "" {
			unlocked[trimmed] = struct{}{}
		}
	}

	groups := make([]models.GroupAchievement, 0)
	for _, cat := range loaded.Categories {
		if cat.GroupKey != "membership" && cat.GroupKey != "un-membership" && cat.GroupKey != "independence" {
			continue
		}
		if cat.Slug == "not-un-member" {
			continue
		}
		members := loaded.Candidates[cat.ID]
		total := len(members)
		if total == 0 {
			continue
		}
		count := 0
		for _, memberID := range members {
			if _, ok := unlocked[memberID]; ok {
				count++
			}
		}
		groups = append(groups, models.GroupAchievement{
			Slug:      cat.Slug,
			Label:     cat.Label,
			Unlocked:  count,
			Total:     total,
			Completed: count >= total,
		})
	}
	if loaded.Theme == "" {
		return nil, engine.ErrUnsupportedTheme
	}
	return &models.AchievementsResponse{Theme: loaded.Theme, Groups: groups}, nil
}
