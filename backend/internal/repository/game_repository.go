package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrBoardNotFound = errors.New("tabuleiro não encontrado")
)

type GameRepository struct {
	db      *pgxpool.Pool
	domains *engine.Registry
}

func NewGameRepository(db *pgxpool.Pool) *GameRepository {
	r := &GameRepository{db: db, domains: engine.NewRegistry()}
	_ = r.domains.Register("geography", NewGeographyDomain(db))
	_ = r.domains.Register(ThemeBrasileirao, NewFootballDomain(db))
	_ = r.domains.Register(ThemeConmebol, NewConmebolDomain(db))
	return r
}

func (r *GameRepository) GetActiveCategories(ctx context.Context, gameMode string) ([]models.Category, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, slug, label, group_key, rule_type, rule_value, game_mode
		FROM categories WHERE game_mode = $1 AND is_active ORDER BY id`, gameMode)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar categorias: %w", err)
	}
	defer rows.Close()

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Category])
	if err != nil {
		return nil, fmt.Errorf("erro ao ler categorias: %w", err)
	}
	return categories, nil
}

func (r *GameRepository) GetDailyBoardByDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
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
func (r *GameRepository) GetBoardDates(ctx context.Context, gameMode string) ([]time.Time, error) {
	rows, err := r.db.Query(ctx, `
		SELECT play_date
		FROM daily_boards
		WHERE game_mode = $1
		ORDER BY play_date`, gameMode)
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

func categoryCondition(category models.Category, parameter int) (string, any, error) {
	placeholder := "$" + strconv.Itoa(parameter)
	switch category.RuleType {
	case "continent":
		return "continent = " + placeholder, category.RuleValue, nil
	case "language":
		return placeholder + " = ANY(languages)", category.RuleValue, nil
	case "currency":
		return placeholder + " = ANY(currencies)", category.RuleValue, nil
	case "membership":
		return placeholder + " = ANY(memberships)", category.RuleValue, nil
	case "driving_side":
		return "driving_side = " + placeholder, category.RuleValue, nil
	case "independent", "un_member":
		value, err := strconv.ParseBool(category.RuleValue)
		column := "is_independent"
		if category.RuleType == "un_member" {
			column = "is_un_member"
		}
		return column + " = " + placeholder, value, err
	case "landlocked":
		value, err := strconv.ParseBool(category.RuleValue)
		return "is_landlocked = " + placeholder, value, err
	case "border_count_min":
		value, err := strconv.Atoi(category.RuleValue)
		return "COALESCE(cardinality(borders), 0) >= " + placeholder, value, err
	case "timezone_count_min":
		value, err := strconv.Atoi(category.RuleValue)
		return "COALESCE(cardinality(timezones), 0) >= " + placeholder, value, err
	case "population_min", "population_max":
		value, err := strconv.ParseInt(category.RuleValue, 10, 64)
		operator := ">="
		if category.RuleType == "population_max" {
			operator = "<"
		}
		return "population " + operator + " " + placeholder, value, err
	case "area_min", "area_max":
		value, err := strconv.ParseFloat(category.RuleValue, 64)
		operator := ">="
		if category.RuleType == "area_max" {
			operator = "<"
		}
		return "area_km2 " + operator + " " + placeholder, value, err
	case "latitude_sign", "longitude_sign":
		column := "latitude"
		if category.RuleType == "longitude_sign" {
			column = "longitude"
		}
		if category.RuleValue == "positive" {
			return column + " >= " + placeholder, float64(0), nil
		}
		if category.RuleValue == "negative" {
			return column + " < " + placeholder, float64(0), nil
		}
	}
	return "", nil, fmt.Errorf("tipo de regra de categoria inválido: %q", category.RuleType)
}
