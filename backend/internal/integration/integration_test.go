package integration_test

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	catalogmodule "GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/gameplay"

	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for isolated PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("geobingo_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(); _, _ = admin.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); admin.Close() })
	applyMigration(t, pool, 1)
	applyMigration(t, pool, 2)
	applyMigration(t, pool, 3)
	return pool
}
func applyMigration(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	files, err := filepath.Glob(fmt.Sprintf("../../db/migrations/%06d_*.up.sql", n))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), string(raw)); err != nil {
		t.Fatalf("migration %d: %v", n, err)
	}
}

// applyMigrationsFrom brings the schema up to date, starting at migration n.
func applyMigrationsFrom(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	for ; n <= latestMigration(t); n++ {
		applyMigration(t, pool, n)
	}
}
func latestMigration(t *testing.T) int {
	t.Helper()
	files, err := filepath.Glob("../../db/migrations/*.up.sql")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	return len(files)
}
func revertMigration(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	files, err := filepath.Glob(fmt.Sprintf("../../db/migrations/%06d_*.down.sql", n))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), string(raw)); err != nil {
		t.Fatalf("revert migration %d: %v", n, err)
	}
}
func fixtures(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < 12; i++ {
		id := strings.Repeat(string(rune('A'+i)), 3)
		continent := "Africa"
		if i >= 6 {
			continent = "Europe"
		}
		languages, currencies, memberships, borders, timezones, driving := []string{"English"}, []string{"EUR"}, []string{"nato"}, []string{"AAA", "BBB"}, []string{"UTC", "UTC+1"}, "right"
		if i == 11 {
			languages = []string{}
			currencies = []string{}
			memberships = []string{}
			borders = []string{}
			timezones = []string{}
			driving = "left"
		}
		_, err := pool.Exec(ctx, `INSERT INTO countries(id,name,continent,is_independent,population,area_km2,latitude,longitude,is_landlocked,driving_side,borders,languages,currencies,timezones,memberships,is_un_member) VALUES($1,$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`, id, continent, i != 11, int64(i*100), float64(i*10), float64(i-6), float64(i-6), i%2 == 0, driving, borders, languages, currencies, timezones, memberships, i != 11)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE categories SET is_active=FALSE`); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 6; i++ {
		_, err := pool.Exec(ctx, `INSERT INTO categories(slug,label,group_key,rule_type,rule_value,game_mode) VALUES($1,$1,$1,'population_min','0','geography')`, fmt.Sprintf("test-%d", i))
		if err != nil {
			t.Fatal(err)
		}
	}
}
func TestPostgresRulesSnapshotsAdministrationAndSessions(t *testing.T) {
	pool := testPool(t)
	fixtures(t, pool)
	ctx := context.Background()
	repo := newTestModules(pool)
	categories, err := repo.Catalog.GetActiveCategories(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	ids := []int64{}
	for _, c := range categories {
		ids = append(ids, c.ID)
	}
	date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Existing boards must be frozen by the migration itself.
	if _, err := pool.Exec(ctx, `INSERT INTO daily_boards(game_mode,play_date,row_category_ids,column_category_ids) VALUES('geography',$1,$2,$3)`, date, ids[:3], ids[3:]); err != nil {
		t.Fatal(err)
	}
	applyMigration(t, pool, 4)
	applyMigration(t, pool, 6)
	board, err := repo.Boards.GetDailyBoardByDate(ctx, "geography", date)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Snapshot.Cells) != 9 || len(board.Snapshot.Cells[0]) != 11 {
		t.Fatal("legacy board not frozen correctly")
	}
	// Verify the real SQL semantics, including exclusive maximum boundaries,
	// nullable data, category-specific independence and UN membership.
	rules := []struct {
		kind, value string
		yes, no     string
	}{
		{"independent", "true", "AAA", "LLL"}, {"independent", "false", "LLL", "AAA"},
		{"un_member", "true", "AAA", "LLL"}, {"un_member", "false", "LLL", "AAA"},
		{"continent", "Africa", "AAA", "GGG"}, {"language", "English", "AAA", "LLL"},
		{"currency", "EUR", "BBB", "LLL"}, {"membership", "nato", "CCC", "LLL"},
		{"driving_side", "right", "AAA", "LLL"}, {"landlocked", "true", "AAA", "BBB"},
		{"border_count_min", "2", "AAA", "LLL"}, {"timezone_count_min", "2", "BBB", "LLL"},
		{"population_min", "100", "BBB", "AAA"}, {"population_max", "100", "AAA", "BBB"},
		{"area_min", "10", "BBB", "AAA"}, {"area_max", "10", "AAA", "BBB"},
		{"latitude_sign", "positive", "GGG", "FFF"}, {"latitude_sign", "negative", "FFF", "GGG"},
		{"longitude_sign", "positive", "GGG", "FFF"}, {"longitude_sign", "negative", "FFF", "GGG"},
	}
	all := models.Category{RuleType: "population_min", RuleValue: "0"}
	if correct, err := catalogmodule.NewGeographyDomain(pool).CountryMatches(ctx, "LLL", all, all); err != nil || !correct {
		t.Fatal("territory excluded by global eligibility", err)
	}
	for _, rule := range rules {
		t.Run(rule.kind+rule.value, func(t *testing.T) {
			c := models.Category{RuleType: rule.kind, RuleValue: rule.value}
			yes, err := catalogmodule.NewGeographyDomain(pool).CountryMatches(ctx, rule.yes, c, all)
			if err != nil || !yes {
				t.Fatal(yes, err)
			}
			no, err := catalogmodule.NewGeographyDomain(pool).CountryMatches(ctx, rule.no, c, all)
			if err != nil || no {
				t.Fatal(no, err)
			}
			candidates, err := catalogmodule.NewGeographyDomain(pool).CandidateCountryIDs(ctx, c, all)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, id := range candidates {
				if id == rule.no {
					t.Fatal("invalid candidate")
				}
				if id == rule.yes {
					found = true
				}
			}
			if !found {
				t.Fatal("expected candidate missing")
			}
		})
	}
	if _, err := pool.Exec(ctx, `UPDATE countries SET population=NULL WHERE id='KKK'`); err != nil {
		t.Fatal(err)
	}
	if correct, err := catalogmodule.NewGeographyDomain(pool).CountryMatches(ctx, "KKK", all, all); err != nil || correct {
		t.Fatal("NULL should not match", err)
	}
	catalog, err := repo.Catalog.LoadCatalog(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := engine.Generate(ctx, catalog, 99, "easy", 100)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := repo.Boards.SaveSnapshotBoard(ctx, "geography", date.AddDate(0, 0, 1), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	version := generated.DatasetVersion
	if _, err := pool.Exec(ctx, `UPDATE countries SET population=-1 WHERE id='AAA';UPDATE categories SET label='changed',rule_value='999999' WHERE slug LIKE 'test-%'`); err != nil {
		t.Fatal(err)
	}
	again, err := repo.Boards.GetDailyBoardByDate(ctx, "geography", date.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if again.DatasetVersion != version || again.RowCategories[0].Label == "changed" {
		t.Fatal("published categories changed")
	}
	if correct, err := engine.Match(again.Snapshot, 0, 0, "AAA"); err != nil || !correct {
		t.Fatal("accepted answer changed", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE daily_boards SET snapshot='{}' WHERE id=$1`, generated.ID); err == nil {
		t.Fatal("snapshot mutation allowed")
	}
	definitions, err := repo.Catalog.ListCategories(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	item := catalogmodule.CategoryDefinition{FrozenCategory: models.FrozenCategory{Slug: "admin-test", Label: "Admin", GroupKey: "admin", RuleType: "landlocked", RuleValue: "true", GameMode: "geography"}, IsActive: true}
	if err := repo.Catalog.ImportCategories(ctx, "geography", []catalogmodule.CategoryDefinition{item}, true); err != nil {
		t.Fatal(err)
	}
	after, err := repo.Catalog.ListCategories(ctx, "geography")
	if err != nil || len(after) != len(definitions) {
		t.Fatal("dry run wrote data", err)
	}
	invalid := item
	invalid.Slug = "invalid"
	invalid.RuleType = "sql-injection"
	if err := repo.Catalog.ImportCategories(ctx, "geography", []catalogmodule.CategoryDefinition{item, invalid}, false); err == nil {
		t.Fatal("accepted invalid rule")
	}
	after, _ = repo.Catalog.ListCategories(ctx, "geography")
	if len(after) != len(definitions) {
		t.Fatal("non-atomic import")
	}
	if err := repo.Catalog.ImportCategories(ctx, "geography", []catalogmodule.CategoryDefinition{item}, false); err != nil {
		t.Fatal(err)
	}
	applyMigration(t, pool, 5)
	applyMigrationsFrom(t, pool, 7)
	session, err := repo.Gameplay.CreateSession(ctx, gameplay.NewSession{Theme: "geography", Modality: "daily", BoardID: &generated.ID, Snapshot: generated.Snapshot})
	if err != nil {
		t.Fatal(err)
	}
	// Two simultaneous correct guesses compete for the same answer. Exactly one
	// may be recorded even when both transactions start together.
	var wg sync.WaitGroup
	results := make(chan *models.SessionGuessResult, 2)
	failures := make(chan error, 2)
	for col := 0; col < 2; col++ {
		wg.Add(1)
		go func(col int) {
			defer wg.Done()
			result, err := repo.Gameplay.SessionGuess(ctx, session.ID, models.Guess{Row: 0, Column: col, AnswerID: "AAA"})
			if err != nil {
				failures <- err
			} else {
				results <- result
			}
		}(col)
	}
	wg.Wait()
	close(results)
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	correct := 0
	for result := range results {
		if result.Correct {
			correct++
		}
	}
	if correct != 1 {
		t.Fatal("concurrent duplicate answers accepted", correct)
	}
	loaded, err := repo.Gameplay.GetSession(ctx, session.ID)
	if err != nil || loaded.Attempts != 2 {
		t.Fatal("lost attempts", err)
	}
	payload, err := json.Marshal(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "entity_ids") || strings.Contains(string(payload), "rule_value") || strings.Contains(string(payload), "\"cells\"") {
		t.Fatal("session leaked solutions")
	}
	if _, err := pool.Exec(ctx, `UPDATE game_sessions SET expires_at=NOW()-interval '1 second' WHERE id=$1`, session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Gameplay.GetSession(ctx, session.ID); err != gameplay.ErrSessionNotFound {
		t.Fatal(err)
	}
	if count, err := repo.Gameplay.PruneSessions(ctx); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	// Every migration since the snapshots must be reversible, and repeatable.
	for n := latestMigration(t); n >= 4; n-- {
		revertMigration(t, pool, n)
	}
	applyMigrationsFrom(t, pool, 4)
}
