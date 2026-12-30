package catalog

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"testing"
)

type achievementsTestDomain struct{}

func (achievementsTestDomain) Load(context.Context) (*engine.Catalog, error) {
	c := &engine.Catalog{
		Theme:     "achievements-test",
		EntityIDs: []string{"BRA", "USA", "FRA", "VAT", "DEU", "GBR", "CAN", "JPN", "AUS"},
		Categories: []models.Category{
			{ID: 1, Slug: "nato", Label: "OTAN", GroupKey: "membership", GameMode: "achievements-test"},
			{ID: 2, Slug: "un-member", Label: "ONU", GroupKey: "un-membership", GameMode: "achievements-test"},
			{ID: 3, Slug: "not-un-member", Label: "Fora da ONU", GroupKey: "un-membership", GameMode: "achievements-test"},
			{ID: 4, Slug: "europe", Label: "Europa", GroupKey: "continent", GameMode: "achievements-test"},
			{ID: 5, Slug: "independent", Label: "País independente", GroupKey: "independence", GameMode: "achievements-test"},
			{ID: 6, Slug: "non-independent", Label: "Território não independente", GroupKey: "independence", GameMode: "achievements-test"},
		},
		Candidates: map[int64][]string{
			1: {"USA", "FRA"},
			2: {"BRA", "USA", "FRA"},
			3: {"VAT"},
			4: {"FRA", "DEU"},
			5: {"BRA", "USA", "FRA", "DEU", "GBR", "CAN"},
			6: {"JPN", "AUS", "BRA", "USA", "FRA", "DEU"},
		},
		Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "test"},
	}
	if err := c.Seal(); err != nil {
		return nil, err
	}
	return c, nil
}

func (achievementsTestDomain) Normalize(v string) (string, error)     { return v, nil }
func (achievementsTestDomain) ValidateCategory(models.Category) error { return nil }

func TestGroupAchievementsExposesOnlyAggregatesAndSkipsNotUN(t *testing.T) {
	svc := NewService(nil)
	if err := svc.RegisterDomain("achievements-test", achievementsTestDomain{}); err != nil {
		t.Fatal(err)
	}

	resp, err := svc.GroupAchievements(context.Background(), "achievements-test", []string{"USA", "FRA"})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(resp.Groups) != 4 {
		t.Fatalf("esperava 4 grupos (nato, un-member, independent e non-independent), recebeu %+v", resp.Groups)
	}
	if resp.Groups[0].Slug != "nato" || resp.Groups[0].Unlocked != 2 || resp.Groups[0].Total != 2 || !resp.Groups[0].Completed {
		t.Fatalf("grupo nato inesperado: %+v", resp.Groups[0])
	}
	if resp.Groups[1].Slug != "un-member" || resp.Groups[1].Unlocked != 2 || resp.Groups[1].Total != 3 || resp.Groups[1].Completed {
		t.Fatalf("grupo un-member inesperado: %+v", resp.Groups[1])
	}
	if resp.Groups[2].Slug != "independent" || resp.Groups[2].Unlocked != 2 || resp.Groups[2].Total != 6 {
		t.Fatalf("grupo independent inesperado: %+v", resp.Groups[2])
	}
	if resp.Groups[3].Slug != "non-independent" || resp.Groups[3].Unlocked != 2 || resp.Groups[3].Total != 6 {
		t.Fatalf("grupo non-independent inesperado: %+v", resp.Groups[3])
	}
}
