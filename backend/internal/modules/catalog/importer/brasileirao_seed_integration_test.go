package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"GeoBingo/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func brasileiraoTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL seed tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := fmt.Sprintf("brasileirao_seed_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, name := range []string{"000001_create_countries_table", "000002_create_daily_boards", "000003_add_game_mode_to_daily_boards", "000004_freeze_boards_and_sessions", "000005_add_independence_and_un_categories", "000006_add_results_and_timer", "000007_create_brasileirao_tables", "000008_football_categories", "000009_rename_football_theme", "000010_conmebol", "000011_entity_images", "000012_relax_football_season_upper_bound"} {
		migration, err := os.ReadFile("../../../../db/migrations/" + name + ".up.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}

func writeBrasileiraoFixture(t *testing.T, dataset *models.BrasileiraoDataset) string {
	t.Helper()
	raw, err := json.Marshal(dataset)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "brasileirao.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBrasileiraoSeedIdempotenceUpdatesAndNulls(t *testing.T) {
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	dataset := fixtureBrasileirao(t)
	file := writeBrasileiraoFixture(t, dataset)
	for i := 0; i < 2; i++ {
		result, err := RunBrasileiraoSeeder(ctx, pool, file)
		if err != nil {
			t.Fatal(err)
		}
		if result.Clubs != 4 || result.Seasons != 2 || result.Matches != 3 {
			t.Fatal(result)
		}
	}
	for table, want := range map[string]int{"brasileirao_clubs": 4, "brasileirao_seasons": 2, "brasileirao_matches": 3, "brasileirao_imports": 1} {
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != want {
			t.Fatal(table, count, err)
		}
	}
	var pendingNulls bool
	if err := pool.QueryRow(ctx, `SELECT full_time_home IS NULL AND full_time_away IS NULL AND winner_club_id IS NULL AND local_time IS NULL FROM brasileirao_matches WHERE id='br-a-2020:c:d'`).Scan(&pendingNulls); err != nil || !pendingNulls {
		t.Fatal(pendingNulls, err)
	}
	var year int
	if err := pool.QueryRow(ctx, `SELECT EXTRACT(YEAR FROM match_date)::int FROM brasileirao_matches WHERE season=2020 LIMIT 1`).Scan(&year); err != nil || year != 2021 {
		t.Fatal(year, err)
	}
	var missing string
	if err := pool.QueryRow(ctx, `SELECT coverage FROM brasileirao_seasons WHERE year=2020 AND division='B'`).Scan(&missing); err != nil || missing != "missing" {
		t.Fatal(missing, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE brasileirao_clubs SET image_url='/images/a.png' WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	var categoryID int64
	if err := pool.QueryRow(ctx, `UPDATE categories SET is_active=false WHERE game_mode='football_brasileirao' AND rule_value='a' RETURNING id`).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	dataset.Clubs[0].Name = "A FC atualizado"

	dataset.Matches[2].Status = "finished"
	dataset.Matches[2].Score.FullTime = &models.BrasileiraoScore{Home: 2, Away: 0}
	dataset.Matches[2].WinnerClubID = &dataset.Clubs[2].ID
	dataset.Seasons[0].Finished++
	dataset.Seasons[0].Pending--
	if _, err := RunBrasileiraoSeeder(ctx, pool, writeBrasileiraoFixture(t, dataset)); err != nil {
		t.Fatal(err)
	}
	var id int64
	var label string
	var active bool
	var categoryCount int
	if err := pool.QueryRow(ctx, `SELECT id,label,is_active FROM categories WHERE game_mode='football_brasileirao' AND rule_value='a'`).Scan(&id, &label, &active); err != nil || id != categoryID || label != "Venceu A FC atualizado" || active {
		t.Fatal(id, label, active, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM categories WHERE game_mode='football_brasileirao'`).Scan(&categoryCount); err != nil || categoryCount != 4 {
		t.Fatal(categoryCount, err)
	}
	var image string
	if err := pool.QueryRow(ctx, `SELECT image_url FROM brasileirao_clubs WHERE id='a'`).Scan(&image); err != nil || image != "/images/a.png" {
		t.Fatal(image, err)
	}
	var status, winner string
	var score int
	if err := pool.QueryRow(ctx, `SELECT status,winner_club_id,full_time_home FROM brasileirao_matches WHERE id='br-a-2020:c:d'`).Scan(&status, &winner, &score); err != nil || status != "finished" || winner != "c" || score != 2 {
		t.Fatal(status, winner, score, err)
	}
}

func TestBrasileiraoSeedRollsBackDatabaseFailures(t *testing.T) {
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	// Force a database failure after the clubs, seasons and earlier matches are queued.
	if _, err := pool.Exec(ctx, `ALTER TABLE brasileirao_matches ADD CONSTRAINT test_reject_pending CHECK(status <> 'pending')`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunBrasileiraoSeeder(ctx, pool, writeBrasileiraoFixture(t, fixtureBrasileirao(t))); err == nil {
		t.Fatal("expected database rejection")
	}
	for _, table := range []string{"brasileirao_imports", "brasileirao_clubs", "brasileirao_seasons", "brasileirao_matches"} {
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatal("partial write", table, count, err)
		}
	}
}

func TestBrasileiraoSeedCatalogAndMigrationDown(t *testing.T) {
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	dataset := fixtureBrasileirao(t)
	result, err := RunBrasileiraoSeeder(ctx, pool, writeBrasileiraoFixture(t, dataset))
	if err != nil {
		t.Fatal(err)
	}
	if result.Matches != len(dataset.Matches) || result.Clubs != len(dataset.Clubs) || result.Seasons != len(dataset.Seasons) {
		t.Fatal(result)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM brasileirao_matches").Scan(&count); err != nil || count != len(dataset.Matches) {
		t.Fatal(count, err)
	}
	renameDown, err := os.ReadFile("../../../../db/migrations/000009_rename_football_theme.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(renameDown)); err != nil {
		t.Fatal(err)
	}
	footballDown, err := os.ReadFile("../../../../db/migrations/000008_football_categories.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(footballDown)); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM categories WHERE game_mode='football_brasileirao'`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	down, err := os.ReadFile("../../../../db/migrations/000007_create_brasileirao_tables.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatal(err)
	}
	var removed bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('brasileirao_matches') IS NULL").Scan(&removed); err != nil || !removed {
		t.Fatal(removed, err)
	}
}

func TestBrasileiraoDatabaseRejectsPendingWinner(t *testing.T) {
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	if _, err := RunBrasileiraoSeeder(ctx, pool, writeBrasileiraoFixture(t, fixtureBrasileirao(t))); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE brasileirao_matches SET winner_club_id='c' WHERE id='br-a-2020:c:d'`); err == nil {
		t.Fatal("database accepted a winner without final score")
	}
}

// Additional coverage against an explicit local catalog; never a CI prerequisite.
func TestBrasileiraoSeedFullLocalCatalog(t *testing.T) {
	path := localBrasileiraoFile(t)
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	result, err := RunBrasileiraoSeeder(ctx, pool, path)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dataset, err := decodeBrasileirao(raw)
	if err != nil {
		t.Fatal(err)
	}
	if result.Clubs != len(dataset.Clubs) || result.Seasons != len(dataset.Seasons) || result.Matches != len(dataset.Matches) {
		t.Fatal(result)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM brasileirao_matches").Scan(&count); err != nil || count != len(dataset.Matches) {
		t.Fatal(count, err)
	}
}
