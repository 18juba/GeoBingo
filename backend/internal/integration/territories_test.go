package integration_test

import (
	"GeoBingo/internal/models"
	catalogmodule "GeoBingo/internal/modules/catalog"

	"context"
	"os"
	"testing"
	"time"
)

func TestTerritoryCanBePlayedInSnapshotAndSession(t *testing.T) {
	pool := testPool(t)
	fixtures(t, pool)
	applyMigration(t, pool, 4)
	applyMigration(t, pool, 6)
	applyMigration(t, pool, 5)
	ctx := context.Background()
	repo := newTestModules(pool)
	categories, err := repo.Catalog.GetActiveCategories(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	selected := []models.Category{}
	for _, c := range categories {
		if c.RuleType == "population_min" {
			selected = append(selected, c)
		}
	}
	catalog, err := repo.Catalog.LoadCatalog(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	board, err := repo.Boards.SaveSnapshotBoard(ctx, "geography", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), catalog.Snapshot(selected[:3], selected[3:6]))
	if err != nil {
		t.Fatal(err)
	}
	if board.Rules.EligibleEntities != "countries_and_territories" {
		t.Fatal("wrong rules")
	}
	boards := newTestBoardService(repo, nil, time.UTC)
	result, err := boards.CheckGuess(ctx, "geography", "2020-01-01", models.Guess{AnswerID: "LLL"})
	if err != nil || !result.Correct {
		t.Fatal("territory rejected by snapshot", err)
	}
	session, err := repo.Gameplay.CreateSession(ctx, "geography", "daily", &board.ID, board.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	guess, err := repo.Gameplay.SessionGuess(ctx, session.ID, models.Guess{AnswerID: "LLL"})
	if err != nil || !guess.Correct {
		t.Fatal("territory rejected by session", err)
	}
	// Independence and UN membership remain separate facts, and unknown values
	// must not be interpreted as a false classification.
	if _, err := pool.Exec(ctx, `UPDATE countries SET is_un_member=TRUE WHERE id='LLL'`); err != nil {
		t.Fatal(err)
	}
	independentFalse := models.Category{RuleType: "independent", RuleValue: "false"}
	unTrue := models.Category{RuleType: "un_member", RuleValue: "true"}
	if correct, err := catalogmodule.NewGeographyDomain(pool).CountryMatches(ctx, "LLL", independentFalse, unTrue); err != nil || !correct {
		t.Fatal("independence conflated with UN membership", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE countries SET is_independent=NULL,is_un_member=NULL WHERE id='LLL'`); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"independent", "un_member"} {
		for _, value := range []string{"true", "false"} {
			category := models.Category{RuleType: kind, RuleValue: value}
			if correct, err := catalogmodule.NewGeographyDomain(pool).CountryMatches(ctx, "LLL", category, category); err != nil || correct {
				t.Fatal("unknown classification matched", kind, value, err)
			}
		}
	}
	domain := catalogmodule.NewGeographyDomain(pool)
	for _, kind := range []string{"independent", "un_member"} {
		if err := domain.ValidateCategory(models.Category{Slug: "invalid", Label: "Invalid", GroupKey: "test", GameMode: "geography", RuleType: kind, RuleValue: "unknown"}); err == nil {
			t.Fatal("invalid boolean accepted", kind)
		}
	}
	raw, err := os.ReadFile("../../db/migrations/000005_add_independence_and_un_categories.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(raw)); err != nil {
		t.Fatal(err)
	}
	applyMigration(t, pool, 5)
}
