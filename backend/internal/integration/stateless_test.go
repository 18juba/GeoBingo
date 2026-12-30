package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"GeoBingo/internal/app"
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Independent pools, module graphs and routers share only PostgreSQL. Redis is
// absent so neither a cache nor a particular process can hold required progress.
func TestSessionsSurviveInstanceChanges(t *testing.T) {
	pool := testPool(t)
	fixtures(t, pool)
	for _, n := range []int{4, 5, 6, 7} {
		applyMigration(t, pool, n)
	}
	footballFixtures(t, pool)
	applyMigration(t, pool, 10)
	applyMigration(t, pool, 11)
	conmebolFixtures(t, pool)
	applyMigrationsFrom(t, pool, 12)
	ctx := context.Background()

	newInstance := func(t *testing.T) (*app.Modules, http.Handler, *pgxpool.Pool) {
		t.Helper()
		otherPool, err := pgxpool.NewWithConfig(ctx, pool.Config().Copy())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(otherPool.Close)
		modules := app.NewModules(otherPool, nil, time.UTC)
		return modules, modules.HTTPServer(":0", nil).Handler, otherPool
	}
	first, routerA, poolA := newInstance(t)
	_, routerB, _ := newInstance(t)
	request := func(t *testing.T, router http.Handler, method, path, body string, status int, target any) {
		t.Helper()
		response := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
		}
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, response.Code, response.Body.String())
		}
		for _, private := range []string{`"snapshot"`, `"cells"`, `"entity_ids"`, `"session_key"`, `"rule_value"`} {
			if strings.Contains(response.Body.String(), private) {
				t.Fatal("private data exposed", response.Body.String())
			}
		}
		if target != nil {
			if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, theme := range []string{"geography", "football_brasileirao", "football_conmebol"} {
		if _, err := first.Boards.EnsureBoardForDate(ctx, theme, game.NewClock(time.UTC).Today()); err != nil {
			t.Fatal(err)
		}
	}
	for _, theme := range []string{"geography", "football_brasileirao", "football_conmebol"} {
		for _, modality := range []string{"daily", "practice"} {
			t.Run(theme+"/"+modality, func(t *testing.T) {
				var created models.Session
				request(t, routerA, "POST", "/themes/"+theme+"/sessions", fmt.Sprintf(`{"modality":%q}`, modality), 201, &created)
				// Read private fixtures through the persistence adapter, never HTTP.
				stored, err := newTestModules(pool).Gameplay.GetSession(ctx, created.ID)
				if err != nil {
					t.Fatal(err)
				}
				solution := solveSnapshot(t, stored.Snapshot)
				path := "/sessions/" + created.ID
				body := func(row, col int) string {
					return fmt.Sprintf(`{"row":%d,"column":%d,"answer_id":%q}`, row, col, solution[row][col])
				}
				request(t, routerA, "POST", path+"/guesses", body(0, 0), 200, nil)
				var resumed models.Session
				request(t, routerB, "GET", path, "", 200, &resumed)
				if resumed.Matrix[0][0] != solution[0][0] || resumed.Attempts != 1 || !resumed.StartedAt.Equal(created.StartedAt) {
					t.Fatal("progress or timer depended on the creating instance", resumed)
				}
				// The same answer sent to two empty cells must be accepted only once,
				// even when each request is handled by another application instance.
				commonAnswer := ""
				for _, id := range engine.Intersection(stored.Snapshot.Cells[1], stored.Snapshot.Cells[2]) {
					if id != solution[0][0] {
						commonAnswer = id
						break
					}
				}
				if commonAnswer == "" {
					t.Fatal("fixture needs a shared candidate for concurrent requests")
				}
				var wg sync.WaitGroup
				responses := make(chan *httptest.ResponseRecorder, 2)
				for i, router := range []http.Handler{routerA, routerB} {
					wg.Add(1)
					go func(router http.Handler, col int) {
						defer wg.Done()
						response := httptest.NewRecorder()
						payload := fmt.Sprintf(`{"row":0,"column":%d,"answer_id":%q}`, col, commonAnswer)
						req := httptest.NewRequest("POST", path+"/guesses", strings.NewReader(payload))
						req.Header.Set("Content-Type", "application/json")
						router.ServeHTTP(response, req)
						responses <- response
					}(router, i+1)
				}
				wg.Wait()
				close(responses)
				correct, repeated := 0, 0
				for response := range responses {
					var result models.SessionGuessResult
					if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || response.Code != 200 {
						t.Fatal(response.Code, response.Body.String(), err)
					}
					if result.Correct {
						correct++
					}
					if result.Reason == "repeated" {
						repeated++
					}
				}
				if correct != 1 || repeated != 1 {
					t.Fatal("cross-instance uniqueness violated", correct, repeated)
				}
				request(t, routerB, "GET", path, "", 200, &resumed)
				if resumed.Attempts != 3 {
					t.Fatal("concurrent attempts lost", resumed.Attempts)
				}
				// A competing request may have placed the answer in the other cell.
				// Solve the remaining snapshot while preserving that valid choice.
				remaining := *stored.Snapshot
				remaining.Cells = make([][]string, len(stored.Snapshot.Cells))
				used := map[string]bool{}
				for _, row := range resumed.Matrix {
					for _, id := range row {
						if id != "" {
							used[id] = true
						}
					}
				}
				for i, ids := range stored.Snapshot.Cells {
					if chosen := resumed.Matrix[i/3][i%3]; chosen != "" {
						remaining.Cells[i] = []string{chosen}
						continue
					}
					for _, id := range ids {
						if !used[id] {
							remaining.Cells[i] = append(remaining.Cells[i], id)
						}
					}
				}
				solution = solveSnapshot(t, &remaining)
				for row := 0; row < 3; row++ {
					for col := 0; col < 3; col++ {
						if resumed.Matrix[row][col] == "" {
							request(t, routerB, "POST", path+"/guesses", body(row, col), 200, nil)
						}
					}
				}
				var won models.Session
				request(t, routerA, "GET", path, "", 200, &won)
				if !won.Won || won.Attempts != 10 || won.CompletedAt == nil {
					t.Fatal("completion was not persisted", won)
				}
				// Without an anonymous player nothing marks a daily attempt as the
				// first one, so it never reaches the ranking.
				if modality == "daily" {
					request(t, routerB, "POST", path+"/result", `{"player_name":"Lucas"}`, 409, nil)
					return
				}
				var published models.GameResult
				request(t, routerB, "POST", path+"/result", `{"player_name":"Lucas"}`, 200, &published)
				request(t, routerA, "POST", path+"/result", `{"player_name":"Outro"}`, 409, nil)
				// A fresh graph/pool resumes the same frozen state and result.
				_, restarted, _ := newInstance(t)
				var afterRestart models.Session
				request(t, restarted, "GET", path, "", 200, &afterRestart)
				if !reflect.DeepEqual(won.Matrix, afterRestart.Matrix) || won.Attempts != afterRestart.Attempts || won.DurationMS != afterRestart.DurationMS || afterRestart.CompletedAt == nil || !won.CompletedAt.Equal(*afterRestart.CompletedAt) {
					t.Fatal("restart changed completed state")
				}
				var result models.GameResult
				request(t, restarted, "GET", path+"/result", "", 200, &result)
				if result.ID != published.ID || result.PlayerName == nil || *result.PlayerName != "Lucas" || result.DurationMS != won.DurationMS {
					t.Fatal("result depended on local memory", result)
				}
				request(t, restarted, "POST", path+"/guesses", body(2, 2), 200, nil)
			})
		}
	}
	// Even closing the pool used by the original instance cannot remove a match.
	poolA.Close()
	var leaderboard models.Leaderboard
	request(t, routerB, "GET", "/themes/geography/daily/today/leaderboard", "", 200, &leaderboard)
	if leaderboard.Total != 0 {
		t.Fatal("daily ranking included practice results", leaderboard)
	}
}
