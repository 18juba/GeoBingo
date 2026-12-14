package gameplay

import (
	"GeoBingo/internal/models"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrInvalidPlayerName = errors.New("nome deve ter entre 1 e 40 caracteres e não conter caracteres de controle")
var ErrResultNotReady = errors.New("a sessão ainda não tem um resultado concluído")
var ErrResultPublished = errors.New("o resultado já foi publicado com outro nome")

func sessionKey(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
func isDisallowedNameRune(r rune) bool {
	if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
		return true
	}
	switch r {
	case '\u2800', '\u3164', '\uFFA0', '\u115F', '\u1160', '\u180E':
		return true
	}
	return false
}

func normalizePlayerName(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", ErrInvalidPlayerName
	}
	combiningRun := 0
	hasVisible := false
	for _, r := range value {
		if isDisallowedNameRune(r) {
			return "", ErrInvalidPlayerName
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			combiningRun++
			if combiningRun > 2 {
				return "", ErrInvalidPlayerName
			}
		} else {
			combiningRun = 0
			if !unicode.IsSpace(r) {
				hasVisible = true
			}
		}
	}
	if !hasVisible {
		return "", ErrInvalidPlayerName
	}
	name := strings.Join(strings.Fields(value), " ")
	if len([]rune(name)) < 1 || len([]rune(name)) > 40 {
		return "", ErrInvalidPlayerName
	}
	return name, nil
}

const resultSelect = `SELECT id,theme,modality,play_date,started_at,completed_at,duration_ms,attempts,player_name FROM game_results WHERE session_key=$1`

func scanResult(row pgx.Row) (*models.GameResult, error) {
	result := &models.GameResult{}
	err := row.Scan(&result.ID, &result.Theme, &result.Modality, &result.PlayDate, &result.StartedAt, &result.CompletedAt, &result.DurationMS, &result.Attempts, &result.PlayerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrResultNotReady
	}
	return result, err
}
func (r *PostgresRepository) GetSessionResult(ctx context.Context, id string) (*models.GameResult, error) {
	if _, err := r.GetSession(ctx, id); err != nil {
		return nil, err
	}
	return scanResult(r.db.QueryRow(ctx, resultSelect, sessionKey(id)))
}
func (r *PostgresRepository) PublishResult(ctx context.Context, id, name string) (*models.GameResult, error) {
	name, err := normalizePlayerName(name)
	if err != nil {
		return nil, err
	}
	if !validSessionID(id) {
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
	result, err := scanResult(tx.QueryRow(ctx, resultSelect+` FOR UPDATE`, sessionKey(id)))
	if err != nil {
		return nil, err
	}
	if result.PlayerName != nil && *result.PlayerName != name {
		return nil, ErrResultPublished
	}
	if result.PlayerName == nil {
		if _, err = tx.Exec(ctx, `UPDATE game_results SET player_name=$2 WHERE session_key=$1 AND player_name IS NULL`, sessionKey(id), name); err != nil {
			return nil, err
		}
		result.PlayerName = &name
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
