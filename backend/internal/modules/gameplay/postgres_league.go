package gameplay

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	leagueWeeklyWindowDays  = 7
	leagueMonthlyWindowDays = 30
	leagueMaxCustomDays     = 365
)

var (
	ErrLeagueNotFound      = errors.New("liga não encontrada")
	ErrPlayerRequired      = errors.New("identificador anônimo do jogador ausente")
	ErrInvalidLeaguePeriod = errors.New("período da liga inválido; datas não podem estar no passado e a data final deve ser igual ou posterior à inicial")
)

func dateUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func resolveLeaguePeriod(durationKind, startRaw, endRaw string, today time.Time) (string, time.Time, time.Time, error) {
	todayDay := dateUTC(today)
	kind := strings.TrimSpace(durationKind)
	if kind == "" {
		kind = "7d"
	}
	switch kind {
	case "7d":
		return "7d", todayDay, todayDay.AddDate(0, 0, leagueWeeklyWindowDays-1), nil
	case "30d":
		return "30d", todayDay, todayDay.AddDate(0, 0, leagueMonthlyWindowDays-1), nil
	case "custom":
		start, err := game.ParseDate(strings.TrimSpace(startRaw))
		if err != nil {
			return "", time.Time{}, time.Time{}, ErrInvalidLeaguePeriod
		}
		end, err := game.ParseDate(strings.TrimSpace(endRaw))
		if err != nil {
			return "", time.Time{}, time.Time{}, ErrInvalidLeaguePeriod
		}
		startDay := dateUTC(start)
		endDay := dateUTC(end)
		if startDay.Before(todayDay) || endDay.Before(startDay) {
			return "", time.Time{}, time.Time{}, ErrInvalidLeaguePeriod
		}
		if int(endDay.Sub(startDay).Hours()/24)+1 > leagueMaxCustomDays {
			return "", time.Time{}, time.Time{}, ErrInvalidLeaguePeriod
		}
		return "custom", startDay, endDay, nil
	default:
		return "", time.Time{}, time.Time{}, ErrInvalidLeaguePeriod
	}
}

func normalizeBoardDifficulty(raw string) string {
	switch strings.TrimSpace(raw) {
	case "easy", "medium", "hard":
		return strings.TrimSpace(raw)
	default:
		return "any"
	}
}

func (r *PostgresRepository) CreateLeague(ctx context.Context, theme string, request models.LeagueCreateRequest, playerKey string, today time.Time) (*models.League, error) {
	if playerKey == "" {
		return nil, ErrPlayerRequired
	}
	cleanName, err := normalizeLeagueName(request.Name)
	if err != nil {
		return nil, err
	}
	cleanPlayer, err := normalizePlayerName(request.PlayerName)
	if err != nil {
		return nil, err
	}
	kind, start, end, err := resolveLeaguePeriod(request.DurationKind, request.StartDate, request.EndDate, today)
	if err != nil {
		return nil, err
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateChallengeCode()
		if err != nil {
			return nil, err
		}
		league, collision, err := r.insertLeagueTx(ctx, code, theme, cleanName, cleanPlayer, kind, start, end, playerKey)
		if err == nil {
			return league, nil
		}
		if collision {
			continue
		}
		return nil, err
	}
	return nil, errors.New("não foi possível gerar código único de liga")
}

func (r *PostgresRepository) insertLeagueTx(ctx context.Context, code, theme, name, playerName, durationKind string, start, end time.Time, playerKey string) (*models.League, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx)

	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO leagues (code, name, theme, duration_kind, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at
	`, code, name, theme, durationKind, start, end).Scan(&createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, true, err
		}
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO league_members (league_code, player_key, player_name)
		VALUES ($1, $2, $3)
	`, code, playerKey, playerName); err != nil {
		return nil, false, err
	}
	league := &models.League{
		Code:         code,
		Name:         name,
		Theme:        theme,
		DurationKind: durationKind,
		WindowStart:  start.Format("2006-01-02"),
		WindowEnd:    end.Format("2006-01-02"),
		CreatedAt:    createdAt,
	}
	// The creator may have already played today's board.
	if err := loadLeagueStandings(ctx, tx, league, playerKey, start, end); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, false, err
	}
	return league, false, nil
}

// loadLeagueStandings reads the official daily results of each member during the
// league, so every match counts without anyone having to register it.
func loadLeagueStandings(ctx context.Context, q challengeQueryer, league *models.League, selfKey string, start, end time.Time) error {
	rows, err := q.Query(ctx, `
		SELECT
			m.id,
			m.player_key,
			m.player_name,
			COALESCE(SUM(r.correct_count), 0) AS points,
			COUNT(r.id) FILTER (WHERE r.won) AS wins,
			ROUND(AVG(r.duration_ms))::bigint AS avg_duration_ms
		FROM league_members m
		LEFT JOIN game_results r
			ON r.player_key = m.player_key
			AND r.official
			AND r.theme = $2
			AND r.play_date BETWEEN $3 AND $4
		WHERE m.league_code = $1
		GROUP BY m.id
		ORDER BY points DESC, wins DESC, avg_duration_ms ASC NULLS LAST, m.player_name ASC, m.id ASC
	`, league.Code, league.Theme, start, end)
	if err != nil {
		return err
	}
	defer rows.Close()

	league.Standings = make([]models.LeagueStanding, 0)
	position := make(map[int64]int)
	for rows.Next() {
		standing := models.LeagueStanding{Results: []models.LeagueMemberResult{}}
		var playerKey string
		if err := rows.Scan(&standing.ID, &playerKey, &standing.PlayerName, &standing.Points, &standing.Wins, &standing.AvgDuration); err != nil {
			return err
		}
		if selfKey != "" && playerKey == selfKey {
			standing.IsSelf = true
			league.Joined = true
		}
		position[standing.ID] = len(league.Standings)
		league.Standings = append(league.Standings, standing)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	details, err := q.Query(ctx, `
		SELECT m.id, r.play_date, COALESCE(b.snapshot->'statistics'->>'difficulty', 'any'), r.correct_count, r.duration_ms
		FROM league_members m
		JOIN game_results r
			ON r.player_key = m.player_key
			AND r.official
			AND r.theme = $2
			AND r.play_date BETWEEN $3 AND $4
		JOIN daily_boards b ON b.id = r.board_id
		WHERE m.league_code = $1
		ORDER BY r.play_date DESC
	`, league.Code, league.Theme, start, end)
	if err != nil {
		return err
	}
	defer details.Close()
	for details.Next() {
		var memberID int64
		var playDate time.Time
		var result models.LeagueMemberResult
		if err := details.Scan(&memberID, &playDate, &result.Difficulty, &result.Correct, &result.DurationMS); err != nil {
			return err
		}
		result.PlayDate = playDate.Format("2006-01-02")
		result.Difficulty = normalizeBoardDifficulty(result.Difficulty)
		if index, ok := position[memberID]; ok {
			league.Standings[index].Results = append(league.Standings[index].Results, result)
		}
	}
	return details.Err()
}

func (r *PostgresRepository) GetLeague(ctx context.Context, code, playerKey string) (*models.League, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrLeagueNotFound
	}
	var league models.League
	var start, end time.Time
	err := r.db.QueryRow(ctx, `
		SELECT code, name, theme, duration_kind, start_date, end_date, created_at
		FROM leagues
		WHERE code = $1
	`, normalized).Scan(&league.Code, &league.Name, &league.Theme, &league.DurationKind, &start, &end, &league.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrLeagueNotFound
	}
	if err != nil {
		return nil, err
	}
	startDay, endDay := dateUTC(start), dateUTC(end)
	if err := loadLeagueStandings(ctx, r.db, &league, playerKey, startDay, endDay); err != nil {
		return nil, err
	}
	league.WindowStart = startDay.Format("2006-01-02")
	league.WindowEnd = endDay.Format("2006-01-02")
	return &league, nil
}

func (r *PostgresRepository) JoinLeague(ctx context.Context, code, playerName, playerKey string) (*models.League, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrLeagueNotFound
	}
	if playerKey == "" {
		return nil, ErrPlayerRequired
	}
	cleanPlayer, err := normalizePlayerName(playerName)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var league models.League
	var start, end time.Time
	err = tx.QueryRow(ctx, `
		SELECT code, name, theme, duration_kind, start_date, end_date, created_at
		FROM leagues
		WHERE code = $1
		FOR SHARE
	`, normalized).Scan(&league.Code, &league.Name, &league.Theme, &league.DurationKind, &start, &end, &league.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrLeagueNotFound
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO league_members (league_code, player_key, player_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (league_code, player_key)
		DO UPDATE SET player_name = EXCLUDED.player_name
	`, league.Code, playerKey, cleanPlayer); err != nil {
		return nil, err
	}
	startDay, endDay := dateUTC(start), dateUTC(end)
	if err := loadLeagueStandings(ctx, tx, &league, playerKey, startDay, endDay); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	league.WindowStart = startDay.Format("2006-01-02")
	league.WindowEnd = endDay.Format("2006-01-02")
	return &league, nil
}
