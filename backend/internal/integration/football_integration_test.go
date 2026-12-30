package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/catalog/importer"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Dense synthetic history exercises SQL and HTTP without requiring ignored data.
func footballFixtures(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	must := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	hash := strings.Repeat("a", 64)
	must(`INSERT INTO brasileirao_imports VALUES($1,'{}')`, hash)
	for _, division := range []string{"A", "B"} {
		must(`INSERT INTO brasileirao_seasons VALUES(2020,$1,'partial','{}',$2)`, division, hash)
	}
	ids := []string{}
	for i := 0; i < 12; i++ {
		ids = append(ids, fmt.Sprintf("club-%02d", i))
	}
	for _, id := range append(append([]string{}, ids...), "draw-only", "awarded-only", "pending-only", "postponed-only", "cancelled-only") {
		must(`INSERT INTO brasileirao_clubs VALUES($1,$1,ARRAY[$1],$2)`, id, hash)
	}
	for _, home := range ids {
		for _, away := range ids {
			if home == away {
				continue
			}
			must(`INSERT INTO brasileirao_matches(id,season,division,round,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,winner_club_id,source,import_sha256) VALUES($1,2020,'A',1,'2021-01-01',$2,$3,'finished',2,0,$2,'{}',$4)`, home+":"+away, home, away, hash)
		}
	}
	// An away win, repeated across divisions, must add no duplicate candidate.
	must(`INSERT INTO brasileirao_matches(id,season,division,round,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,winner_club_id,source,import_sha256) VALUES('away-win',2020,'B',2,'2021-01-02','club-00','club-01','finished',0,1,'club-01','{}',$1)`, hash)
	must(`INSERT INTO brasileirao_matches(id,season,division,round,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,source,import_sha256) VALUES('draw',2020,'A',2,'2021-01-02','draw-only','club-00','finished',0,0,'{}',$1)`, hash)
	must(`INSERT INTO brasileirao_matches(id,season,division,round,match_date,home_club_id,away_club_id,status,full_time_home,full_time_away,winner_club_id,source,import_sha256) VALUES('awarded',2020,'A',2,'2021-01-02','awarded-only','club-00','awarded',3,0,'awarded-only','{}',$1)`, hash)
	for _, status := range []string{"pending", "postponed", "cancelled"} {
		must(`INSERT INTO brasileirao_matches(id,season,division,round,match_date,home_club_id,away_club_id,status,source,import_sha256) VALUES($1,2020,'A',2,'2021-01-02',$2,'club-00',$1,'{}',$3)`, status, status+"-only", hash)
	}
	// Migration backfills categories for an existing imported catalog.
	applyMigration(t, pool, 8)
	applyMigration(t, pool, 9)
}

func TestFootballAndGeographyShareHTTPContract(t *testing.T) {
	pool := testPool(t)
	fixtures(t, pool)
	// Known entity with no qualifying facts: unlike LLL, it cannot accidentally
	// become correct when the date-seeded board chooses different categories.
	if _, err := pool.Exec(context.Background(), `INSERT INTO countries(id,name,continent) VALUES('ZZZ','Unknown facts','Africa')`); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{4, 5, 6, 7} {
		applyMigration(t, pool, n)
	}
	footballFixtures(t, pool)
	applyMigration(t, pool, 10)
	applyMigration(t, pool, 11)
	conmebolFixtures(t, pool)
	applyMigrationsFrom(t, pool, 12)
	ctx := context.Background()
	repo := newTestModules(pool)
	football, err := repo.Catalog.LoadCatalog(ctx, "football_brasileirao")
	if err != nil {
		t.Fatal(err)
	}
	for _, cat := range football.Categories {
		if cat.RuleValue == "club-00" {
			candidates := football.Candidates[cat.ID]
			if len(candidates) != 11 {
				t.Fatal("draw/award/pending counted, or duplicate wins", candidates)
			}
			for _, id := range candidates {
				if !strings.HasPrefix(id, "club-") || id == "club-00" {
					t.Fatal(id)
				}
			}
		}
	}
	conmebol, err := repo.Catalog.LoadCatalog(ctx, "football_conmebol")
	if err != nil {
		t.Fatal(err)
	}
	for _, cat := range conmebol.Categories {
		if cat.RuleValue == "club-00" {
			values := conmebol.Candidates[cat.ID]
			if len(values) != 13 {
				t.Fatal("non-match wins leaked", values)
			}
			for _, id := range []string{"away-only", "extra-only"} {
				found := false
				for _, value := range values {
					found = found || value == id
				}
				if !found {
					t.Fatal("legitimate win missing", id)
				}
			}
		}
	}
	boards := newTestBoardService(repo, nil, time.UTC)
	sessions := newTestSessionService(repo, boards)
	router := testHTTPServer(repo, boards, sessions).Handler
	player := ""
	request := func(method, path, body string, status int) []byte {
		t.Helper()
		response := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Player", player)
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
		}
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, response.Code, response.Body.String())
		}
		raw := response.Body.Bytes()
		for _, private := range []string{`"snapshot"`, `"entity_ids"`, `"rule_value"`, `"cells"`} {
			if strings.Contains(string(raw), private) {
				t.Fatal("private solutions leaked", string(raw))
			}
		}
		return raw
	}
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var sessionKeys []string
	for _, theme := range []string{"geography", "football_brasileirao", "football_conmebol"} {
		board, err := boards.EnsureBoardForDate(ctx, theme, today)
		if err != nil {
			t.Fatal(err)
		}
		same, err := boards.EnsureBoardForDate(ctx, theme, today)
		if err != nil || same.ID != board.ID {
			t.Fatal("daily board not idempotent", err)
		}
		request("GET", "/themes/"+theme+"/daily/today", "", 200)
		request("GET", "/themes/"+theme+"/daily/dates", "", 200)
		var options struct {
			Theme    string          `json:"theme"`
			Entities []models.Entity `json:"entities"`
		}
		if err := json.Unmarshal(request("GET", "/themes/"+theme+"/entities", "", 200), &options); err != nil || options.Theme != theme || len(options.Entities) == 0 {
			t.Fatal(options, err)
		}
		var daily models.Session
		if err := json.Unmarshal(request("POST", "/themes/"+theme+"/sessions", `{"modality":"daily"}`, 201), &daily); err != nil || daily.Theme != theme {
			t.Fatal(err)
		}
		sessionKeys = append(sessionKeys, daily.ID)
		request("GET", "/sessions/"+daily.ID, "", 200)
		matrix := solveSnapshot(t, board.Snapshot)
		guess := func(row, col int, id string) models.SessionGuessResult {
			t.Helper()
			var result models.SessionGuessResult
			err := json.Unmarshal(request("POST", "/sessions/"+daily.ID+"/guesses", fmt.Sprintf(`{"row":%d,"column":%d,"answer_id":%q}`, row, col, id), 200), &result)
			if err != nil {
				t.Fatal(err)
			}
			return result
		}
		incorrect := "ZZZ"
		if theme != "geography" {
			incorrect = "draw-only"
		}
		if r := guess(0, 0, incorrect); r.Correct || r.Reason != "incorrect" || r.Session.Attempts != 1 {
			t.Fatal(r)
		}
		if r := guess(0, 0, " "+strings.ToUpper(matrix[0][0])+" "); !r.Correct || r.Session.Attempts != 2 {
			t.Fatal(r)
		}
		if r := guess(0, 0, matrix[0][0]); r.Reason != "occupied" || r.Session.Attempts != 2 {
			t.Fatal(r)
		}
		if r := guess(0, 1, matrix[0][0]); r.Reason != "repeated" || r.Session.Attempts != 3 {
			t.Fatal(r)
		}
		for row := 0; row < 3; row++ {
			for col := 0; col < 3; col++ {
				if row == 0 && col == 0 {
					continue
				}
				if r := guess(row, col, matrix[row][col]); !r.Correct {
					t.Fatal(r)
				}
			}
		}
		if r := guess(0, 0, matrix[0][0]); r.Reason != "finished" || !r.Session.Won || r.Session.Attempts != 11 || r.Session.CompletedAt == nil {
			t.Fatal(r)
		}
		request("GET", "/sessions/"+daily.ID+"/result", "", 200)
		player = strings.Repeat("a", 64)
		var official models.Session
		if err := json.Unmarshal(request("POST", "/themes/"+theme+"/sessions", `{"modality":"daily"}`, 201), &official); err != nil || !official.Official {
			t.Fatal(official, err)
		}
		submission, err := json.Marshal(models.BoardSubmission{Matrix: matrix})
		if err != nil {
			t.Fatal(err)
		}
		request("POST", "/sessions/"+official.ID+"/submit", string(submission), 200)
		request("POST", "/sessions/"+official.ID+"/result", `{"player_name":"`+theme+`"}`, 200)
		player = ""
		var leaderboard models.Leaderboard
		if err := json.Unmarshal(request("GET", "/themes/"+theme+"/daily/today/leaderboard", "", 200), &leaderboard); err != nil || leaderboard.Total != 1 || leaderboard.Entries[0].PlayerName != theme {
			t.Fatal(leaderboard, err)
		}
		for _, difficulty := range []string{"any", "easy"} {
			request("POST", "/themes/"+theme+"/sessions", `{"modality":"practice","difficulty":"`+difficulty+`"}`, 201)
		}
	}
	if sessionKeys[0] == sessionKeys[1] || sessionKeys[1] == sessionKeys[2] {
		t.Fatal("sessions shared across themes")
	}
	request("GET", "/themes/unknown/entities", "", 400)
	request("POST", "/themes/football_brasileirao/sessions", `{"modality":"daily","date":"9999-01-01"}`, 400)
	// Corrections affect new boards; published boards and sessions retain facts.
	old, err := repo.Boards.GetDailyBoardByDate(ctx, "football_brasileirao", today)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE brasileirao_matches SET status='pending',full_time_home=NULL,full_time_away=NULL,winner_club_id=NULL WHERE status='finished'`); err != nil {
		t.Fatal(err)
	}
	updated, err := repo.Catalog.LoadCatalog(ctx, "football_brasileirao")
	if err != nil || updated.Version == football.Version {
		t.Fatal("dataset version unchanged", err)
	}
	reloaded, err := repo.Boards.GetDailyBoardByDate(ctx, "football_brasileirao", today)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := engine.Match(reloaded.Snapshot, 0, 0, old.Snapshot.Cells[0][0]); err != nil || !ok {
		t.Fatal("published facts changed", ok, err)
	}
	request("GET", "/sessions/"+sessionKeys[1], "", 200)
}

func TestLocalFootballCatalogGeneration(t *testing.T) {
	path := os.Getenv("TEST_BRASILEIRAO_JSON_PATH")
	if path == "" {
		t.Skip("set TEST_BRASILEIRAO_JSON_PATH for the optional full catalog test")
	}
	pool := testPool(t)
	for _, n := range []int{4, 5, 6, 7, 8, 9, 10, 11} {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if _, err := importer.RunBrasileiraoSeeder(ctx, pool, path); err != nil {
		t.Fatal(err)
	}
	repo := newTestModules(pool)
	catalog, err := repo.Catalog.LoadCatalog(ctx, "football_brasileirao")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("football: %d clubs, %d categories", len(catalog.EntityIDs), len(catalog.Categories))
	for _, difficulty := range []string{"any", "easy", "medium", "hard"} {
		for seed := int64(0); seed < 30; seed++ {
			snapshot, err := engine.Generate(ctx, catalog, seed, difficulty, 1000)
			if err != nil {
				t.Fatalf("%s seed %d: %v", difficulty, seed, err)
			}
			if err := engine.ValidateSnapshot(snapshot); err != nil {
				t.Fatal(err)
			}
			_ = solveSnapshot(t, snapshot)
		}
	}
}
