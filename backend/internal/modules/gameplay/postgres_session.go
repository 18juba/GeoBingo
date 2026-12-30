package gameplay

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrSessionNotFound = errors.New("sessão não encontrada ou expirada")

const pruneBatchSize = 1000

// NewSession describes a match about to start. PlayerKey is empty when the
// browser sent no anonymous token; Official asks for the attempt that counts.
type NewSession struct {
	Theme     string
	Modality  string
	BoardID   *int64
	Snapshot  *models.BoardSnapshot
	PlayerKey string
	Official  bool
	Day       time.Time
}

// CreateSession opens a match. Asking again for an official attempt still in
// progress returns the same one, clock included; once finished, it is practice.
func (r *PostgresRepository) CreateSession(ctx context.Context, input NewSession) (*models.Session, error) {
	id, raw, err := prepareSession(input.Theme, input.Snapshot)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := recordActivity(ctx, tx, input.PlayerKey, input.Day); err != nil {
		return nil, err
	}
	insert := func(official bool) (int64, error) {
		tag, err := tx.Exec(ctx, `
			INSERT INTO game_sessions(id,theme,modality,board_id,snapshot,expires_at,player_key,official)
			SELECT $1,$2,$3,$4::bigint,$5,NOW()+interval '24 hours',NULLIF($6,''),$7::boolean
			WHERE NOT $7::boolean OR NOT EXISTS (
				SELECT 1 FROM game_results WHERE player_key=$6 AND board_id=$4::bigint AND official
			)
			ON CONFLICT (player_key,board_id) WHERE official DO NOTHING
		`, id, input.Theme, input.Modality, input.BoardID, raw, input.PlayerKey, official)
		return tag.RowsAffected(), err
	}
	inserted, err := insert(input.Official && input.PlayerKey != "")
	if err != nil {
		return nil, err
	}
	if inserted == 0 {
		err := tx.QueryRow(ctx, `
			SELECT id FROM game_sessions
			WHERE player_key=$1 AND board_id=$2 AND official AND completed_at IS NULL AND expires_at>NOW()
		`, input.PlayerKey, input.BoardID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = insert(false)
		}
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetSession(ctx, id)
}

func prepareSession(theme string, snapshot *models.BoardSnapshot) (id string, raw []byte, err error) {
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return "", nil, err
	}
	if snapshot.Theme != theme {
		return "", nil, engine.ErrUnsupportedTheme
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", nil, err
	}
	raw, err = json.Marshal(snapshot)
	return hex.EncodeToString(token), raw, err
}

func (r *PostgresRepository) CreateChallengeSession(ctx context.Context, theme, challengeCode, participantToken string, snapshot *models.BoardSnapshot) (*models.Session, error) {
	id, raw, err := prepareSession(theme, snapshot)
	if err != nil {
		return nil, err
	}
	normalizedCode := normalizeChallengeCode(challengeCode)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO game_sessions(id,theme,modality,board_id,snapshot,expires_at) VALUES($1,$2,'challenge',NULL,$3,NOW()+interval '24 hours')`, id, theme, raw); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO session_challenges(session_id,challenge_code) VALUES($1,$2)`, id, normalizedCode); err != nil {
		return nil, err
	}
	if game.ValidToken(participantToken) {
		var hasParticipants bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass('challenge_participants') IS NOT NULL`).Scan(&hasParticipants); err != nil {
			return nil, err
		}
		if hasParticipants {
			if _, err := tx.Exec(ctx, `
				UPDATE challenge_participants
				SET session_id = $1
				WHERE challenge_code = $2 AND participant_token = $3 AND completed_at IS NULL
			`, id, normalizedCode, participantToken); err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetSession(ctx, id)
}

const sessionSelect = `SELECT id,theme,modality,board_id,COALESCE(player_key,''),official,(SELECT play_date FROM daily_boards WHERE id=game_sessions.board_id),snapshot,matrix,attempts,won,created_at,expires_at,started_at,completed_at,GREATEST(0,FLOOR(EXTRACT(EPOCH FROM (COALESCE(completed_at,clock_timestamp())-started_at))*1000))::bigint FROM game_sessions WHERE id=$1 AND expires_at>NOW()`

func scanSession(row pgx.Row) (*models.Session, error) {
	s := &models.Session{}
	var snapshot, matrix []byte
	err := row.Scan(&s.ID, &s.Theme, &s.Modality, &s.BoardID, &s.PlayerKey, &s.Official, &s.BoardDate, &snapshot, &matrix, &s.Attempts, &s.Won, &s.CreatedAt, &s.ExpiresAt, &s.StartedAt, &s.CompletedAt, &s.DurationMS)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(snapshot, &s.Snapshot); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(matrix, &s.Matrix); err != nil {
		return nil, err
	}
	if err := engine.ValidateSnapshot(s.Snapshot); err != nil {
		return nil, err
	}
	if len(s.Matrix) != 3 {
		return nil, errors.New("matriz da sessão inválida")
	}
	complete := true
	for _, row := range s.Matrix {
		if len(row) != 3 {
			return nil, errors.New("matriz da sessão inválida")
		}
		for _, cell := range row {
			if cell == "" {
				complete = false
			}
		}
	}
	s.Finished = s.Won || s.CompletedAt != nil
	if s.Finished {
		if s.Won {
			s.CellResults = []bool{true, true, true, true, true, true, true, true, true}
		} else if complete {
			cells, _, evalErr := engine.EvaluateMatrix(s.Snapshot, s.Matrix)
			if evalErr == nil {
				s.CellResults = cells
			}
		}
	}
	s.ApplySnapshot()
	return s, nil
}
func (r *PostgresRepository) GetSession(ctx context.Context, id string) (*models.Session, error) {
	if !game.ValidToken(id) {
		return nil, ErrSessionNotFound
	}
	s, err := scanSession(r.db.QueryRow(ctx, sessionSelect, id))
	if err != nil {
		return nil, err
	}
	if s.Modality == "challenge" {
		_ = r.db.QueryRow(ctx, `SELECT challenge_code FROM session_challenges WHERE session_id=$1`, id).Scan(&s.ChallengeCode)
	}
	return s, nil
}
func (r *PostgresRepository) SessionGuess(ctx context.Context, id string, g models.Guess) (*models.SessionGuessResult, error) {
	if !game.ValidToken(id) {
		return nil, ErrSessionNotFound
	}
	if g.Row < 0 || g.Row >= 3 || g.Column < 0 || g.Column >= 3 {
		return nil, game.ErrInvalidCell
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	session, err := scanSession(tx.QueryRow(ctx, sessionSelect+` FOR UPDATE OF game_sessions`, id))
	if err != nil {
		return nil, err
	}
	// Feedback cell by cell would hand over the answers of the attempt that counts.
	if session.Official {
		return nil, ErrInvalidSessionRequest
	}
	answer, err := r.normalizer.NormalizeAnswer(session.Theme, g.AnswerID)
	if err != nil {
		return nil, err
	}
	result, changed, err := engine.ApplyGuess(session, g, answer)
	if err != nil {
		return nil, err
	}
	if !changed {
		return result, nil
	}
	matrix, err := json.Marshal(session.Matrix)
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `UPDATE game_sessions SET matrix=$2,attempts=$3,won=$4,
 completed_at=CASE WHEN $4 THEN GREATEST(started_at,clock_timestamp()) ELSE completed_at END
 WHERE id=$1 RETURNING completed_at,GREATEST(0,FLOOR(EXTRACT(EPOCH FROM (COALESCE(completed_at,clock_timestamp())-started_at))*1000))::bigint`, id, matrix, session.Attempts, session.Won).Scan(&session.CompletedAt, &session.DurationMS)
	if err != nil {
		return nil, err
	}
	session.Finished = session.Won || session.CompletedAt != nil
	if session.Won {
		if err := recordResult(ctx, tx, session, models.BoardSize*models.BoardSize); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
func (r *PostgresRepository) SessionSubmit(ctx context.Context, id string, matrix [][]string) (*models.SessionSubmitResult, error) {
	if !game.ValidToken(id) {
		return nil, ErrSessionNotFound
	}
	if len(matrix) != models.BoardSize {
		return nil, game.ErrInvalidMatrix
	}
	for _, row := range matrix {
		if len(row) != models.BoardSize {
			return nil, game.ErrInvalidMatrix
		}
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	session, err := scanSession(tx.QueryRow(ctx, sessionSelect+` FOR UPDATE OF game_sessions`, id))
	if err != nil {
		return nil, err
	}
	normalized := make([][]string, models.BoardSize)
	for row := 0; row < models.BoardSize; row++ {
		normalized[row] = make([]string, models.BoardSize)
		for col := 0; col < models.BoardSize; col++ {
			answer, err := r.normalizer.NormalizeAnswer(session.Theme, matrix[row][col])
			if err != nil {
				return nil, err
			}
			normalized[row][col] = answer
		}
	}
	result, err := engine.ApplySubmission(session, normalized)
	if err != nil {
		return nil, err
	}
	rawMatrix, err := json.Marshal(session.Matrix)
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `UPDATE game_sessions SET matrix=$2,attempts=$3,won=$4,
 completed_at=GREATEST(started_at,clock_timestamp())
 WHERE id=$1 RETURNING completed_at,GREATEST(0,FLOOR(EXTRACT(EPOCH FROM (completed_at-started_at))*1000))::bigint`,
		id, rawMatrix, session.Attempts, session.Won).Scan(&session.CompletedAt, &session.DurationMS)
	if err != nil {
		return nil, err
	}
	session.Finished = true
	if session.Official {
		if err := recordDailyCellPicks(ctx, tx, *session.BoardID, session.Matrix, result.CellResults); err != nil {
			return nil, err
		}
	}
	if session.Modality == "challenge" {
		if err := recordChallengeParticipantResult(ctx, tx, id, session.CompletedAt, session.Won, result.CellResults, session.DurationMS); err != nil {
			return nil, err
		}
	}
	if err := recordResult(ctx, tx, session, countCorrect(result.CellResults)); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
func (r *PostgresRepository) PruneSessions(ctx context.Context) (int64, error) {
	var total int64
	for {
		if ctx != nil && ctx.Err() != nil {
			return total, ctx.Err()
		}
		tag, err := r.db.Exec(ctx, `DELETE FROM game_sessions WHERE id IN (SELECT id FROM game_sessions WHERE expires_at<=NOW() LIMIT $1)`, pruneBatchSize)
		if err != nil {
			return total, err
		}
		deleted := tag.RowsAffected()
		total += deleted
		if deleted < pruneBatchSize {
			var hasChallenges bool
			if err := r.db.QueryRow(ctx, `SELECT to_regclass('challenge_boards') IS NOT NULL`).Scan(&hasChallenges); err == nil && hasChallenges {
				_, _ = r.db.Exec(ctx, `DELETE FROM challenge_boards WHERE expires_at <= NOW()`)
			}
			var hasBackups bool
			if err := r.db.QueryRow(ctx, `SELECT to_regclass('local_backups') IS NOT NULL`).Scan(&hasBackups); err == nil && hasBackups {
				_, _ = r.db.Exec(ctx, `DELETE FROM local_backups WHERE expires_at <= NOW()`)
			}
			_, _ = r.db.Exec(ctx, `DELETE FROM player_activity WHERE activity_date < CURRENT_DATE - $1::int`, activityRetentionDays)
			return total, nil
		}
	}
}

func countCorrect(results []bool) int {
	correct := 0
	for _, ok := range results {
		if ok {
			correct++
		}
	}
	return correct
}
