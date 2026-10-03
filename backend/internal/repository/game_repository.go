package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrBoardNotFound   = errors.New("tabuleiro não encontrado")
	ErrCountryNotFound = errors.New("país não encontrado")
)

type GameRepository struct {
	db      *pgxpool.Pool
	domains *engine.Registry
}

func NewGameRepository(db *pgxpool.Pool) *GameRepository {
	r := &GameRepository{db: db, domains: engine.NewRegistry()}
	_ = r.domains.Register("geography", NewGeographyDomain(db))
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

func (r *GameRepository) CandidateCountryIDs(ctx context.Context, first, second models.Category) ([]string, error) {
	firstSQL, firstArg, err := categoryCondition(first, 1)
	if err != nil {
		return nil, err
	}
	secondSQL, secondArg, err := categoryCondition(second, 2)
	if err != nil {
		return nil, err
	}

	query := `SELECT id FROM countries WHERE (` + firstSQL + `) AND (` + secondSQL + `) ORDER BY id`
	rows, err := r.db.Query(ctx, query, firstArg, secondArg)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar interseção de categorias: %w", err)
	}
	defer rows.Close()

	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("erro ao ler países candidatos: %w", err)
	}
	return ids, nil
}

func (r *GameRepository) SaveDailyBoard(ctx context.Context, gameMode string, date time.Time, rowIDs, columnIDs []int64) (*models.DailyBoard, error) {
	catalog, err := r.LoadCatalog(ctx, gameMode)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.Category{}
	for _, c := range catalog.Categories {
		byID[c.ID] = c
	}
	selectIDs := func(ids []int64) ([]models.Category, error) {
		items := []models.Category{}
		for _, id := range ids {
			c, ok := byID[id]
			if !ok {
				return nil, fmt.Errorf("categoria %d inexistente ou inativa", id)
			}
			items = append(items, c)
		}
		return items, nil
	}
	if len(rowIDs) != 3 || len(columnIDs) != 3 {
		return nil, errors.New("tabuleiro deve ser 3x3")
	}
	rows, err := selectIDs(rowIDs)
	if err != nil {
		return nil, err
	}
	columns, err := selectIDs(columnIDs)
	if err != nil {
		return nil, err
	}
	snapshot := catalog.Snapshot(rows, columns)
	if snapshot.Statistics.Minimum < 2 || !engine.DistinctAssignment(snapshot.Cells) {
		return nil, errors.New("tabuleiro sem solução válida")
	}
	return r.SaveSnapshotBoard(ctx, gameMode, date, snapshot)
}
func (r *GameRepository) GetDailyBoardByDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	var board models.DailyBoard
	var raw []byte
	err := r.db.QueryRow(ctx, `SELECT id,game_mode,play_date,created_at,snapshot FROM daily_boards WHERE game_mode=$1 AND play_date=$2`, gameMode, date).Scan(&board.ID, &board.GameMode, &board.PlayDate, &board.CreatedAt, &raw)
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

func (r *GameRepository) categoriesByIDs(ctx context.Context, gameMode string, ids []int64) ([]models.Category, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, slug, label, group_key, rule_type, rule_value, game_mode
		FROM categories WHERE game_mode = $1 AND id = ANY($2)`, gameMode, ids)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar categorias do tabuleiro: %w", err)
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Category])
	if err != nil {
		return nil, fmt.Errorf("erro ao ler categorias do tabuleiro: %w", err)
	}
	byID := make(map[int64]models.Category, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	ordered := make([]models.Category, 0, len(ids))
	for _, id := range ids {
		category, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("categoria %d do tabuleiro não existe", id)
		}
		ordered = append(ordered, category)
	}
	return ordered, nil
}

func (r *GameRepository) CountryMatches(ctx context.Context, countryID string, first, second models.Category) (bool, error) {
	firstSQL, firstArg, err := categoryCondition(first, 2)
	if err != nil {
		return false, err
	}
	secondSQL, secondArg, err := categoryCondition(second, 3)
	if err != nil {
		return false, err
	}
	query := `SELECT COALESCE((` + firstSQL + `) AND (` + secondSQL + `), FALSE) FROM countries WHERE id = $1`
	var matches bool
	if err := r.db.QueryRow(ctx, query, strings.ToUpper(countryID), firstArg, secondArg).Scan(&matches); errors.Is(err, pgx.ErrNoRows) {
		return false, ErrCountryNotFound
	} else if err != nil {
		return false, fmt.Errorf("erro ao validar país: %w", err)
	}
	return matches, nil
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
