package integration_test

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"

	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLeaderboardTimerPublicationAndRetention(t *testing.T) {
	pool := testPool(t)
	fixtures(t, pool)
	applyMigrationsFrom(t, pool, 4)
	ctx := context.Background()
	repo := newTestModules(pool)
	catalog, err := repo.Catalog.LoadCatalog(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := engine.Generate(ctx, catalog, 7, "any", 1000)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	board, err := repo.Boards.SaveSnapshotBoard(ctx, "geography", today, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	yesterday := today.AddDate(0, 0, -1)
	if _, err = repo.Boards.SaveSnapshotBoard(ctx, "geography", yesterday, snapshot); err != nil {
		t.Fatal(err)
	}
	boards := newTestBoardService(repo, nil, time.UTC)
	sessions := newTestSessionService(repo, boards)
	router := testHTTPServer(repo, boards, sessions).Handler
	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Player", strings.Repeat("c", 64))
		}
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("%s %s expected %d got %d: %s", method, path, status, response.Code, response.Body.String())
		}
		return response
	}
	leaderboard := func() models.Leaderboard {
		t.Helper()
		response := request("GET", "/themes/geography/daily/today/leaderboard", "", 200)
		if strings.Contains(response.Body.String(), "session_key") || strings.Contains(response.Body.String(), "snapshot") {
			t.Fatal("private data leaked")
		}
		var result models.Leaderboard
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	if result := leaderboard(); result.Total != 0 || len(result.Entries) != 0 {
		t.Fatal(result)
	}
	request("GET", "/themes/unknown/daily/today/leaderboard", "", 400)
	request("GET", "/themes/bad!/daily/today/leaderboard", "", 400)
	create := request("POST", "/themes/geography/sessions", `{"modality":"daily","started_at":"2000-01-01T00:00:00Z"}`, 400)
	_ = create
	create = request("POST", "/themes/geography/sessions", `{"modality":"daily"}`, 201)
	var session models.Session
	if err = json.Unmarshal(create.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.StartedAt.IsZero() || session.CompletedAt != nil || session.DurationMS < 0 {
		t.Fatal("invalid initial timer", session)
	}
	request("GET", "/sessions/"+session.ID+"/result", "", 409)
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"Lucas"}`, 409)
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"  "}`, 400)
	request("POST", "/sessions/not-real/result", `{"player_name":"Lucas"}`, 404)
	// Set an earlier start without sleeping, to verify the server computes duration.
	if _, err = pool.Exec(ctx, `UPDATE game_sessions SET started_at=clock_timestamp()-interval '120 seconds' WHERE id=$1`, session.ID); err != nil {
		t.Fatal(err)
	}
	solution := solveSnapshot(t, snapshot)
	// The attempt that counts gives no feedback cell by cell.
	request("POST", "/sessions/"+session.ID+"/guesses", fmt.Sprintf(`{"row":0,"column":0,"answer_id":%q}`, solution[0][0]), 400)
	// Concurrent submissions must save exactly one immutable result.
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := sessions.Submit(ctx, session.ID, models.BoardSubmission{Matrix: solution})
			failures <- err
		}()
	}
	wg.Wait()
	close(failures)
	accepted := 0
	for err := range failures {
		if err == nil {
			accepted++
		} else if !errors.Is(err, engine.ErrSessionFinished) {
			t.Fatal(err)
		}
	}
	if accepted != 1 {
		t.Fatal("concurrent submissions accepted", accepted)
	}
	finished, err := repo.Gameplay.GetSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !finished.Won || finished.CompletedAt == nil || finished.DurationMS < 120000 || finished.Attempts != 9 {
		t.Fatal("incorrect completion", finished)
	}
	response := request("GET", "/sessions/"+session.ID+"/result", "", 200)
	var saved models.GameResult
	if err = json.Unmarshal(response.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.PlayerName != nil || saved.DurationMS != finished.DurationMS || !saved.CompletedAt.Equal(*finished.CompletedAt) {
		t.Fatal("result differs from session", saved)
	}
	if leaderboard().Total != 0 {
		t.Fatal("unnamed result was published")
	}
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"Lucas","duration_ms":1}`, 400)
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"Lucas\nadmin"}`, 400)
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"`+strings.Repeat("a", 41)+`"}`, 400)
	response = request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"  Lucas   Silva  "}`, 200)
	var published models.GameResult
	if err = json.Unmarshal(response.Body.Bytes(), &published); err != nil {
		t.Fatal(err)
	}
	if published.PlayerName == nil || *published.PlayerName != "Lucas Silva" {
		t.Fatal(published)
	}
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"Lucas Silva"}`, 200)
	request("POST", "/sessions/"+session.ID+"/result", `{"player_name":"Outro"}`, 409)
	again, err := repo.Gameplay.GetSessionResult(ctx, session.ID)
	if err != nil || again.DurationMS != saved.DurationMS || !again.CompletedAt.Equal(saved.CompletedAt) {
		t.Fatal("timer restarted", err)
	}
	var count int
	if err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM game_results").Scan(&count); err != nil || count != 1 {
		t.Fatal("duplicate result", count, err)
	}
	// Add reference results to check ordering, filters and the top-100 bound.
	add := func(key, name, theme, modality string, date *time.Time, boardID *int64, duration int64, attempts int) {
		t.Helper()
		_, err := pool.Exec(ctx, `INSERT INTO game_results(session_key,theme,modality,board_id,play_date,started_at,completed_at,duration_ms,attempts,player_name,official)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, fmt.Sprintf("%064s", key), theme, modality, boardID, date, now.Add(-time.Duration(duration)*time.Millisecond), now, duration, attempts, name, modality == "daily")
		if err != nil {
			t.Fatal(err)
		}
	}
	add("fast", "Rápido", "geography", "daily", &today, &board.ID, 1000, 10)
	add("tie", "Preciso", "geography", "daily", &today, &board.ID, 1000, 9)
	var oldID int64
	if err = pool.QueryRow(ctx, "SELECT id FROM daily_boards WHERE play_date=$1", yesterday).Scan(&oldID); err != nil {
		t.Fatal(err)
	}
	add("old", "Ontem", "geography", "daily", &yesterday, &oldID, 1, 9)
	add("practice", "Treino", "geography", "practice", nil, nil, 1, 9)
	ranking := leaderboard()
	if ranking.Total != 3 || ranking.Entries[0].PlayerName != "Preciso" || ranking.Entries[1].PlayerName != "Rápido" || ranking.Entries[2].PlayerName != "Lucas Silva" {
		t.Fatal("incorrect ordering/filter", ranking)
	}
	for i := 0; i < 101; i++ {
		add(fmt.Sprintf("extra%d", i), "Extra", "geography", "daily", &today, &board.ID, 200000+int64(i), 9)
	}
	ranking = leaderboard()
	if ranking.Total != 104 || len(ranking.Entries) != 100 || ranking.Entries[99].Position != 100 {
		t.Fatal("incorrect bound", ranking)
	}
	if _, err = pool.Exec(ctx, `UPDATE game_sessions SET expires_at=clock_timestamp()-interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Gameplay.PruneSessions(ctx); err != nil {
		t.Fatal(err)
	}
	request("GET", "/sessions/"+session.ID+"/result", "", 404)
	if leaderboard().Total != 104 {
		t.Fatal("results were deleted with sessions")
	}
}
