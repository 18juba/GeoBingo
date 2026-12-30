package boards

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

var ErrBoardNotFound = errors.New("tabuleiro não encontrado")

type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) GetDailyBoardByDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	var board models.DailyBoard
	var raw []byte
	err := r.db.QueryRow(ctx, `SELECT id,game_mode,play_date,created_at,snapshot FROM daily_boards WHERE game_mode=$1 AND play_date=$2`, gameMode, date).Scan(&board.ID, &board.Theme, &board.PlayDate, &board.CreatedAt, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBoardNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("tabuleiro sem snapshot: aplique a migration 4")
	}
	if err := json.Unmarshal(raw, &board.Snapshot); err != nil {
		return nil, fmt.Errorf("snapshot inválido: %w", err)
	}
	if err := engine.ValidateSnapshot(board.Snapshot); err != nil {
		return nil, errors.New("snapshot incompleto")
	}
	if board.Snapshot.Statistics.Difficulty == "" {
		board.Snapshot.Statistics = engine.Statistics(board.Snapshot.Cells)
	}
	board.Modality = "daily"
	board.ApplySnapshot()
	return &board, nil
}
func (r *PostgresRepository) GetBoardDates(ctx context.Context, gameMode string, maxDate time.Time) ([]time.Time, error) {
	rows, err := r.db.Query(ctx, `
		SELECT play_date
		FROM daily_boards
		WHERE game_mode = $1 AND play_date <= $2
		ORDER BY play_date`, gameMode, maxDate)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar datas dos tabuleiros: %w", err)
	}
	defer rows.Close()

	dates, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return nil, fmt.Errorf("erro ao ler datas dos tabuleiros: %w", err)
	}
	return dates, nil
}

func (r *PostgresRepository) GetBoardDifficulties(ctx context.Context, gameMode string, maxDate time.Time) (map[time.Time]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT play_date, COALESCE(snapshot->'statistics'->>'difficulty', '')
		FROM daily_boards
		WHERE game_mode = $1 AND play_date <= $2
		ORDER BY play_date`, gameMode, maxDate)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar dificuldades dos tabuleiros: %w", err)
	}
	defer rows.Close()

	out := make(map[time.Time]string)
	for rows.Next() {
		var playDate time.Time
		var difficulty string
		if err := rows.Scan(&playDate, &difficulty); err != nil {
			return nil, fmt.Errorf("erro ao ler dificuldade do tabuleiro: %w", err)
		}
		out[playDate] = difficulty
	}
	return out, rows.Err()
}

func (r *PostgresRepository) SaveSnapshotBoard(ctx context.Context, theme string, date time.Time, snapshot *models.BoardSnapshot) (*models.DailyBoard, error) {
	if err := engine.ValidateSnapshot(snapshot); err != nil {
		return nil, err
	}
	if snapshot.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	statistics := engine.Statistics(snapshot.Cells)
	if statistics.Minimum < snapshot.Rules.MinimumCandidates || (snapshot.Rules.UniqueAnswers && !engine.DistinctAssignment(snapshot.Cells)) {
		return nil, errors.New("snapshot não permite um tabuleiro válido")
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	rows := make([]int64, 0, 3)
	columns := make([]int64, 0, 3)
	for _, c := range snapshot.Rows {
		rows = append(rows, c.ID)
	}
	for _, c := range snapshot.Columns {
		columns = append(columns, c.ID)
	}
	_, err = r.db.Exec(ctx, `INSERT INTO daily_boards(game_mode,play_date,row_category_ids,column_category_ids,snapshot) VALUES($1,$2,$3,$4,$5) ON CONFLICT(game_mode,play_date) DO NOTHING`, theme, date, rows, columns, raw)
	if err != nil {
		return nil, err
	}
	return r.GetDailyBoardByDate(ctx, theme, date)
}
