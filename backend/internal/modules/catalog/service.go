// Package catalog owns theme adapters, entity lists and category administration.
package catalog

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db      *pgxpool.Pool
	domains *Registry
}

func NewService(db *pgxpool.Pool) *Service {
	r := &Service{db: db, domains: NewRegistry()}
	_ = r.RegisterDomain("geography", NewGeographyDomain(db))
	_ = r.RegisterDomain(ThemeBrasileirao, NewFootballDomain(db))
	_ = r.RegisterDomain(ThemeConmebol, NewConmebolDomain(db))
	return r
}

func (r *Service) ValidateTheme(theme string) error {
	_, err := r.domains.Domain(theme)
	return err
}

func (r *Service) GetActiveCategories(ctx context.Context, gameMode string) ([]models.Category, error) {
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

func (r *Service) RegisterDomain(name string, d Domain) error {
	return r.domains.Register(name, d)
}
func (r *Service) LoadCatalog(ctx context.Context, theme string) (*engine.Catalog, error) {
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
func (r *Service) NormalizeAnswer(theme, id string) (string, error) {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return "", err
	}
	return d.Normalize(id)
}
