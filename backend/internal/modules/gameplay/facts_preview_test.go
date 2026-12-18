package gameplay

import (
	"context"
	"errors"
	"testing"

	"GeoBingo/internal/models"
)

func TestServicePreviewFactsReturnsAllCuratedAndExcludesDerived(t *testing.T) {
	facts := &stubFactReader{data: map[string][]models.EntityFact{
		"BRA": {
			{ID: 1, EntityID: "BRA", Category: "capital", FactText: "Derived capital.", Source: "derived"},
			{ID: 2, EntityID: "BRA", Category: "nature", FactText: "Amazon basin.", Source: "curated", SpoilerTags: []string{"continent:South America"}},
			{ID: 3, EntityID: "BRA", Category: "language", FactText: "Lusophone.", Source: "curated", SpoilerTags: []string{"continent:South America", "language:Portuguese"}},
			{ID: 4, EntityID: "BRA", Category: "flag", FactText: "Clean fact.", Source: "curated"},
		},
	}}
	snap := &models.BoardSnapshot{
		Theme: "geography",
		Rows: []models.FrozenCategory{
			{Slug: "south-america", RuleType: "continent", RuleValue: "South America"},
			{Slug: "portuguese", RuleType: "language", RuleValue: "Portuguese"},
			{Slug: "population-10m", RuleType: "population_min", RuleValue: "10000000"},
		},
		Columns: []models.FrozenCategory{
			{Slug: "has-coast", RuleType: "landlocked", RuleValue: "false"},
			{Slug: "right-driving", RuleType: "driving_side", RuleValue: "right"},
			{Slug: "un-member", RuleType: "un_member", RuleValue: "true"},
		},
	}
	repo := &fakeSessionRepo{
		session: &models.Session{
			Theme:    "geography",
			Modality: "daily",
			Finished: false,
			Snapshot: snap,
		},
	}
	svc := NewService(repo, nil, nil, nil)
	svc.SetFactReader(facts)

	res, err := svc.PreviewFacts(context.Background(), "s1", "pt-BR", "bra")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	gotBRA := res.Facts["BRA"]
	// Derived (#1) must be excluded; all curated facts (#2, #3, #4) must be returned with tags stripped.
	if len(gotBRA) != 3 || gotBRA[0].ID != 2 || gotBRA[1].ID != 3 || gotBRA[2].ID != 4 {
		t.Fatalf("unexpected BRA preview facts: %+v", gotBRA)
	}
	for _, fact := range gotBRA {
		if len(fact.SpoilerTags) != 0 {
			t.Fatalf("spoiler tags must be stripped: %+v", fact)
		}
	}

	if _, err := svc.PreviewFacts(context.Background(), "s1", "pt-BR", ""); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("expected ErrInvalidSessionRequest for empty entity_id, got %v", err)
	}
	if _, err := svc.PreviewFacts(context.Background(), "s1", "fr-FR", "BRA"); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("expected ErrInvalidSessionRequest for bad locale, got %v", err)
	}
}
