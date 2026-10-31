package importer

import (
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func fixtureConmebol(t *testing.T) *models.ConmebolDataset {
	t.Helper()
	raw, err := os.ReadFile("testdata/conmebol.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := decodeConmebol(raw)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func writeConmebol(t *testing.T, d *models.ConmebolDataset) string {
	t.Helper()
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "conmebol.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestConmebolDecoderRejectsInvalidCatalogs(t *testing.T) {
	mutations := map[string]func(*models.ConmebolDataset){
		"wrong winner": func(d *models.ConmebolDataset) { s := "river-plate-arg"; d.Matches[0].WinnerClubID = &s },
		"penalties count as win": func(d *models.ConmebolDataset) {
			for i := range d.Matches {
				m := &d.Matches[i]
				if m.Score.Penalties != nil && m.WinnerClubID == nil {
					yes := true
					m.CountsAsWin = &yes
					return
				}
			}
		},
		"missing eligible flag":  func(d *models.ConmebolDataset) { d.Matches[0].CountsAsWin = nil },
		"duplicate match":        func(d *models.ConmebolDataset) { d.Matches = append(d.Matches, d.Matches[0]) },
		"unknown club":           func(d *models.ConmebolDataset) { s := "unknown"; d.Matches[0].HomeClubID = &s },
		"wrong phase":            func(d *models.ConmebolDataset) { d.Matches[0].Stage.Key = "anything" },
		"missing season":         func(d *models.ConmebolDataset) { d.Seasons = d.Seasons[1:] },
		"wrong count":            func(d *models.ConmebolDataset) { d.Seasons[0].Matches++ },
		"wrong date":             func(d *models.ConmebolDataset) { d.Matches[0].Date = "2024-01-01" },
		"untrusted quality flag": func(d *models.ConmebolDataset) { d.Matches[0].QualityIssues = []string{"fake"} },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			d := fixtureConmebol(t)
			mutate(d)
			raw, err := json.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := decodeConmebol(raw); err == nil {
				t.Fatal("invalid catalog accepted")
			}
		})
	}
	for _, raw := range []string{`{"metadata":{}}`, `{"matches":[{"score":{"full_time":{"home":1}}}]}`, `{"matches":[{"score":{"full_time":{"home":null,"away":0}}}]}`} {
		if _, err := decodeConmebol([]byte(raw)); err == nil {
			t.Fatal("invalid JSON score accepted")
		}
	}
}
func TestConmebolSeedIdempotenceAndUpdates(t *testing.T) {
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	d := fixtureConmebol(t)
	for i := 0; i < 2; i++ {
		if _, err := RunConmebolSeeder(ctx, pool, writeConmebol(t, d)); err != nil {
			t.Fatal(err)
		}
	}
	for table, want := range map[string]int{"conmebol_clubs": 4, "conmebol_seasons": 4, "conmebol_matches": 13, "conmebol_imports": 1} {
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != want {
			t.Fatal(table, count, err)
		}
	}
	var nulls bool
	if err := pool.QueryRow(ctx, `SELECT winner_club_id IS NULL AND penalty_winner_club_id='boca-juniors-arg' AND NOT counts_as_win FROM conmebol_matches WHERE stage_key='final' AND home_club_id='boca-juniors-arg'`).Scan(&nulls); err != nil || !nulls {
		t.Fatal(nulls, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE conmebol_clubs SET image_url='/images/flamengo.png' WHERE id='flamengo-rj'`); err != nil {
		t.Fatal(err)
	}
	var category int64
	if err := pool.QueryRow(ctx, `UPDATE categories SET is_active=false WHERE game_mode='football_conmebol' AND rule_value='flamengo-rj' RETURNING id`).Scan(&category); err != nil {
		t.Fatal(err)
	}
	for i := range d.Clubs {
		if d.Clubs[i].ID == "flamengo-rj" {
			d.Clubs[i].Name = "Flamengo atualizado"
		}
	}
	for i := range d.Matches {
		m := &d.Matches[i]
		if m.Status == "pending" && m.HomeClubID != nil {
			m.Status = "finished"
			m.Score.FullTime = &models.FootballScore{Home: 2, Away: 0}
			m.Score.RegulationTime = m.Score.FullTime
			m.WinnerClubID = m.HomeClubID
			yes := true
			m.CountsAsWin = &yes
			for j := range d.Seasons {
				if d.Seasons[j].Year == m.Season && d.Seasons[j].Competition == m.Competition {
					d.Seasons[j].Pending--
					d.Seasons[j].Finished++
				}
			}
			break
		}
	}
	if _, err := RunConmebolSeeder(ctx, pool, writeConmebol(t, d)); err != nil {
		t.Fatal(err)
	}
	var id int64
	var label string
	var active bool
	if err := pool.QueryRow(ctx, `SELECT id,label,is_active FROM categories WHERE game_mode='football_conmebol' AND rule_value='flamengo-rj'`).Scan(&id, &label, &active); err != nil || id != category || label != "Venceu Flamengo atualizado (BRA)" || active {
		t.Fatal(id, label, active, err)
	}
	var image string
	if err := pool.QueryRow(ctx, `SELECT image_url FROM conmebol_clubs WHERE id='flamengo-rj'`).Scan(&image); err != nil || image != "/images/flamengo.png" {
		t.Fatal(image, err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM conmebol_matches`).Scan(&count); err != nil || count != 13 {
		t.Fatal(count, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM conmebol_matches WHERE status='pending' AND home_club_id IS NOT NULL`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE conmebol_matches SET counts_as_win=true WHERE home_club_id IS NULL`); err == nil {
		t.Fatal("database accepted a pending victory")
	}
}
func TestConmebolSeedRollsBackOnFailure(t *testing.T) {
	pool := brasileiraoTestPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `ALTER TABLE conmebol_matches ADD CONSTRAINT test_no_pending CHECK(status<>'pending')`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunConmebolSeeder(ctx, pool, writeConmebol(t, fixtureConmebol(t))); err == nil {
		t.Fatal("expected rollback")
	}
	for _, table := range []string{"conmebol_imports", "conmebol_clubs", "conmebol_seasons", "conmebol_matches"} {
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatal(table, count, err)
		}
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM categories WHERE game_mode='football_conmebol'`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
func TestConmebolLocalDataset(t *testing.T) {
	path := os.Getenv("TEST_CONMEBOL_JSON_PATH")
	if path == "" {
		t.Skip("set TEST_CONMEBOL_JSON_PATH for the optional local catalog")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeConmebol(raw); err != nil {
		t.Fatal(err)
	}
	pool := brasileiraoTestPool(t)
	if _, err := RunConmebolSeeder(context.Background(), pool, path); err != nil {
		t.Fatal(err)
	}
}
