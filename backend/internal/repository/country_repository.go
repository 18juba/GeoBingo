package repository

import (
	"context"
	"fmt"

	"GeoBingo/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CountryRepository struct {
	db *pgxpool.Pool
}

func NewCountryRepository(db *pgxpool.Pool) *CountryRepository {
	return &CountryRepository{
		db: db,
	}
}

func (r *CountryRepository) GetCountryByID(ctx context.Context, id string) (*models.Country, error) {
	query := `
		SELECT id, name, continent
		FROM countries 
		WHERE id = $1
	`

	var c models.Country

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Continent,
	)

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar o país %s: %w", id, err)
	}

	return &c, nil
}
