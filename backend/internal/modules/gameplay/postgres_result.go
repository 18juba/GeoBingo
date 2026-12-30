package gameplay

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrResultNotReady    = errors.New("a sessão ainda não tem um resultado concluído")
	ErrResultPublished   = errors.New("o resultado já foi publicado com outro nome")
	ErrResultNotOfficial = errors.New("só a primeira tentativa do dia entra no ranking")
)

const resultSelect = `SELECT id,theme,modality,play_date,started_at,completed_at,duration_ms,attempts,official,won,correct_count,player_name FROM game_results WHERE session_key=$1`

func scanResult(row pgx.Row) (*models.GameResult, error) {
	result := &models.GameResult{}
	err := row.Scan(&result.ID, &result.Theme, &result.Modality, &result.PlayDate, &result.StartedAt, &result.CompletedAt, &result.DurationMS, &result.Attempts, &result.Official, &result.Won, &result.CorrectCount, &result.PlayerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrResultNotReady
	}
	return result, err
}

// recordResult keeps every win and every official attempt. Losses outside the
// official attempt have no use after the session expires.
func recordResult(ctx context.Context, tx pgx.Tx, session *models.Session, correct int) error {
	if !session.Won && !session.Official {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO game_results(session_key,theme,modality,board_id,play_date,started_at,completed_at,duration_ms,attempts,player_key,official,won,correct_count)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NULLIF($10,''),$11,$12,$13)
		ON CONFLICT DO NOTHING
	`, game.TokenKey(session.ID), session.Theme, session.Modality, session.BoardID, session.BoardDate, session.StartedAt, session.CompletedAt,
		session.DurationMS, session.Attempts, session.PlayerKey, session.Official, session.Won, correct)
	return err
}

func (r *PostgresRepository) GetSessionResult(ctx context.Context, id string) (*models.GameResult, error) {
	if _, err := r.GetSession(ctx, id); err != nil {
		return nil, err
	}
	return scanResult(r.db.QueryRow(ctx, resultSelect, game.TokenKey(id)))
}

func (r *PostgresRepository) PublishResult(ctx context.Context, id, name string) (*models.GameResult, error) {
	name, err := normalizePlayerName(name)
	if err != nil {
		return nil, err
	}
	if !game.ValidToken(id) {
		return nil, ErrSessionNotFound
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
	if !session.Won || session.CompletedAt == nil {
		return nil, ErrResultNotReady
	}
	if session.Modality == "daily" && !session.Official {
		return nil, ErrResultNotOfficial
	}
	result, err := scanResult(tx.QueryRow(ctx, resultSelect+` FOR UPDATE`, game.TokenKey(id)))
	if err != nil {
		return nil, err
	}
	if result.PlayerName != nil && *result.PlayerName != name {
		return nil, ErrResultPublished
	}
	if result.PlayerName == nil {
		if _, err = tx.Exec(ctx, `UPDATE game_results SET player_name=$2 WHERE session_key=$1 AND player_name IS NULL`, game.TokenKey(id), name); err != nil {
			return nil, err
		}
		result.PlayerName = &name
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

// DailyStanding counts the official players of a board and how many of them did
// worse: fewer correct cells, or as many but slower.
func (r *PostgresRepository) DailyStanding(ctx context.Context, boardID int64, correct int, durationMS int64) (players, worse int, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE correct_count < $2 OR (correct_count = $2 AND duration_ms > $3))
		FROM game_results
		WHERE board_id = $1 AND official
	`, boardID, correct, durationMS).Scan(&players, &worse)
	return players, worse, err
}
