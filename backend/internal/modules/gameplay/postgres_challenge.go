package gameplay

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrChallengeNotFound = errors.New("desafio não encontrado ou expirado")

const (
	challengeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	challengeCodeLen  = 8
)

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

func (r *PostgresRepository) CreateChallenge(ctx context.Context, theme, difficulty string, snapshot *models.BoardSnapshot) (*models.ChallengeBoard, error) {
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return nil, err
	}
	if snapshot.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	if difficulty == "" {
		difficulty = "any"
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}

	var challenge models.ChallengeBoard
	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateChallengeCode()
		if err != nil {
			return nil, err
		}
		err = r.db.QueryRow(ctx, `
			INSERT INTO challenge_boards (code, theme, difficulty, snapshot, expires_at)
			VALUES ($1, $2, $3, $4, NOW() + interval '7 days')
			RETURNING code, theme, difficulty, expires_at
		`, code, theme, difficulty, raw).Scan(&challenge.Code, &challenge.Theme, &challenge.Difficulty, &challenge.ExpiresAt)
		if err == nil {
			board := &models.DailyBoard{Theme: theme, Modality: "challenge", Snapshot: snapshot}
			board.ApplySnapshot()
			challenge.Board = board
			return &challenge, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue
		}
		return nil, err
	}
	return nil, errors.New("não foi possível gerar código único de desafio")
}

func (r *PostgresRepository) GetChallenge(ctx context.Context, theme, code string) (*models.ChallengeBoard, *models.BoardSnapshot, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, nil, ErrChallengeNotFound
	}
	var challenge models.ChallengeBoard
	var raw []byte
	err := r.db.QueryRow(ctx, `
		SELECT code, theme, difficulty, snapshot, expires_at
		FROM challenge_boards
		WHERE code = $1 AND theme = $2 AND expires_at > NOW()
	`, normalized, theme).Scan(&challenge.Code, &challenge.Theme, &challenge.Difficulty, &raw, &challenge.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrChallengeNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	var snapshot models.BoardSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, nil, err
	}
	if err := engine.ValidateSnapshot(&snapshot); err != nil {
		return nil, nil, err
	}
	board := &models.DailyBoard{Theme: challenge.Theme, Modality: "challenge", Snapshot: &snapshot}
	board.ApplySnapshot()
	challenge.Board = board
	return &challenge, &snapshot, nil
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
