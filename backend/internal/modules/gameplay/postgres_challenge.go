package gameplay

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	ChallengeStatusWaiting   = "waiting"
	ChallengeStatusStarted   = "started"
	maxChallengeParticipants = 2
	challengeAlphabet        = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	challengeCodeLen         = 8
)

var (
	ErrChallengeNotFound     = errors.New("desafio não encontrado ou expirado")
	ErrChallengeNotStarted   = errors.New("a sala de desafio ainda está aguardando início")
	ErrChallengeNeedsPlayers = errors.New("aguarde outro jogador entrar na sala para iniciar")
	ErrChallengeRoomFull     = errors.New("esta sala de desafio já está cheia")
	ErrChallengeNotMember    = errors.New("entre na sala antes de iniciar o desafio")
	ErrChallengeHostOnly     = errors.New("apenas o anfitrião pode iniciar a partida")
)

type challengeQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func normalizeChallengeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func validChallengeCode(code string) bool {
	if len(code) < 6 || len(code) > 16 {
		return false
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func validParticipantToken(token string) bool {
	return validSessionID(token)
}

func generateChallengeCode() (string, error) {
	buf := make([]byte, challengeCodeLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	var out strings.Builder
	out.Grow(challengeCodeLen)
	for _, b := range buf {
		out.WriteByte(challengeAlphabet[int(b)%len(challengeAlphabet)])
	}
	return out.String(), nil
}

func generateParticipantToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func loadChallengeParticipants(ctx context.Context, q challengeQueryer, code, selfToken string) ([]models.ChallengeParticipant, bool, error) {
	if !validParticipantToken(selfToken) {
		selfToken = ""
	}
	rows, err := q.Query(ctx, `
		SELECT id, participant_token, player_name, is_host, joined_at, filled_count, completed_at, won, correct_count, duration_ms
		FROM challenge_participants
		WHERE challenge_code = $1
		ORDER BY joined_at ASC, id ASC
	`, code)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	participants := make([]models.ChallengeParticipant, 0)
	joined := false
	for rows.Next() {
		var p models.ChallengeParticipant
		var token string
		var completedAt *time.Time
		if err := rows.Scan(&p.ID, &token, &p.PlayerName, &p.IsHost, &p.JoinedAt, &p.FilledCount, &completedAt, &p.Won, &p.CorrectCount, &p.DurationMS); err != nil {
			return nil, false, err
		}
		if selfToken != "" && token == selfToken {
			p.IsSelf = true
			joined = true
		}
		p.Finished = completedAt != nil
		participants = append(participants, p)
	}
	return participants, joined, rows.Err()
}

func attachStartedChallengeBoard(challenge *models.ChallengeBoard, snapshot *models.BoardSnapshot) {
	if challenge.Status != ChallengeStatusStarted || snapshot == nil {
		challenge.Board = nil
		return
	}
	board := &models.DailyBoard{Theme: challenge.Theme, Modality: "challenge", Snapshot: snapshot}
	board.ApplySnapshot()
	challenge.Board = board
}

func (r *PostgresRepository) CreateChallenge(ctx context.Context, theme, difficulty, playerName string, snapshot *models.BoardSnapshot) (*models.ChallengeBoard, error) {
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return nil, err
	}
	if snapshot.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	if difficulty == "" {
		difficulty = "any"
	}
	var normalizedName string
	if strings.TrimSpace(playerName) != "" {
		var err error
		normalizedName, err = normalizePlayerName(playerName)
		if err != nil {
			return nil, err
		}
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateChallengeCode()
		if err != nil {
			return nil, err
		}
		challenge, collision, err := r.insertChallengeTx(ctx, code, theme, difficulty, normalizedName, raw)
		if err == nil {
			return challenge, nil
		}
		if collision {
			continue
		}
		return nil, err
	}
	return nil, errors.New("não foi possível gerar código único de desafio")
}

func (r *PostgresRepository) insertChallengeTx(ctx context.Context, code, theme, difficulty, playerName string, rawSnapshot []byte) (*models.ChallengeBoard, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx)

	var challenge models.ChallengeBoard
	err = tx.QueryRow(ctx, `
		INSERT INTO challenge_boards (code, theme, difficulty, snapshot, status, expires_at)
		VALUES ($1, $2, $3, $4, 'waiting', NOW() + interval '7 days')
		RETURNING code, theme, difficulty, status, started_at, expires_at
	`, code, theme, difficulty, rawSnapshot).Scan(
		&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &challenge.ExpiresAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, true, err
		}
		return nil, false, err
	}
	challenge.Participants = make([]models.ChallengeParticipant, 0)
	if playerName != "" {
		token, err := generateParticipantToken()
		if err != nil {
			return nil, false, err
		}
		var participant models.ChallengeParticipant
		err = tx.QueryRow(ctx, `
			INSERT INTO challenge_participants (challenge_code, participant_token, player_name, is_host)
			VALUES ($1, $2, $3, TRUE)
			RETURNING id, player_name, is_host, joined_at
		`, challenge.Code, token, playerName).Scan(&participant.ID, &participant.PlayerName, &participant.IsHost, &participant.JoinedAt)
		if err != nil {
			return nil, false, err
		}
		participant.IsSelf = true
		challenge.Participants = append(challenge.Participants, participant)
		challenge.Joined = true
		challenge.ParticipantToken = token
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, false, err
	}
	return &challenge, false, nil
}

func (r *PostgresRepository) GetChallenge(ctx context.Context, theme, code, participantToken string) (*models.ChallengeBoard, *models.BoardSnapshot, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, nil, ErrChallengeNotFound
	}
	var challenge models.ChallengeBoard
	var raw []byte
	var rematchCode *string
	var err error
	if theme != "" {
		err = r.db.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND theme = $2 AND expires_at > NOW()
		`, normalized, theme).Scan(
			&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &raw, &challenge.ExpiresAt, &rematchCode,
		)
	} else {
		err = r.db.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND expires_at > NOW()
		`, normalized).Scan(
			&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &raw, &challenge.ExpiresAt, &rematchCode,
		)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrChallengeNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if rematchCode != nil {
		challenge.RematchCode = *rematchCode
	}
	var snapshot models.BoardSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, nil, err
	}
	if err := engine.ValidateSnapshot(&snapshot); err != nil {
		return nil, nil, err
	}
	participants, joined, err := loadChallengeParticipants(ctx, r.db, challenge.Code, participantToken)
	if err != nil {
		return nil, nil, err
	}
	challenge.Participants = participants
	challenge.Joined = joined
	attachStartedChallengeBoard(&challenge, &snapshot)
	return &challenge, &snapshot, nil
}

func (r *PostgresRepository) JoinChallenge(ctx context.Context, theme, code, playerName, existingToken string) (*models.ChallengeBoard, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrChallengeNotFound
	}
	name, err := normalizePlayerName(playerName)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var challenge models.ChallengeBoard
	var raw []byte
	var rematchCode *string
	if theme != "" {
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND theme = $2 AND expires_at > NOW()
			FOR UPDATE
		`, normalized, theme).Scan(
			&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &raw, &challenge.ExpiresAt, &rematchCode,
		)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND expires_at > NOW()
			FOR UPDATE
		`, normalized).Scan(
			&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &raw, &challenge.ExpiresAt, &rematchCode,
		)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrChallengeNotFound
	}
	if err != nil {
		return nil, err
	}
	if rematchCode != nil {
		challenge.RematchCode = *rematchCode
	}
	var snapshot models.BoardSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, err
	}
	if err := engine.ValidateSnapshot(&snapshot); err != nil {
		return nil, err
	}

	participants, alreadyJoined, err := loadChallengeParticipants(ctx, tx, challenge.Code, existingToken)
	if err != nil {
		return nil, err
	}

	token := existingToken
	if alreadyJoined && validParticipantToken(existingToken) {
		if _, err := tx.Exec(ctx, `
			UPDATE challenge_participants
			SET player_name = $1
			WHERE challenge_code = $2 AND participant_token = $3
		`, name, challenge.Code, existingToken); err != nil {
			return nil, err
		}
	} else {
		if len(participants) >= maxChallengeParticipants {
			return nil, ErrChallengeRoomFull
		}
		token, err = generateParticipantToken()
		if err != nil {
			return nil, err
		}
		isHost := len(participants) == 0
		if _, err := tx.Exec(ctx, `
			INSERT INTO challenge_participants (challenge_code, participant_token, player_name, is_host)
			VALUES ($1, $2, $3, $4)
		`, challenge.Code, token, name, isHost); err != nil {
			return nil, err
		}
	}

	participants, joined, err := loadChallengeParticipants(ctx, tx, challenge.Code, token)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	challenge.Participants = participants
	challenge.Joined = joined
	challenge.ParticipantToken = token
	attachStartedChallengeBoard(&challenge, &snapshot)
	return &challenge, nil
}

func (r *PostgresRepository) StartChallenge(ctx context.Context, theme, code, participantToken string) (*models.ChallengeBoard, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrChallengeNotFound
	}
	if !validParticipantToken(participantToken) {
		return nil, ErrChallengeNotMember
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var challenge models.ChallengeBoard
	var raw []byte
	var rematchCode *string
	if theme != "" {
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND theme = $2 AND expires_at > NOW()
			FOR UPDATE
		`, normalized, theme).Scan(
			&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &raw, &challenge.ExpiresAt, &rematchCode,
		)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND expires_at > NOW()
			FOR UPDATE
		`, normalized).Scan(
			&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.Status, &challenge.StartedAt, &raw, &challenge.ExpiresAt, &rematchCode,
		)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrChallengeNotFound
	}
	if err != nil {
		return nil, err
	}
	if rematchCode != nil {
		challenge.RematchCode = *rematchCode
	}
	var snapshot models.BoardSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, err
	}
	if err := engine.ValidateSnapshot(&snapshot); err != nil {
		return nil, err
	}

	participants, joined, err := loadChallengeParticipants(ctx, tx, challenge.Code, participantToken)
	if err != nil {
		return nil, err
	}
	if !joined {
		return nil, ErrChallengeNotMember
	}
	callerIsHost := false
	for _, p := range participants {
		if p.IsSelf && p.IsHost {
			callerIsHost = true
			break
		}
	}
	if challenge.Status == ChallengeStatusWaiting {
		if !callerIsHost {
			return nil, ErrChallengeHostOnly
		}
		if len(participants) < 2 {
			return nil, ErrChallengeNeedsPlayers
		}
		err = tx.QueryRow(ctx, `
			UPDATE challenge_boards
			SET status = 'started', started_at = NOW()
			WHERE code = $1
			RETURNING status, started_at
		`, challenge.Code).Scan(&challenge.Status, &challenge.StartedAt)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	challenge.Participants = participants
	challenge.Joined = true
	attachStartedChallengeBoard(&challenge, &snapshot)
	return &challenge, nil
}

func (r *PostgresRepository) RematchChallenge(ctx context.Context, theme, code, participantToken string, snapshot *models.BoardSnapshot) (*models.ChallengeBoard, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrChallengeNotFound
	}
	if !validParticipantToken(participantToken) {
		return nil, ErrChallengeNotMember
	}
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return nil, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var oldCode, oldTheme, oldDifficulty string
	var existingRematch *string
	if theme != "" {
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND theme = $2 AND expires_at > NOW()
			FOR UPDATE
		`, normalized, theme).Scan(&oldCode, &oldTheme, &oldDifficulty, &existingRematch)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND expires_at > NOW()
			FOR UPDATE
		`, normalized).Scan(&oldCode, &oldTheme, &oldDifficulty, &existingRematch)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrChallengeNotFound
	}
	if err != nil {
		return nil, err
	}
	if snapshot.Theme != oldTheme {
		return nil, engine.ErrUnsupportedTheme
	}

	oldParticipants, joined, err := loadChallengeParticipants(ctx, tx, oldCode, participantToken)
	if err != nil {
		return nil, err
	}
	if !joined {
		return nil, ErrChallengeNotMember
	}
	callerName := ""
	for _, p := range oldParticipants {
		if p.IsSelf {
			callerName = p.PlayerName
			break
		}
	}

	if existingRematch != nil && *existingRematch != "" {
		var target models.ChallengeBoard
		var targetRaw []byte
		var targetRematch *string
		err = tx.QueryRow(ctx, `
			SELECT code, theme, difficulty, status, started_at, snapshot, expires_at, rematch_code
			FROM challenge_boards
			WHERE code = $1 AND expires_at > NOW()
			FOR UPDATE
		`, *existingRematch).Scan(
			&target.Code, &target.Theme, &target.Difficulty, &target.Status, &target.StartedAt, &targetRaw, &target.ExpiresAt, &targetRematch,
		)
		if err == nil {
			if targetRematch != nil {
				target.RematchCode = *targetRematch
			}
			var targetSnap models.BoardSnapshot
			if err := json.Unmarshal(targetRaw, &targetSnap); err != nil {
				return nil, err
			}
			if err := engine.ValidateSnapshot(&targetSnap); err != nil {
				return nil, err
			}
			participants, alreadyInTarget, err := loadChallengeParticipants(ctx, tx, target.Code, participantToken)
			if err != nil {
				return nil, err
			}
			returnedToken := ""
			if !alreadyInTarget && len(participants) < maxChallengeParticipants && callerName != "" {
				// Avoid matching the existing participant row by name if same player reopened from another tab;
				// generate a fresh participant_token because challenge_participants.participant_token is globally UNIQUE.
				freshToken, err := generateParticipantToken()
				if err != nil {
					return nil, err
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO challenge_participants (challenge_code, participant_token, player_name, is_host)
					VALUES ($1, $2, $3, FALSE)
				`, target.Code, freshToken, callerName); err != nil {
					return nil, err
				}
				returnedToken = freshToken
				participants, alreadyInTarget, err = loadChallengeParticipants(ctx, tx, target.Code, freshToken)
				if err != nil {
					return nil, err
				}
			}
			if err := tx.Commit(ctx); err != nil {
				return nil, err
			}
			target.Participants = participants
			target.Joined = alreadyInTarget
			target.ParticipantToken = returnedToken
			attachStartedChallengeBoard(&target, &targetSnap)
			return &target, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}

	rawSnapshot, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	var newChallenge models.ChallengeBoard
	inserted := false
	for attempt := 0; attempt < 5; attempt++ {
		newCode, err := generateChallengeCode()
		if err != nil {
			return nil, err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO challenge_boards (code, theme, difficulty, snapshot, status, expires_at)
			VALUES ($1, $2, $3, $4, 'waiting', NOW() + interval '7 days')
			RETURNING code, theme, difficulty, status, started_at, expires_at
		`, newCode, oldTheme, oldDifficulty, rawSnapshot).Scan(
			&newChallenge.Code, &newChallenge.Theme, &newChallenge.Difficulty, &newChallenge.Status, &newChallenge.StartedAt, &newChallenge.ExpiresAt,
		)
		if err == nil {
			inserted = true
			break
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue
		}
		return nil, err
	}
	if !inserted {
		return nil, errors.New("não foi possível gerar código único de revanche")
	}

	freshToken, err := generateParticipantToken()
	if err != nil {
		return nil, err
	}
	var host models.ChallengeParticipant
	err = tx.QueryRow(ctx, `
		INSERT INTO challenge_participants (challenge_code, participant_token, player_name, is_host)
		VALUES ($1, $2, $3, TRUE)
		RETURNING id, player_name, is_host, joined_at
	`, newChallenge.Code, freshToken, callerName).Scan(&host.ID, &host.PlayerName, &host.IsHost, &host.JoinedAt)
	if err != nil {
		return nil, err
	}
	host.IsSelf = true
	if _, err := tx.Exec(ctx, `
		UPDATE challenge_boards
		SET rematch_code = $2
		WHERE code = $1
	`, oldCode, newChallenge.Code); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	newChallenge.Participants = []models.ChallengeParticipant{host}
	newChallenge.Joined = true
	newChallenge.ParticipantToken = freshToken
	return &newChallenge, nil
}

func (r *PostgresRepository) UpdateChallengeProgress(ctx context.Context, theme, code, participantToken string, filledCount int) error {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return ErrChallengeNotFound
	}
	if !validParticipantToken(participantToken) {
		return ErrChallengeNotMember
	}
	if filledCount < 0 || filledCount > models.BoardSize*models.BoardSize {
		return ErrInvalidSessionRequest
	}
	var exists bool
	var err error
	if theme != "" {
		err = r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM challenge_boards WHERE code = $1 AND theme = $2 AND expires_at > NOW())`, normalized, theme).Scan(&exists)
	} else {
		err = r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM challenge_boards WHERE code = $1 AND expires_at > NOW())`, normalized).Scan(&exists)
	}
	if err != nil {
		return err
	}
	if !exists {
		return ErrChallengeNotFound
	}
	tag, err := r.db.Exec(ctx, `
		UPDATE challenge_participants
		SET filled_count = $1
		WHERE challenge_code = $2 AND participant_token = $3 AND completed_at IS NULL
	`, filledCount, normalized, participantToken)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var isMember bool
		if checkErr := r.db.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM challenge_participants WHERE challenge_code = $1 AND participant_token = $2
			)
		`, normalized, participantToken).Scan(&isMember); checkErr != nil {
			return checkErr
		}
		if !isMember {
			return ErrChallengeNotMember
		}
	}
	return nil
}

func recordChallengeParticipantResult(ctx context.Context, tx pgx.Tx, sessionID string, completedAt *time.Time, won bool, results []bool, durationMS int64) error {
	var hasTable bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('challenge_participants') IS NOT NULL`).Scan(&hasTable); err != nil || !hasTable {
		return err
	}
	correct := 0
	for _, ok := range results {
		if ok {
			correct++
		}
	}
	_, err := tx.Exec(ctx, `
		UPDATE challenge_participants
		SET filled_count = 9, completed_at = $2, won = $3, correct_count = $4, duration_ms = $5
		WHERE session_id = $1 AND completed_at IS NULL
	`, sessionID, completedAt, won, correct, durationMS)
	return err
}

func recordDailyCellPicks(ctx context.Context, tx pgx.Tx, boardID int64, matrix [][]string, results []bool) error {
	if len(results) != models.BoardSize*models.BoardSize {
		return nil
	}
	var hasTable bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('daily_cell_picks') IS NOT NULL`).Scan(&hasTable); err != nil || !hasTable {
		return err
	}
	const upsertSQL = `
		INSERT INTO daily_cell_picks (board_id, cell_index, entity_id, pick_count)
		VALUES ($1, $2, $3, 1)
		ON CONFLICT (board_id, cell_index, entity_id)
		DO UPDATE SET pick_count = daily_cell_picks.pick_count + 1
	`
	batch := &pgx.Batch{}
	queued := 0
	for r := 0; r < models.BoardSize; r++ {
		for c := 0; c < models.BoardSize; c++ {
			idx := r*models.BoardSize + c
			if !results[idx] {
				continue
			}
			entityID := matrix[r][c]
			if entityID == "" {
				continue
			}
			batch.Queue(upsertSQL, boardID, idx, entityID)
			queued++
		}
	}
	if queued == 0 {
		return nil
	}
	br := tx.SendBatch(ctx, batch)
	for i := 0; i < queued; i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return err
		}
	}
	return br.Close()
}

func (r *PostgresRepository) GetDailyCellPicks(ctx context.Context, boardID int64) (map[int]map[string]int, error) {
	rows, err := r.db.Query(ctx, `
		SELECT cell_index, entity_id, pick_count
		FROM daily_cell_picks
		WHERE board_id = $1
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int]map[string]int, models.BoardSize*models.BoardSize)
	for rows.Next() {
		var idx int
		var entityID string
		var count int
		if err := rows.Scan(&idx, &entityID, &count); err != nil {
			return nil, err
		}
		if out[idx] == nil {
			out[idx] = make(map[string]int)
		}
		out[idx][entityID] = count
	}
	return out, rows.Err()
}
