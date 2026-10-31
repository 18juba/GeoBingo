package integration_test

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	catalogmodule "GeoBingo/internal/modules/catalog"

	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Test-only adapter proves that the full persistence and gameplay pipeline can
// use a different entity schema without adding football conditions to the core.
type footballFixtureDomain struct{ repo *testModules }

func (d *footballFixtureDomain) Load(ctx context.Context) (*engine.Catalog, error) {
	categories, err := d.repo.Catalog.GetActiveCategories(ctx, "fixture-sport")
	if err != nil {
		return nil, err
	}
	catalog := &engine.Catalog{Theme: "fixture-sport", Categories: categories, Candidates: map[int64][]string{}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "players"}}
	for i := 1; i <= 12; i++ {
		catalog.EntityIDs = append(catalog.EntityIDs, fmt.Sprintf("player-%02d", i))
	}
	for _, c := range categories {
		catalog.Candidates[c.ID] = append([]string{}, catalog.EntityIDs...)
	}
	return catalog, nil
}
func (*footballFixtureDomain) Normalize(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if !strings.HasPrefix(value, "player-") {
		return "", engine.ErrInvalidAnswer
	}
	return value, nil
}
func (*footballFixtureDomain) ValidateCategory(c models.Category) error {
	if c.GameMode != "fixture-sport" || c.RuleType != "club" {
		return engine.ErrUnsupportedTheme
	}
	return nil
}
func TestNewThemeUsesSameBackendWithLongEntityIdentifiers(t *testing.T) {
	pool := testPool(t)
	applyMigration(t, pool, 4)
	applyMigration(t, pool, 6)
	applyMigration(t, pool, 5)
	ctx := context.Background()
	repo := newTestModules(pool)
	if err := repo.Catalog.RegisterDomain("fixture-sport", &footballFixtureDomain{repo}); err != nil {
		t.Fatal(err)
	}
	definitions := []catalogmodule.CategoryDefinition{}
	for i := 1; i <= 6; i++ {
		key := fmt.Sprintf("club-%d", i)
		definitions = append(definitions, catalogmodule.CategoryDefinition{FrozenCategory: models.FrozenCategory{Slug: key, Label: key, GroupKey: key, RuleType: "club", RuleValue: key, GameMode: "fixture-sport"}, IsActive: true})
	}
	if err := repo.Catalog.ImportCategories(ctx, "fixture-sport", definitions, false); err != nil {
		t.Fatal(err)
	}
	boards := newTestBoardService(repo, nil, time.UTC)
	board, err := boards.GeneratePastBoard(ctx, "fixture-sport", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if board.Theme != "fixture-sport" || board.Rules.EligibleEntities != "players" {
		t.Fatal("geography rules leaked to football")
	}
	result, err := boards.CheckGuess(ctx, "fixture-sport", "2026-01-01", models.Guess{Row: 0, Column: 0, AnswerID: " PLAYER-01 "})
	if err != nil || !result.Correct {
		t.Fatal(result, err)
	}
	matrix := solveSnapshot(t, board.Snapshot)
	validation, err := boards.CheckFullBoard(ctx, "fixture-sport", "2026-01-01", models.BoardSubmission{Matrix: matrix})
	if err != nil || !validation.Won {
		t.Fatal(validation, err)
	}
	sessions := newTestSessionService(repo, boards)
	session, err := sessions.Create(ctx, "fixture-sport", models.SessionRequest{Modality: "practice", Difficulty: "medium"})
	if err != nil {
		t.Fatal(err)
	}
	guess, err := sessions.Guess(ctx, session.ID, models.Guess{Row: 0, Column: 0, AnswerID: "player-01"})
	if err != nil || !guess.Correct {
		t.Fatal(guess, err)
	}
}
