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
			capital, population, area_km2, latitude, longitude, 
			is_landlocked, is_independent, is_un_member, driving_side, 
			government_type, flag_emoji, flag_svg, dominant_color, prominent_color,
			borders, languages, currencies, 
			timezones, tlds, calling_codes, memberships
		FROM countries 
		WHERE id = $1
	`

	var c models.Country

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.OfficialName, &c.Continent, &c.Region, &c.Subregion,
		&c.Capital, &c.Population, &c.AreaKm2, &c.Latitude, &c.Longitude,
		&c.IsLandlocked, &c.IsIndependent, &c.IsUNMember, &c.DrivingSide,
		&c.GovernmentType, &c.FlagEmoji, &c.FlagSVG, &c.DominantColor, &c.ProminentColor,
		&c.Borders, &c.Languages, &c.Currencies,
		&c.Timezones, &c.TLDs, &c.CallingCodes, &c.Memberships,
	)

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar o país %s: %w", id, err)
	}

	return &c, nil
}

func (r *CountryRepository) GetDB() *pgxpool.Pool {
	return r.db
}
