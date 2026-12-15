package integration_test

import (
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/catalog/importer"
	"GeoBingo/internal/modules/gameplay"
	"context"
	"errors"
	"testing"
	"time"
)

func TestGameplayEnhancementsMigrationCategoriesRarityAndChallenges(t *testing.T) {
	pool := testPool(t)
	for n := 4; n <= 14; n++ {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if err := importer.RunSeeder(ctx, pool, "../../countries.json"); err != nil {
		t.Fatalf("RunSeeder failed: %v", err)
	}
	if _, err := importer.RunCountryFactsSeeder(ctx, pool, "../../countries.json"); err != nil {
		t.Fatalf("RunCountryFactsSeeder failed: %v", err)
	}

	mods := newTestModules(pool)
	boardSvc := newTestBoardService(mods, nil, time.UTC)
	sessionSvc := newTestSessionService(mods, boardSvc)
	sessionSvc.SetFactReader(mods.Catalog)
	curatedCount, err := mods.Catalog.ImportCuratedFactsFile(ctx, "geography", "../../data/facts/geography.curated.json", false)
	if err != nil {
		t.Fatalf("ImportCuratedFactsFile failed: %v", err)
	}
	if curatedCount != 2250 {
		t.Fatalf("expected 2250 curated facts, got %d", curatedCount)
	}

	// Verify new categories load with non-empty candidates.
	cat, err := mods.Catalog.LoadCatalog(ctx, "geography")
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	newSlugs := map[string]int{}
	for _, c := range cat.Categories {
		newSlugs[c.Slug] = len(cat.Candidates[c.ID])
	}
	for _, slug := range []string{"brics", "g20", "caribbean", "southeast-asia", "monarchy", "republic", "federal-state"} {
		if newSlugs[slug] < 5 {
			t.Fatalf("expected >=5 candidates for new category %q, got %d", slug, newSlugs[slug])
		}
	}

	// Verify daily submit records rarity and gates review until finished.
	today := time.Now().UTC()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	board, err := boardSvc.EnsureBoardForDate(ctx, "geography", today)
	if err != nil {
		t.Fatalf("EnsureBoardForDate failed: %v", err)
	}
	s1, err := sessionSvc.Create(ctx, "geography", models.SessionRequest{Modality: "daily", Date: today.Format("2006-01-02")})
	if err != nil {
		t.Fatalf("Create daily session failed: %v", err)
	}
	if _, err := sessionSvc.Review(ctx, s1.ID); !errors.Is(err, gameplay.ErrReviewNotReady) {
		t.Fatalf("expected ErrReviewNotReady while session active, got %v", err)
	}

	// Solve a valid unique 3x3 matrix from the frozen snapshot via backtracking.
	var picked [9]string
	used := map[string]bool{}
	var solve func(int) bool
	solve = func(idx int) bool {
		if idx == 9 {
			return true
		}
		for _, cand := range board.Snapshot.Cells[idx] {
			if used[cand] {
				continue
			}
			used[cand] = true
			picked[idx] = cand
			if solve(idx + 1) {
				return true
			}
			delete(used, cand)
			picked[idx] = ""
		}
		return false
	}
	if !solve(0) {
		t.Fatal("could not find valid unique 3x3 solution for generated board")
	}
	matrix := [][]string{picked[0:3], picked[3:6], picked[6:9]}
	submitRes, err := sessionSvc.Submit(ctx, s1.ID, models.BoardSubmission{Matrix: matrix})
	if err != nil || !submitRes.Won {
		t.Fatalf("Submit failed: res=%+v err=%v", submitRes, err)
	}
	review, err := sessionSvc.Review(ctx, s1.ID)
	if err != nil {
		t.Fatalf("Review after finish failed: %v", err)
	}
	if len(review.Examples) != 9 || len(review.Rarity) != 9 || review.Rarity[0] == nil || review.Rarity[0].Percentage != 100 {
		t.Fatalf("unexpected review payload: %+v", review)
	}

	// Verify friend challenge creation, lookup, and session play.
	challenge, err := sessionSvc.CreateChallenge(ctx, "geography", models.ChallengeRequest{Difficulty: "any"})
	if err != nil || challenge.Code == "" {
		t.Fatalf("CreateChallenge failed: %+v %v", challenge, err)
	}
	fetched, err := sessionSvc.GetChallenge(ctx, "geography", challenge.Code)
	if err != nil || fetched.Code != challenge.Code {
		t.Fatalf("GetChallenge failed: %+v %v", fetched, err)
	}
	cs, err := sessionSvc.Create(ctx, "geography", models.SessionRequest{Modality: "challenge", ChallengeCode: challenge.Code})
	if err != nil || cs.Modality != "challenge" || cs.ChallengeCode != challenge.Code {
		t.Fatalf("Create challenge session failed: %+v %v", cs, err)
	}

	// Verify public catalog facts lookup returns curated facts first.
	facts, err := mods.Catalog.ListEntityFacts(ctx, "geography", "pt-BR", []string{"BRA", "JPN"})
	if err != nil || len(facts["BRA"]) < 3 || facts["BRA"][0].Source != "curated" {
		t.Fatalf("unexpected curated facts lookup: %+v %v", facts["BRA"], err)
	}
}
