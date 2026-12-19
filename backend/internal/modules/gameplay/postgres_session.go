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
	"github.com/jackc/pgx/v5"
)

var ErrSessionNotFound = errors.New("sessão não encontrada ou expirada")

const pruneBatchSize = 1000

func validSessionID(id string) bool {
	if len(id) != 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func (r *PostgresRepository) CreateSession(ctx context.Context, theme, modality string, boardID *int64, snapshot *models.BoardSnapshot) (*models.Session, error) {
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return nil, err
	}
	if snapshot.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	id := hex.EncodeToString(token)
	_, err = r.db.Exec(ctx, `INSERT INTO game_sessions(id,theme,modality,board_id,snapshot,expires_at) VALUES($1,$2,$3,$4,$5,NOW()+interval '24 hours')`, id, theme, modality, boardID, raw)
	if err != nil {
		return nil, err
	}
	return r.GetSession(ctx, id)
}

func (r *PostgresRepository) CreateChallengeSession(ctx context.Context, theme, challengeCode, participantToken string, snapshot *models.BoardSnapshot) (*models.Session, error) {
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return nil, err
	}
	if snapshot.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	id := hex.EncodeToString(token)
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
	if validParticipantToken(participantToken) {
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

const sessionSelect = `SELECT id,theme,modality,board_id,(SELECT play_date FROM daily_boards WHERE id=game_sessions.board_id),snapshot,matrix,attempts,won,created_at,expires_at,started_at,completed_at,GREATEST(0,FLOOR(EXTRACT(EPOCH FROM (COALESCE(completed_at,clock_timestamp())-started_at))*1000))::bigint FROM game_sessions WHERE id=$1 AND expires_at>NOW()`

func scanSession(row pgx.Row) (*models.Session, error) {
	s := &models.Session{}
	var snapshot, matrix []byte
	err := row.Scan(&s.ID, &s.Theme, &s.Modality, &s.BoardID, &s.BoardDate, &snapshot, &matrix, &s.Attempts, &s.Won, &s.CreatedAt, &s.ExpiresAt, &s.StartedAt, &s.CompletedAt, &s.DurationMS)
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
	if !validSessionID(id) {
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
	if !validSessionID(id) {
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
	answer := g.AnswerID
	answer, err = r.normalizer.NormalizeAnswer(session.Theme, answer)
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
		_, err = tx.Exec(ctx, `INSERT INTO game_results(session_key,theme,modality,board_id,play_date,started_at,completed_at,duration_ms,attempts)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(session_key) DO NOTHING`,
			sessionKey(id), session.Theme, session.Modality, session.BoardID, session.BoardDate, session.StartedAt, session.CompletedAt, session.DurationMS, session.Attempts)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
func (r *PostgresRepository) SessionSubmit(ctx context.Context, id string, matrix [][]string) (*models.SessionSubmitResult, error) {
	if !validSessionID(id) {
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
	if session.Modality == "daily" && session.BoardID != nil {
		if err := recordDailyCellPicks(ctx, tx, *session.BoardID, session.Matrix, result.CellResults); err != nil {
			return nil, err
		}
	}
	if session.Modality == "challenge" {
		if err := recordChallengeParticipantResult(ctx, tx, id, session.CompletedAt, session.Won, result.CellResults, session.DurationMS); err != nil {
			return nil, err
		}
	}
	if session.Won {
		_, err = tx.Exec(ctx, `INSERT INTO game_results(session_key,theme,modality,board_id,play_date,started_at,completed_at,duration_ms,attempts)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(session_key) DO NOTHING`,
			sessionKey(id), session.Theme, session.Modality, session.BoardID, session.BoardDate, session.StartedAt, session.CompletedAt, session.DurationMS, session.Attempts)
		if err != nil {
			return nil, err
		}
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
			return total, nil
		}
	}
}
