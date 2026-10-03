package repository

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
)

var ErrSessionNotFound = errors.New("sessão não encontrada ou expirada")

func (r *GameRepository) CreateSession(ctx context.Context, theme, modality string, boardID *int64, snapshot *models.BoardSnapshot) (*models.Session, error) {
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

const sessionSelect = `SELECT id,theme,modality,board_id,(SELECT play_date FROM daily_boards WHERE id=game_sessions.board_id),snapshot,matrix,attempts,won,created_at,expires_at FROM game_sessions WHERE id=$1 AND expires_at>NOW()`

func scanSession(row pgx.Row) (*models.Session, error) {
	s := &models.Session{}
	var snapshot, matrix []byte
	err := row.Scan(&s.ID, &s.Theme, &s.Modality, &s.BoardID, &s.BoardDate, &snapshot, &matrix, &s.Attempts, &s.Won, &s.CreatedAt, &s.ExpiresAt)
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
	for _, row := range s.Matrix {
		if len(row) != 3 {
			return nil, errors.New("matriz da sessão inválida")
		}
	}
	s.ApplySnapshot()
	return s, nil
}
func (r *GameRepository) GetSession(ctx context.Context, id string) (*models.Session, error) {
	return scanSession(r.db.QueryRow(ctx, sessionSelect, id))
}
func (r *GameRepository) SessionGuess(ctx context.Context, id string, g models.Guess) (*models.SessionGuessResult, error) {
	if g.Row < 0 || g.Row >= 3 || g.Column < 0 || g.Column >= 3 {
		return nil, errors.New("linha e coluna devem estar entre 0 e 2")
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
	if answer == "" {
		answer = g.CountryID
	} else if g.CountryID != "" && g.CountryID != answer {
		return nil, engine.ErrInvalidAnswer
	}
	answer, err = r.NormalizeAnswer(session.Theme, answer)
	if err != nil {
		return nil, err
	}
	correct, err := engine.Match(session.Snapshot, g.Row, g.Column, answer)
	if err != nil {
		return nil, err
	}
	result := &models.SessionGuessResult{Session: session}
	if session.Won {
		result.Reason = "finished"
		return result, nil
	}
	if session.Matrix[g.Row][g.Column] != "" {
		result.Reason = "occupied"
		return result, nil
	}
	session.Attempts++
	if session.Snapshot.Rules.UniqueAnswers {
		for _, row := range session.Matrix {
			for _, used := range row {
				if used == answer {
					correct = false
					result.Reason = "repeated"
				}
			}
		}
	}
	result.Correct = correct
	if correct {
		session.Matrix[g.Row][g.Column] = answer
	} else if result.Reason == "" {
		result.Reason = "incorrect"
	}
	session.Won = true
	for _, row := range session.Matrix {
		for _, cell := range row {
			if cell == "" {
				session.Won = false
			}
		}
	}
	matrix, err := json.Marshal(session.Matrix)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE game_sessions SET matrix=$2,attempts=$3,won=$4 WHERE id=$1`, id, matrix, session.Attempts, session.Won)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
func (r *GameRepository) PruneSessions(ctx context.Context) (int64, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM game_sessions WHERE expires_at<=NOW()`)
	return tag.RowsAffected(), err
}
