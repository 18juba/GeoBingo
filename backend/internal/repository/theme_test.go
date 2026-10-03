package repository_test

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/service"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Test-only adapter proves that the full persistence and gameplay pipeline can
// use a different entity schema without adding football conditions to the core.
type footballFixtureDomain struct{ repo *repository.GameRepository }

func (d *footballFixtureDomain) Load(ctx context.Context) (*engine.Catalog, error) {
	categories, err := d.repo.GetActiveCategories(ctx, "football")
	if err != nil {
		return nil, err
	}
	catalog := &engine.Catalog{Theme: "football", Categories: categories, Candidates: map[int64][]string{}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "players"}}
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
	if c.GameMode != "football" || c.RuleType != "club" {
		return engine.ErrUnsupportedTheme
	}
	return nil
}
func TestNewThemeUsesSameBackendWithLongEntityIdentifiers(t *testing.T) {
	pool := testPool(t)
	applyMigration(t, pool, 4)
	applyMigration(t, pool, 5)
	ctx := context.Background()
	repo := repository.NewGameRepository(pool)
	if err := repo.RegisterDomain("football", &footballFixtureDomain{repo}); err != nil {
		t.Fatal(err)
	}
	definitions := []repository.CategoryDefinition{}
	for i := 1; i <= 6; i++ {
		key := fmt.Sprintf("club-%d", i)
		definitions = append(definitions, repository.CategoryDefinition{FrozenCategory: models.FrozenCategory{Slug: key, Label: key, GroupKey: key, RuleType: "club", RuleValue: key, GameMode: "football"}, IsActive: true})
	}
	if err := repo.ImportCategories(ctx, "football", definitions, false); err != nil {
		t.Fatal(err)
	}
	boards := service.NewBoardService(repo, nil, time.UTC)
	board, err := boards.GeneratePastBoard(ctx, "football", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if board.Theme != "football" || board.Rules.EligibleEntities != "players" {
		t.Fatal("geography rules leaked to football")
	}
	sessions := service.NewSessionService(repo, boards)
	daily, err := sessions.Create(ctx, "football", models.SessionRequest{Modality: "daily", Date: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	matrix := solveSnapshot(t, board.Snapshot)
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			result, err := sessions.Guess(ctx, daily.ID, models.Guess{Row: row, Column: col, AnswerID: " " + strings.ToUpper(matrix[row][col]) + " "})
			if err != nil || !result.Correct {
				t.Fatal(result, err)
			}
			if row == 2 && col == 2 && !result.Session.Won {
				t.Fatal("daily session did not finish")
			}
		}
	}
	session, err := sessions.Create(ctx, "football", models.SessionRequest{Modality: "practice", Difficulty: "medium"})
	if err != nil {
		t.Fatal(err)
	}
	guess, err := sessions.Guess(ctx, session.ID, models.Guess{Row: 0, Column: 0, AnswerID: "player-01"})
	if err != nil || !guess.Correct {
		t.Fatal(guess, err)
	}
}
