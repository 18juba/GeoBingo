package repository

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"math"
	"strings"
	"time"
)

type GeographyDomain struct{ db *pgxpool.Pool }

func NewGeographyDomain(db *pgxpool.Pool) *GeographyDomain { return &GeographyDomain{db} }
func (*GeographyDomain) Normalize(value string) (string, error) {
	return engine.NormalizeGeography(value)
}
func (*GeographyDomain) ValidateCategory(c models.Category) error {
	if c.GameMode != "geography" {
		return engine.ErrUnsupportedTheme
	}
	if strings.TrimSpace(c.Slug) == "" || len(c.Slug) > 80 || strings.TrimSpace(c.Label) == "" || len(c.Label) > 120 || strings.TrimSpace(c.GroupKey) == "" || len(c.GroupKey) > 40 || len(c.RuleValue) > 100 {
		return errors.New("slug, label, group_key e valor da regra inválidos")
	}
	for _, r := range c.Slug {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return errors.New("slug deve conter letras minúsculas, números ou hífen")
		}
	}
	_, value, err := categoryCondition(c, 1)
	if err != nil {
		return err
	}
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || ((c.RuleType == "area_min" || c.RuleType == "area_max") && v < 0) {
			return errors.New("valor numérico inválido")
		}
	case int:
		if v < 0 {
			return errors.New("valor deve ser não negativo")
		}
	case int64:
		if v < 0 {
			return errors.New("valor deve ser não negativo")
		}
	case string:
		if strings.TrimSpace(v) == "" {
			return errors.New("valor da regra vazio")
		}
	}
	if c.RuleType == "driving_side" && c.RuleValue != "left" && c.RuleValue != "right" {
		return errors.New("driving_side deve ser left ou right")
	}
	return nil
}
func (d *GeographyDomain) Load(ctx context.Context) (*engine.Catalog, error) {
	// A single MVCC snapshot covers category rules and all candidate queries.
	tx, err := d.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id,slug,label,group_key,rule_type,rule_value,game_mode FROM categories WHERE game_mode='geography' AND is_active ORDER BY id`)
	if err != nil {
		return nil, err
	}
	categories, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Category])
	if err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT id FROM countries ORDER BY id`)
	if err != nil {
		return nil, err
	}
	entities, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	catalog := &engine.Catalog{Theme: "geography", Categories: categories, EntityIDs: entities, Candidates: map[int64][]string{}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "countries_and_territories"}}
	for _, category := range categories {
		if err := d.ValidateCategory(category); err != nil {
			return nil, fmt.Errorf("categoria %s: %w", category.Slug, err)
		}
		condition, arg, err := categoryCondition(category, 1)
		if err != nil {
			return nil, err
		}
		rows, err = tx.Query(ctx, `SELECT id FROM countries WHERE (`+condition+`) ORDER BY id`, arg)
		if err != nil {
			return nil, err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		catalog.Candidates[category.ID] = ids
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if err := catalog.Seal(); err != nil {
		return nil, err
	}
	return catalog, nil
}
func (r *GameRepository) RegisterDomain(name string, d engine.Domain) error {
	return r.domains.Register(name, d)
}
func (r *GameRepository) LoadCatalog(ctx context.Context, theme string) (*engine.Catalog, error) {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return nil, err
	}
	catalog, err := d.Load(ctx)
	if err != nil {
		return nil, err
	}
	if catalog == nil || catalog.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	if err := catalog.Seal(); err != nil {
		return nil, err
	}
	return catalog, nil
}
func (r *GameRepository) NormalizeAnswer(theme, id string) (string, error) {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return "", err
	}
	return d.Normalize(id)
}
func (r *GameRepository) SaveSnapshotBoard(ctx context.Context, theme string, date time.Time, snapshot *models.BoardSnapshot) (*models.DailyBoard, error) {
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

func (r *GeographyDomain) CandidateCountryIDs(ctx context.Context, first, second models.Category) ([]string, error) {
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

func (r *GeographyDomain) CountryMatches(ctx context.Context, countryID string, first, second models.Category) (bool, error) {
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
		return false, engine.ErrUnknownEntity
	} else if err != nil {
		return false, fmt.Errorf("erro ao validar país: %w", err)
	}
	return matches, nil
}
