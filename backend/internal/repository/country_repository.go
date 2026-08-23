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
		SELECT 
			id, name, official_name, continent, region, subregion, 
			capital, population, area_km2, is_landlocked, 
			government_type, flag_emoji, borders, languages, currencies
		FROM countries 
		WHERE id = $1
	`

	var c models.Country

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.OfficialName, &c.Continent, &c.Region, &c.Subregion,
		&c.Capital, &c.Population, &c.AreaKm2, &c.IsLandlocked,
		&c.GovernmentType, &c.FlagEmoji, &c.Borders, &c.Languages, &c.Currencies,
	)

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar o país %s: %w", id, err)
	}

	return &c, nil
}

func (r *CountryRepository) GetDB() *pgxpool.Pool {
	return r.db
}
