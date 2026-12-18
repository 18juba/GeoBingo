package gameplay

import (
	"GeoBingo/internal/models"
	"context"
	"strings"
)

// PreviewFacts returns approved curated facts for an entity during an active game.
// Derived facts are always excluded and spoiler tags are stripped from the response.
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
	curated := make([]models.EntityFact, 0, len(loaded[entityID]))
	for _, fact := range loaded[entityID] {
		if fact.Source != "curated" {
			continue
		}
		fact.SpoilerTags = nil
		curated = append(curated, fact)
	}
	if len(curated) > 0 {
		facts[entityID] = curated
	}
	return &models.SessionFactsResponse{
		Theme:  session.Theme,
		Locale: locale,
		Facts:  facts,
	}, nil
}
