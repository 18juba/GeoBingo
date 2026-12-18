package gameplay

import (
	"context"
	"errors"
	"testing"

	"GeoBingo/internal/models"
)

func TestServicePreviewFactsFiltersDerivedAndConflictingSpoilerTags(t *testing.T) {
	facts := &stubFactReader{data: map[string][]models.EntityFact{
		"BRA": {
			{ID: 1, EntityID: "BRA", Category: "capital", FactText: "Derived capital.", Source: "derived"},
			{ID: 2, EntityID: "BRA", Category: "nature", FactText: "Amazon basin.", Source: "curated", SpoilerTags: []string{"continent:South America"}},
			{ID: 3, EntityID: "BRA", Category: "language", FactText: "Lusophone.", Source: "curated", SpoilerTags: []string{"continent:South America", "language:Portuguese"}},
			{ID: 4, EntityID: "BRA", Category: "flag", FactText: "Clean fact.", Source: "curated"},
		},
		"AFG": {
			{ID: 5, EntityID: "AFG", Category: "geography", FactText: "Landlocked peaks.", Source: "curated", SpoilerTags: []string{"continent:Asia", "landlocked"}},
			{ID: 6, EntityID: "AFG", Category: "history", FactText: "Crossroads.", Source: "curated", SpoilerTags: []string{"continent:Asia"}},
		},
	}}
	snap := &models.BoardSnapshot{
		Theme: "geography",
		Rows: []models.FrozenCategory{
			{Slug: "has-coast", RuleType: "landlocked", RuleValue: "false"},
			{Slug: "portuguese", RuleType: "language", RuleValue: "Portuguese"},
			{Slug: "population-10m", RuleType: "population_min", RuleValue: "10000000"},
		},
		Columns: []models.FrozenCategory{
			{Slug: "right-driving", RuleType: "driving_side", RuleValue: "right"},
			{Slug: "independent", RuleType: "independent", RuleValue: "true"},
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
	// Derived (#1) and language-tagged (#3) must be excluded; continent-only (#2) and untagged (#4) stay!
	if len(gotBRA) != 2 || gotBRA[0].ID != 2 || gotBRA[1].ID != 4 {
		t.Fatalf("unexpected BRA preview facts: %+v", gotBRA)
	}
	if len(gotBRA[0].SpoilerTags) != 0 {
		t.Fatalf("spoiler tags must be stripped: %+v", gotBRA[0])
	}

	resAFG, err := svc.PreviewFacts(context.Background(), "s1", "pt-BR", "AFG")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	gotAFG := resAFG.Facts["AFG"]
	// Landlocked (#5) conflicts with has-coast clue, history (#6) survives.
	if len(gotAFG) != 1 || gotAFG[0].ID != 6 {
		t.Fatalf("unexpected AFG preview facts: %+v", gotAFG)
	}

	// Adding a continent clue must block continent-tagged facts too.
	snap.Rows[2] = models.FrozenCategory{Slug: "south-america", RuleType: "continent", RuleValue: "South America"}
	resBRA2, err := svc.PreviewFacts(context.Background(), "s1", "pt-BR", "BRA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resBRA2.Facts["BRA"]) != 1 || resBRA2.Facts["BRA"][0].ID != 4 {
		t.Fatalf("continent clue should block continent-tagged facts: %+v", resBRA2.Facts["BRA"])
	}

	if _, err := svc.PreviewFacts(context.Background(), "s1", "pt-BR", ""); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("expected ErrInvalidSessionRequest for empty entity_id, got %v", err)
	}
	if _, err := svc.PreviewFacts(context.Background(), "s1", "fr-FR", "BRA"); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("expected ErrInvalidSessionRequest for bad locale, got %v", err)
	}
}
