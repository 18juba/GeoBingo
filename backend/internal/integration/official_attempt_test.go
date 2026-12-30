package integration_test

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/gameplay"
	"GeoBingo/internal/modules/reminders"

	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func officialFixtures(t *testing.T) (*pgxpool.Pool, *testModules, *gameplay.Service, *models.DailyBoard, time.Time) {
	t.Helper()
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
	today := game.NewClock(time.UTC).Today()
	if _, err := repo.Boards.SaveSnapshotBoard(ctx, "geography", today.AddDate(0, 0, -1), snapshot); err != nil {
		t.Fatal(err)
	}
	board, err := repo.Boards.SaveSnapshotBoard(ctx, "geography", today, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return pool, repo, newTestSessionService(repo, newTestBoardService(repo, nil, time.UTC)), board, today
}

func playerKeyFor(n int) string { return game.PlayerKey(fmt.Sprintf("%064x", n)) }

// oneWrongCell keeps the matrix valid but swaps a correct answer for an unknown one.
func oneWrongCell(t *testing.T, snapshot *models.BoardSnapshot) [][]string {
	t.Helper()
	matrix := solveSnapshot(t, snapshot)
	used := map[string]bool{}
	for _, row := range matrix {
		for _, id := range row {
			used[id] = true
		}
	}
	for i, cell := range snapshot.Cells {
		for _, id := range snapshot.EntityIDs {
			if !used[id] && len(engine.Intersection(cell, []string{id})) == 0 {
				matrix[i/3][i%3] = id
				return matrix
			}
		}
	}
	t.Fatal("fixture needs an entity outside some cell")
	return nil
}

func TestOnlyTheFirstDailyAttemptCounts(t *testing.T) {
	pool, _, sessions, board, today := officialFixtures(t)
	ctx := context.Background()
	daily := models.SessionRequest{Modality: "daily", PlayerKey: playerKeyFor(1)}

	first, err := sessions.Create(ctx, "geography", daily)
	if err != nil || !first.Official {
		t.Fatal("first attempt must be official", first, err)
	}
	again, err := sessions.Create(ctx, "geography", daily)
	if err != nil || again.ID != first.ID || !again.StartedAt.Equal(first.StartedAt) {
		t.Fatal("reopening the board restarted the clock", again, err)
	}
	// Practising meanwhile must not touch the attempt in progress.
	if other, err := sessions.Create(ctx, "geography", models.SessionRequest{Modality: "practice", PlayerKey: daily.PlayerKey}); err != nil || other.Official {
		t.Fatal(other, err)
	}
	archive := daily
	archive.Date = today.AddDate(0, 0, -1).Format("2006-01-02")
	if old, err := sessions.Create(ctx, "geography", archive); err != nil || old.Official {
		t.Fatal("archive board became official", old, err)
	}

	lost, err := sessions.Submit(ctx, first.ID, models.BoardSubmission{Matrix: oneWrongCell(t, board.Snapshot)})
	if err != nil || lost.Won {
		t.Fatal(lost, err)
	}
	result, err := sessions.GetResult(ctx, first.ID)
	if err != nil || result.Won || result.CorrectCount != 8 || !result.Official {
		t.Fatal("official loss not recorded", result, err)
	}

	// The answers are out: winning now is practice.
	second, err := sessions.Create(ctx, "geography", daily)
	if err != nil || second.Official || second.ID == first.ID {
		t.Fatal("second attempt became official", second, err)
	}
	if won, err := sessions.Submit(ctx, second.ID, models.BoardSubmission{Matrix: solveSnapshot(t, board.Snapshot)}); err != nil || !won.Won {
		t.Fatal(won, err)
	}
	if _, err := sessions.PublishResult(ctx, second.ID, models.PublishResultRequest{PlayerName: "Lucas"}); !errors.Is(err, gameplay.ErrResultNotOfficial) {
		t.Fatal("second attempt reached the ranking", err)
	}
	// Even after its session is pruned, the first attempt remains the only one.
	if _, err := pool.Exec(ctx, `DELETE FROM game_sessions`); err != nil {
		t.Fatal(err)
	}
	if third, err := sessions.Create(ctx, "geography", daily); err != nil || third.Official {
		t.Fatal("pruning gave another official attempt", third, err)
	}
	var picks int
	if err := pool.QueryRow(ctx, `SELECT COALESCE(SUM(pick_count),0) FROM daily_cell_picks`).Scan(&picks); err != nil || picks != 8 {
		t.Fatal("only official picks may feed the rarity", picks, err)
	}
}

func TestConcurrentStartsShareTheOfficialAttempt(t *testing.T) {
	_, _, sessions, _, _ := officialFixtures(t)
	ids := make(chan string, 8)
	for i := 0; i < cap(ids); i++ {
		go func() {
			session, err := sessions.Create(context.Background(), "geography", models.SessionRequest{Modality: "daily", PlayerKey: playerKeyFor(1)})
			if err != nil || !session.Official {
				t.Error(session, err)
				ids <- ""
				return
			}
			ids <- session.ID
		}()
	}
	first := <-ids
	for i := 1; i < cap(ids); i++ {
		if id := <-ids; id != first {
			t.Fatal("two official attempts for the same player")
		}
	}
}

func TestLeaguesCountOfficialMatchesByThemselves(t *testing.T) {
	_, _, sessions, board, _ := officialFixtures(t)
	ctx := context.Background()
	perfect, almost := playerKeyFor(1), playerKeyFor(2)
	play := func(player string, matrix [][]string) {
		t.Helper()
		session, err := sessions.Create(ctx, "geography", models.SessionRequest{Modality: "daily", PlayerKey: player})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sessions.Submit(ctx, session.ID, models.BoardSubmission{Matrix: matrix}); err != nil {
			t.Fatal(err)
		}
	}
	// Played before joining, on the same day: it still counts.
	play(almost, oneWrongCell(t, board.Snapshot))
	league, err := sessions.CreateLeague(ctx, "geography", models.LeagueCreateRequest{Name: "Amigos", PlayerName: "Quase"}, almost)
	if err != nil {
		t.Fatal(err)
	}
	if !league.Joined || len(league.Standings) != 1 || league.Standings[0].Points != 8 {
		t.Fatalf("new league ignored the match already played: %+v", league.Standings)
	}
	if _, err := sessions.JoinLeague(ctx, league.Code, models.LeagueJoinRequest{PlayerName: "Perfeito"}, perfect); err != nil {
		t.Fatal(err)
	}
	play(perfect, solveSnapshot(t, board.Snapshot))
	play(perfect, solveSnapshot(t, board.Snapshot)) // practice, ignored

	league, err = sessions.GetLeague(ctx, league.Code, almost)
	if err != nil || !league.Joined || len(league.Standings) != 2 {
		t.Fatal(league, err)
	}
	leader, runnerUp := league.Standings[0], league.Standings[1]
	if leader.PlayerName != "Perfeito" || leader.Points != 9 || leader.Wins != 1 || leader.IsSelf || len(leader.Results) != 1 || leader.AvgDuration == nil {
		t.Fatalf("unexpected leader %+v", leader)
	}
	if runnerUp.PlayerName != "Quase" || runnerUp.Points != 8 || runnerUp.Wins != 0 || !runnerUp.IsSelf || len(runnerUp.Results) != 1 || runnerUp.Results[0].Correct != 8 {
		t.Fatalf("unexpected runner-up %+v", runnerUp)
	}
	if visitor, err := sessions.GetLeague(ctx, league.Code, ""); err != nil || visitor.Joined {
		t.Fatal("visitor became a member", err)
	}
	if _, err := sessions.JoinLeague(ctx, league.Code, models.LeagueJoinRequest{PlayerName: "Alguém"}, ""); !errors.Is(err, gameplay.ErrPlayerRequired) {
		t.Fatal(err)
	}
}

func TestDailyComparisonAndRetention(t *testing.T) {
	pool, repo, sessions, board, today := officialFixtures(t)
	ctx := context.Background()
	session, err := sessions.Create(ctx, "geography", models.SessionRequest{Modality: "daily", PlayerKey: playerKeyFor(1)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Submit(ctx, session.ID, models.BoardSubmission{Matrix: oneWrongCell(t, board.Snapshot)}); err != nil {
		t.Fatal(err)
	}
	// Twenty others: five perfect, ten slower with as many hits, five with fewer.
	for i := 0; i < 20; i++ {
		correct, duration := 9, int64(1)
		if i >= 5 {
			correct, duration = 8, 3_600_000
		}
		if i >= 15 {
			correct, duration = 3, 1
		}
		if _, err := pool.Exec(ctx, `INSERT INTO game_results(session_key,theme,modality,board_id,play_date,started_at,completed_at,duration_ms,attempts,player_key,official,won,correct_count)
 VALUES($1,'geography','daily',$2,$3,NOW(),NOW(),$4,9,$1,TRUE,$5,$6)`, playerKeyFor(100+i), board.ID, today, duration, correct == 9, correct); err != nil {
			t.Fatal(err)
		}
	}
	review, err := sessions.Review(ctx, session.ID)
	if err != nil || review.BetterThan == nil || *review.BetterThan != 75 || len(review.Rarity) != 9 {
		t.Fatalf("expected better than 75%%: %+v %v", review, err)
	}

	for i, offsets := range [][]int{{-9, -8, -2}, {-9, -2, 0}, {-9}, {0}} {
		for _, offset := range offsets {
			if _, err := pool.Exec(ctx, `INSERT INTO player_activity VALUES($1,$2)`, playerKeyFor(200+i), today.AddDate(0, 0, offset)); err != nil {
				t.Fatal(err)
			}
		}
	}
	report, err := repo.Gameplay.RetentionReport(ctx, 30, today)
	if err != nil || len(report) != 4 {
		t.Fatal(report, err)
	}
	newest, oldest := report[0], report[3]
	// Three players today: the one above, a returning one and a newcomer.
	if newest.Active != 3 || newest.New != 2 || newest.Returning != 1 || newest.Day1 != nil {
		t.Fatalf("unexpected today %+v", newest)
	}
	if oldest.New != 3 || oldest.Day1 == nil || *oldest.Day1 != 33.3 || oldest.Day7 == nil || *oldest.Day7 != 66.7 || oldest.Day30 != nil {
		t.Fatalf("unexpected cohort %+v", oldest)
	}
}

func TestRemindersReachOnlyWhoHasNotPlayed(t *testing.T) {
	pool, _, sessions, board, today := officialFixtures(t)
	ctx := context.Background()
	repo := reminders.NewPostgresRepository(pool)
	played, waiting, later := playerKeyFor(1), playerKeyFor(2), playerKeyFor(3)
	for player, hour := range map[string]int{played: 22, waiting: 22, later: 23} {
		if err := repo.Save(ctx, player, "https://web.push.apple.com/"+player, hour); err != nil {
			t.Fatal(err)
		}
	}
	session, err := sessions.Create(ctx, "geography", models.SessionRequest{Modality: "daily", PlayerKey: played})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Submit(ctx, session.ID, models.BoardSubmission{Matrix: solveSnapshot(t, board.Snapshot)}); err != nil {
		t.Fatal(err)
	}
	claim := func(day time.Time) []string {
		t.Helper()
		due, err := repo.Claim(ctx, "geography", day, 22)
		if err != nil {
			t.Fatal(err)
		}
		return due
	}
	if due := claim(today); len(due) != 1 || due[0] != "https://web.push.apple.com/"+waiting {
		t.Fatal("unexpected reminders", due)
	}
	if due := claim(today); len(due) != 0 {
		t.Fatal("reminded twice on the same day", due)
	}
	if due := claim(today.AddDate(0, 0, 1)); len(due) != 2 {
		t.Fatal("next day must remind again", due)
	}
	if err := repo.DeletePlayer(ctx, waiting); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteEndpoint(ctx, "https://web.push.apple.com/"+played); err != nil {
		t.Fatal(err)
	}
	if due := claim(today.AddDate(0, 0, 2)); len(due) != 0 {
		t.Fatal("cancelled reminders still sent", due)
	}
}
