package gameplay

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	leagueWeeklyWindowDays  = 7
	leagueMonthlyWindowDays = 30
	leagueMaxCustomDays     = 365
)

var (
	ErrLeagueNotFound          = errors.New("liga não encontrada")
	ErrLeagueNotMember         = errors.New("entre na liga antes de registrar seu resultado")
	ErrInvalidLeagueName       = errors.New("nome da liga deve ter entre 2 e 60 caracteres e não conter caracteres de controle")
	ErrInvalidLeaguePeriod     = errors.New("período da liga inválido; datas não podem estar no passado e a data final deve ser igual ou posterior à inicial")
	ErrLeagueOutsideWindow     = errors.New("só é possível registrar vitórias durante o período ativo da liga")
	ErrLeagueResultNotEligible = errors.New("apenas uma vitória concluída na cartela diária pode ser registrada na liga")
)

func dateUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func normalizeLeagueName(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", ErrInvalidLeagueName
	}
	combiningRun := 0
	hasVisible := false
	for _, r := range value {
		if isDisallowedNameRune(r) {
			return "", ErrInvalidLeagueName
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			combiningRun++
			if combiningRun > 2 {
				return "", ErrInvalidLeagueName
			}
		} else {
			combiningRun = 0
			if !unicode.IsSpace(r) {
				hasVisible = true
			}
		}
	}
	if !hasVisible {
		return "", ErrInvalidLeagueName
	}
	name := strings.Join(strings.Fields(value), " ")
	runes := len([]rune(name))
	if runes < 2 || runes > 60 {
		return "", ErrInvalidLeagueName
	}
	return name, nil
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

func (r *PostgresRepository) CreateLeague(ctx context.Context, theme string, request models.LeagueCreateRequest, existingToken string, today time.Time) (*models.League, error) {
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
	token := strings.TrimSpace(existingToken)
	if !validParticipantToken(token) {
		token, err = generateParticipantToken()
		if err != nil {
			return nil, err
		}
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateChallengeCode()
		if err != nil {
			return nil, err
		}
		league, collision, err := r.insertLeagueTx(ctx, code, theme, cleanName, cleanPlayer, kind, start, end, token)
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

func (r *PostgresRepository) insertLeagueTx(ctx context.Context, code, theme, name, playerName, durationKind string, start, end time.Time, token string) (*models.League, bool, error) {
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
	var memberID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO league_members (league_code, member_token, player_name)
		VALUES ($1, $2, $3)
		RETURNING id
	`, code, token, playerName).Scan(&memberID); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, false, err
	}
	return &models.League{
		Code:         code,
		Name:         name,
		Theme:        theme,
		DurationKind: durationKind,
		WindowStart:  start.Format("2006-01-02"),
		WindowEnd:    end.Format("2006-01-02"),
		Joined:       true,
		MemberToken:  token,
		Standings: []models.LeagueStanding{{
			ID:         memberID,
			PlayerName: playerName,
			IsSelf:     true,
			Wins:       0,
			Results:    []models.LeagueMemberResult{},
		}},
		CreatedAt: createdAt,
	}, false, nil
}

func loadLeagueStandings(ctx context.Context, q challengeQueryer, code, selfToken string, start, end time.Time) ([]models.LeagueStanding, bool, error) {
	if !validParticipantToken(selfToken) {
		selfToken = ""
	}
	rows, err := q.Query(ctx, `
		SELECT
			m.id,
			m.member_token,
			m.player_name,
			COUNT(r.id) FILTER (WHERE r.won) AS wins,
			MIN(r.duration_ms) FILTER (WHERE r.won) AS best_duration_ms,
			ROUND(AVG(r.duration_ms) FILTER (WHERE r.won))::bigint AS avg_duration_ms,
			MAX(r.play_date) FILTER (WHERE r.won) AS last_play_date
		FROM league_members m
		LEFT JOIN league_results r
			ON r.member_id = m.id
			AND r.league_code = m.league_code
			AND r.play_date >= $2
			AND r.play_date <= $3
		WHERE m.league_code = $1
		GROUP BY m.id, m.member_token, m.player_name
		ORDER BY wins DESC, best_duration_ms ASC NULLS LAST, avg_duration_ms ASC NULLS LAST, m.player_name ASC, m.id ASC
	`, code, start, end)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	standings := make([]models.LeagueStanding, 0)
	joined := false
	for rows.Next() {
		var s models.LeagueStanding
		var token string
		var lastDate *time.Time
		if err := rows.Scan(&s.ID, &token, &s.PlayerName, &s.Wins, &s.BestDuration, &s.AvgDuration, &lastDate); err != nil {
			return nil, false, err
		}
		if selfToken != "" && token == selfToken {
			s.IsSelf = true
			joined = true
		}
		if lastDate != nil {
			s.LastPlayDate = lastDate.Format("2006-01-02")
		}
		s.Results = []models.LeagueMemberResult{}
		standings = append(standings, s)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	detailRows, err := q.Query(ctx, `
		SELECT member_id, play_date, difficulty, duration_ms
		FROM league_results
		WHERE league_code = $1 AND won = TRUE AND play_date >= $2 AND play_date <= $3
		ORDER BY play_date DESC, id DESC
	`, code, start, end)
	if err != nil {
		return nil, false, err
	}
	defer detailRows.Close()

	byMember := make(map[int64][]models.LeagueMemberResult, len(standings))
	for detailRows.Next() {
		var memberID int64
		var playDate time.Time
		var difficulty string
		var durationMS int64
		if err := detailRows.Scan(&memberID, &playDate, &difficulty, &durationMS); err != nil {
			return nil, false, err
		}
		byMember[memberID] = append(byMember[memberID], models.LeagueMemberResult{
			PlayDate:   playDate.Format("2006-01-02"),
			Difficulty: normalizeBoardDifficulty(difficulty),
			DurationMS: durationMS,
		})
	}
	if err := detailRows.Err(); err != nil {
		return nil, false, err
	}
	for i := range standings {
		if list, ok := byMember[standings[i].ID]; ok {
			standings[i].Results = list
		}
	}
	return standings, joined, nil
}

func (r *PostgresRepository) GetLeague(ctx context.Context, code, memberToken string, _ time.Time) (*models.League, error) {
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
	standings, joined, err := loadLeagueStandings(ctx, r.db, league.Code, memberToken, startDay, endDay)
	if err != nil {
		return nil, err
	}
	league.WindowStart = startDay.Format("2006-01-02")
	league.WindowEnd = endDay.Format("2006-01-02")
	league.Joined = joined
	league.Standings = standings
	return &league, nil
}

func (r *PostgresRepository) JoinLeague(ctx context.Context, code, playerName, existingToken string, _ time.Time) (*models.League, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrLeagueNotFound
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

	token := strings.TrimSpace(existingToken)
	if !validParticipantToken(token) {
		token, err = generateParticipantToken()
		if err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO league_members (league_code, member_token, player_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (league_code, member_token)
		DO UPDATE SET player_name = EXCLUDED.player_name
	`, league.Code, token, cleanPlayer); err != nil {
		return nil, err
	}
	startDay, endDay := dateUTC(start), dateUTC(end)
	standings, joined, err := loadLeagueStandings(ctx, tx, league.Code, token, startDay, endDay)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	league.WindowStart = startDay.Format("2006-01-02")
	league.WindowEnd = endDay.Format("2006-01-02")
	league.Joined = joined
	league.MemberToken = token
	league.Standings = standings
	return &league, nil
}

func (r *PostgresRepository) RecordLeagueResult(ctx context.Context, code, memberToken, sessionID string, today time.Time) (*models.League, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrLeagueNotFound
	}
	if !validParticipantToken(memberToken) {
		return nil, ErrLeagueNotMember
	}
	if !validSessionID(sessionID) {
		return nil, ErrLeagueResultNotEligible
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

	startDay, endDay := dateUTC(start), dateUTC(end)
	todayDay := dateUTC(today)
	if todayDay.Before(startDay) || todayDay.After(endDay) {
		return nil, ErrLeagueOutsideWindow
	}

	var memberID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM league_members
		WHERE league_code = $1 AND member_token = $2
	`, league.Code, memberToken).Scan(&memberID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrLeagueNotMember
	}
	if err != nil {
		return nil, err
	}

	// Verify result strictly server-side from game_results (only written for won finished sessions).
	result, err := scanResult(tx.QueryRow(ctx, resultSelect, sessionKey(sessionID)))
	if errors.Is(err, ErrResultNotReady) {
		return nil, ErrLeagueResultNotEligible
	}
	if err != nil {
		return nil, err
	}
	if result.Modality != "daily" || result.Theme != league.Theme || result.PlayDate == nil || result.DurationMS < 0 {
		return nil, ErrLeagueResultNotEligible
	}
	playDay := dateUTC(*result.PlayDate)
	if playDay.Before(startDay) || playDay.After(endDay) {
		return nil, ErrLeagueOutsideWindow
	}

	var rawDifficulty string
	diffErr := tx.QueryRow(ctx, `
		SELECT COALESCE(snapshot->'statistics'->>'difficulty', 'any')
		FROM daily_boards
		WHERE game_mode = $1 AND play_date = $2
	`, league.Theme, playDay).Scan(&rawDifficulty)
	if diffErr != nil && !errors.Is(diffErr, pgx.ErrNoRows) {
		return nil, diffErr
	}
	difficulty := normalizeBoardDifficulty(rawDifficulty)

	if _, err := tx.Exec(ctx, `
		INSERT INTO league_results (league_code, member_id, play_date, won, duration_ms, difficulty)
		VALUES ($1, $2, $3, TRUE, $4, $5)
		ON CONFLICT (league_code, member_id, play_date) DO NOTHING
	`, league.Code, memberID, playDay, result.DurationMS, difficulty); err != nil {
		return nil, err
	}

	standings, joined, err := loadLeagueStandings(ctx, tx, league.Code, memberToken, startDay, endDay)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	league.WindowStart = startDay.Format("2006-01-02")
	league.WindowEnd = endDay.Format("2006-01-02")
	league.Joined = joined
	league.Standings = standings
	return &league, nil
}
