package repository

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"github.com/jackc/pgx/v5"
)

// Entity listing is optional for future domains with a different input method.
type entityDomain interface {
	Entities(context.Context) ([]models.Entity, error)
}

func (r *GameRepository) ListEntities(ctx context.Context, theme string) ([]models.Entity, error) {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return nil, err
	}
	source, ok := d.(entityDomain)
	if !ok {
		return nil, engine.ErrUnsupportedTheme
	}
	return source.Entities(ctx)
}
func (d *GeographyDomain) Entities(ctx context.Context) ([]models.Entity, error) {
	rows, err := d.db.Query(ctx, `SELECT id,name,ARRAY[id,name,COALESCE(official_name,name)],image_url FROM countries ORDER BY name,id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Entity])
}
func (d *FootballDomain) Entities(ctx context.Context) ([]models.Entity, error) {
	query := `SELECT id,name,aliases,image_url FROM ` + d.clubsTable + ` ORDER BY name,id`
	if d.theme == ThemeConmebol {
		query = `SELECT id,name || ' (' || country || ')' AS name,aliases,image_url FROM conmebol_clubs ORDER BY name,id`
	}
	rows, err := d.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Entity])
}
