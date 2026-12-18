package gameplay

import (
	"GeoBingo/internal/models"
	"context"
	"strings"
)

func blockedSpoilerKeys(snapshot *models.BoardSnapshot) map[string]struct{} {
	blocked := make(map[string]struct{})
	if snapshot == nil {
		return blocked
	}
	clues := make([]models.FrozenCategory, 0, len(snapshot.Rows)+len(snapshot.Columns))
	clues = append(clues, snapshot.Rows...)
	clues = append(clues, snapshot.Columns...)
	for _, cat := range clues {
		switch cat.RuleType {
		case "continent", "subregion":
			blocked["continent"] = struct{}{}
			if val := strings.ToLower(strings.TrimSpace(cat.RuleValue)); val != "" {
				blocked["continent:"+val] = struct{}{}
				blocked["subregion:"+val] = struct{}{}
			}
		case "language":
			blocked["language"] = struct{}{}
			if val := strings.ToLower(strings.TrimSpace(cat.RuleValue)); val != "" {
				blocked["language:"+val] = struct{}{}
			}
		case "currency":
			blocked["currency"] = struct{}{}
			if val := strings.ToLower(strings.TrimSpace(cat.RuleValue)); val != "" {
				blocked["currency:"+val] = struct{}{}
			}
		case "membership":
			if slug := strings.ToLower(strings.TrimSpace(cat.Slug)); slug != "" {
				blocked[slug] = struct{}{}
			}
			if val := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(cat.RuleValue), " ", "-")); val != "" {
				blocked[val] = struct{}{}
			}
		case "driving_side":
			blocked["driving-side"] = struct{}{}
		case "independent":
			blocked["independent"] = struct{}{}
			blocked["non-independent"] = struct{}{}
		case "un_member":
			blocked["un-member"] = struct{}{}
			blocked["not-un-member"] = struct{}{}
		case "landlocked":
			blocked["landlocked"] = struct{}{}
			blocked["coast"] = struct{}{}
		case "border_count_min":
			blocked["borders"] = struct{}{}
		case "timezone_count_min":
			blocked["timezones"] = struct{}{}
		case "population_min", "population_max":
			blocked["population"] = struct{}{}
		case "area_min", "area_max":
			blocked["area"] = struct{}{}
		case "latitude_sign":
			blocked["south-hemisphere"] = struct{}{}
			blocked["north-hemisphere"] = struct{}{}
		case "longitude_sign":
			blocked["east-hemisphere"] = struct{}{}
			blocked["west-hemisphere"] = struct{}{}
		case "government_contains":
			blocked["government"] = struct{}{}
			blocked["monarchy"] = struct{}{}
			blocked["republic"] = struct{}{}
			blocked["federal-state"] = struct{}{}
		}
	}
	return blocked
}

func factConflictsWithBoard(tags []string, blocked map[string]struct{}) bool {
	if len(tags) == 0 || len(blocked) == 0 {
		return false
	}
	for _, raw := range tags {
		tag := strings.ToLower(strings.TrimSpace(raw))
		if tag == "" {
			continue
		}
		if _, hit := blocked[tag]; hit {
			return true
		}
		if prefix, _, hasColon := strings.Cut(tag, ":"); hasColon {
			if _, hit := blocked[prefix]; hit {
				return true
			}
		}
	}
	return false
}

// PreviewFacts returns approved curated facts for an entity during an active game,
// excluding any fact whose spoiler_tags collide with the session board's clues.
// Spoiler tags themselves are stripped from the returned response.
func (s *Service) PreviewFacts(ctx context.Context, id, locale, entityID string) (*models.SessionFactsResponse, error) {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		locale = "pt-BR"
	}
	if !isSupportedFactLocale(locale) {
		return nil, ErrInvalidSessionRequest
	}
	entityID = strings.TrimSpace(entityID)
	if entityID == "" {
		return nil, ErrInvalidSessionRequest
	}
	session, err := s.repo.GetSession(ctx, id)
	if err != nil {
		return nil, err
	}
	if session.Theme == "geography" {
		entityID = strings.ToUpper(entityID)
	}
	facts := map[string][]models.EntityFact{}
	if s.facts == nil {
		return &models.SessionFactsResponse{Theme: session.Theme, Locale: locale, Facts: facts}, nil
	}
	loaded, err := s.facts.ListEntityFacts(ctx, session.Theme, locale, []string{entityID})
	if err != nil {
		return nil, err
	}
	blocked := blockedSpoilerKeys(session.Snapshot)
	safe := make([]models.EntityFact, 0, len(loaded[entityID]))
	for _, fact := range loaded[entityID] {
		if fact.Source != "curated" {
			continue
		}
		if factConflictsWithBoard(fact.SpoilerTags, blocked) {
			continue
		}
		fact.SpoilerTags = nil
		safe = append(safe, fact)
	}
	if len(safe) > 0 {
		facts[entityID] = safe
	}
	return &models.SessionFactsResponse{
		Theme:  session.Theme,
		Locale: locale,
		Facts:  facts,
	}, nil
}
