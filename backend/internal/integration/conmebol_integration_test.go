package integration_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	catalogmodule "GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/catalog/importer"
	"github.com/jackc/pgx/v5/pgxpool"
)

func conmebolFixtures(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	must := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	hash := strings.Repeat("b", 64)
	must(`INSERT INTO conmebol_imports(content_sha256,metadata) VALUES($1,'{}')`, hash)
	for _, competition := range []string{"libertadores", "sudamericana"} {
		must(`INSERT INTO conmebol_seasons VALUES(2020,$1,'partial','{}',$2)`, competition, hash)
	}
	ids := []string{}
	for i := 0; i < 12; i++ {
		ids = append(ids, fmt.Sprintf("club-%02d", i))
	}
	for _, id := range append(append([]string{}, ids...), "draw-only", "awarded-only", "pending-only", "review-only", "shootout-only", "away-only", "extra-only") {
		must(`INSERT INTO conmebol_clubs(id,name,country,aliases,import_sha256) VALUES($1,$1,'ARG',ARRAY[$1],$2)`, id, hash)
	}
	// Both competitions are needed for this combined history; no aggregate wins.
	for i, home := range ids {
		for j, away := range ids {
			if home == away {
				continue
			}
			comp := "libertadores"
			if (i+j)%2 == 1 {
				comp = "sudamericana"
			}
			must(`INSERT INTO conmebol_matches(id,season,competition,stage_key,stage,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,regulation_time_home,regulation_time_away,winner_club_id,counts_as_win,quality_issues,source,import_sha256)
 VALUES($1,2020,$2,'group-a','{"key":"group-a","kind":"group"}','2021-01-01',$3,$4,'finished',1,0,1,0,$3,true,'{}','{}',$5)`, home+":"+away, comp, home, away, hash)
		}
	}
	for _, id := range []string{"draw-only", "shootout-only"} {
		var penHome, penAway *int
		var penWinner *string
		if id == "shootout-only" {
			a, b := 5, 4
			penHome = &a
			penAway = &b
			penWinner = &id
		}
		must(`INSERT INTO conmebol_matches(id,season,competition,stage_key,stage,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,regulation_time_home,regulation_time_away,penalties_home,penalties_away,penalty_winner_club_id,counts_as_win,quality_issues,source,import_sha256)
 VALUES($1,2020,'libertadores','final','{"key":"final"}','2021-01-02',$1,'club-00','finished',0,0,0,0,$2,$3,$4,false,'{}','{}',$5)`, id, penHome, penAway, penWinner, hash)
	}
	must(`INSERT INTO conmebol_matches(id,season,competition,stage_key,stage,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,regulation_time_home,regulation_time_away,winner_club_id,counts_as_win,quality_issues,source,import_sha256)
 VALUES('award',2020,'sudamericana','final','{"key":"final"}','2021-01-02','awarded-only','club-00','awarded',3,0,3,0,'awarded-only',false,'{}','{}',$1),
 ('review',2020,'sudamericana','final','{"key":"final"}','2021-01-02','review-only','club-00','finished',1,0,1,0,'review-only',false,ARRAY['requires review'],'{}',$1),
 ('away',2020,'sudamericana','final','{"key":"final"}','2021-01-02','club-00','away-only','finished',0,1,0,1,'away-only',true,'{}','{}',$1)`, hash)
	must(`INSERT INTO conmebol_matches(id,season,competition,stage_key,stage,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,regulation_time_home,regulation_time_away,after_extra_time_home,after_extra_time_away,winner_club_id,counts_as_win,quality_issues,source,import_sha256)
 VALUES('extra',2020,'libertadores','final','{"key":"final"}','2021-01-02','extra-only','club-00','finished',2,1,1,1,2,1,'extra-only',true,'{}','{}',$1)`, hash)
	must(`INSERT INTO conmebol_matches(id,season,competition,stage_key,stage,match_date,home_club_id,away_club_id,status,counts_as_win,quality_issues,source,import_sha256)
 VALUES('pending',2020,'libertadores','final','{"key":"final"}','2021-01-02','pending-only','club-00','pending',false,'{}','{}',$1)`, hash)
	must(`INSERT INTO categories(game_mode,slug,label,group_key,rule_type,rule_value) SELECT 'football_conmebol','defeated-'||id,'Venceu '||name,'opponent:'||id,'defeated_club',id FROM conmebol_clubs`)
}

func TestConmebolCombinesCompetitionsAndKeepsMatchWins(t *testing.T) {
	pool := testPool(t)
	for _, n := range []int{4, 5, 6, 7, 8, 9, 10, 11} {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if _, err := importer.RunConmebolSeeder(ctx, pool, "../modules/catalog/importer/testdata/conmebol.json"); err != nil {
		t.Fatal(err)
	}
	repo := newTestModules(pool)
	catalog, err := repo.Catalog.LoadCatalog(ctx, catalogmodule.ThemeConmebol)
	if err != nil {
		t.Fatal(err)
	}
	entities, err := repo.Catalog.ListEntities(ctx, catalogmodule.ThemeConmebol)
	if err != nil {
		t.Fatal(err)
	}
	for _, entity := range entities {
		if entity.ID == "flamengo-rj" && !strings.HasSuffix(entity.Name, " (BRA)") {
			t.Fatal("country missing from selector", entity)
		}
	}
	byClub := map[string][]string{}
	for _, cat := range catalog.Categories {
		byClub[cat.RuleValue] = catalog.Candidates[cat.ID]
	}
	if !reflect.DeepEqual(engine.Intersection(byClub["river-plate-arg"], byClub["boca-juniors-arg"]), []string{"flamengo-rj"}) {
		t.Fatal("combined competition wins missing", byClub)
	}
	// River lost the first leg, but winning the return match still establishes a win.
	found := false
	for _, id := range byClub["flamengo-rj"] {
		found = found || id == "river-plate-arg"
	}
	if !found {
		t.Fatal("return-leg win lost")
	}
	// An awarded 3-0 does not establish Boca -> River.
	for _, id := range byClub["river-plate-arg"] {
		if id == "boca-juniors-arg" {
			t.Fatal("administrative win counted")
		}
	}
}

func TestLegacyFootballMigrationPreservesPublishedGames(t *testing.T) {
	pool := testPool(t)
	for _, n := range []int{4, 5, 6, 7, 8} {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	repo := newTestModules(pool)
	catalog := &engine.Catalog{Theme: "football", Candidates: map[int64][]string{}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "brazilian_football_clubs"}}
	for i := 0; i < 12; i++ {
		catalog.EntityIDs = append(catalog.EntityIDs, fmt.Sprintf("club-%02d", i))
	}
	for i := 0; i < 6; i++ {
		id := catalog.EntityIDs[i]
		c := models.Category{Slug: "defeated-" + id, Label: "Venceu " + id, GroupKey: "opponent:" + id, RuleType: "defeated_club", RuleValue: id, GameMode: "football"}
		if err := pool.QueryRow(ctx, `INSERT INTO categories(game_mode,slug,label,group_key,rule_type,rule_value) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, c.GameMode, c.Slug, c.Label, c.GroupKey, c.RuleType, c.RuleValue).Scan(&c.ID); err != nil {
			t.Fatal(err)
		}
		catalog.Categories = append(catalog.Categories, c)
		catalog.Candidates[c.ID] = catalog.EntityIDs
	}
	if err := catalog.Seal(); err != nil {
		t.Fatal(err)
	}
	snapshot, err := engine.Generate(ctx, catalog, 7, "any", 1000)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().UTC()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	board, err := repo.Boards.SaveSnapshotBoard(ctx, "football", today, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	rawSnapshot, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	sessionID, resultSessionID := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, id := range []string{sessionID, resultSessionID} {
		if _, err := pool.Exec(ctx, `INSERT INTO game_sessions(id,theme,modality,board_id,snapshot,expires_at) VALUES($1,'football','daily',$2,$3,NOW()+interval '1 hour')`, id, board.ID, rawSnapshot); err != nil {
			t.Fatal(err)
		}
	}
	matrix := [][]string{{snapshot.Cells[0][0], "", ""}, {"", "", ""}, {"", "", ""}}
	raw, err := json.Marshal(matrix)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE game_sessions SET matrix=$2,attempts=1 WHERE id=$1`, sessionID, raw); err != nil {
		t.Fatal(err)
	}
	var resultID int64
	completedMatrix, err := json.Marshal(solveSnapshot(t, snapshot))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE game_sessions SET won=true,matrix=$2,attempts=9,completed_at=clock_timestamp() WHERE id=$1`, resultSessionID, completedMatrix); err != nil {
		t.Fatal(err)
	}
	keyHash := sha256.Sum256([]byte(resultSessionID))
	if err := pool.QueryRow(ctx, `INSERT INTO game_results(session_key,theme,modality,board_id,play_date,started_at,completed_at,duration_ms,attempts,player_name) VALUES($1,'football','daily',$2,$3,clock_timestamp()-interval '1 minute',clock_timestamp(),60000,9,'Legacy') RETURNING id`, hex.EncodeToString(keyHash[:]), board.ID, today).Scan(&resultID); err != nil {
		t.Fatal(err)
	}
	applyMigrationsFrom(t, pool, 9)
	migrated, err := repo.Boards.GetDailyBoardByDate(ctx, catalogmodule.ThemeBrasileirao, today)
	if err != nil {
		t.Fatal(err)
	}
	if migrated.ID != board.ID || migrated.DatasetVersion != board.DatasetVersion || !reflect.DeepEqual(migrated.Snapshot.Cells, snapshot.Cells) || !reflect.DeepEqual(migrated.Snapshot.EntityIDs, snapshot.EntityIDs) {
		t.Fatal("frozen board changed")
	}
	for _, c := range append(migrated.Snapshot.Rows, migrated.Snapshot.Columns...) {
		if c.GameMode != catalogmodule.ThemeBrasileirao {
			t.Fatal("snapshot category not renamed")
		}
	}
	loaded, err := repo.Gameplay.GetSession(ctx, sessionID)
	if err != nil || loaded.Theme != catalogmodule.ThemeBrasileirao || loaded.Attempts != 1 || !reflect.DeepEqual(loaded.Matrix, matrix) {
		t.Fatal(loaded, err)
	}
	chosen := ""
	for _, id := range snapshot.Cells[1] {
		if id != matrix[0][0] {
			chosen = id
			break
		}
	}
	if r, err := repo.Gameplay.SessionGuess(ctx, sessionID, models.Guess{Row: 0, Column: 1, AnswerID: chosen}); err != nil || !r.Correct {
		t.Fatal(r, err)
	}
	result, err := repo.Gameplay.GetSessionResult(ctx, resultSessionID)
	if err != nil || result.Theme != catalogmodule.ThemeBrasileirao || result.ID != resultID {
		t.Fatal(result, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE daily_boards SET game_mode='football' WHERE id=$1`, board.ID); err == nil {
		t.Fatal("immutable trigger was not restored")
	}
}

func TestLocalConmebolCatalogGeneration(t *testing.T) {
	path := os.Getenv("TEST_CONMEBOL_JSON_PATH")
	if path == "" {
		t.Skip("set TEST_CONMEBOL_JSON_PATH for the optional full catalog")
	}
	pool := testPool(t)
	for _, n := range []int{4, 5, 6, 7, 8, 9, 10, 11} {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if _, err := importer.RunConmebolSeeder(ctx, pool, path); err != nil {
		t.Fatal(err)
	}
	repo := newTestModules(pool)
	catalog, err := repo.Catalog.LoadCatalog(ctx, catalogmodule.ThemeConmebol)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("CONMEBOL catalog: %d clubs, %d categories", len(catalog.EntityIDs), len(catalog.Categories))
	for _, difficulty := range []string{"any", "hard", "medium", "easy"} {
		successes := 0
		for seed := int64(0); seed < 30; seed++ {
			s, err := engine.Generate(ctx, catalog, seed, difficulty, 1000)
			if err != nil {
				if difficulty == "any" {
					t.Fatalf("daily generation seed %d: %v", seed, err)
				}
				continue
			}
			if err := engine.ValidateSnapshot(s); err != nil {
				t.Fatal(err)
			}
			_ = solveSnapshot(t, s)
			successes++
		}
		t.Logf("difficulty %s: %d/30", difficulty, successes)
	}
}
