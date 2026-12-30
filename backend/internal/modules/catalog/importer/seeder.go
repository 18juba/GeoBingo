package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"

	"GeoBingo/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jackc/pgx/v5"
)

type jsonCountry struct {
	ID             string          `json:"id"`
	Name           nameInfo        `json:"name"`
	Geography      geoInfo         `json:"geography"`
	Capital        *capInfo        `json:"capital"`
	Population     int64           `json:"population"`
	Languages      []langInfo      `json:"languages"`
	Currencies     []currInfo      `json:"currencies"`
	GovernmentType string          `json:"government_type"`
	Classification classInfo       `json:"classification"`
	Flag           flagInfo        `json:"flag"`
	Cars           carsInfo        `json:"cars"`
	Timezones      []string        `json:"timezones"`
	TLDs           []string        `json:"tlds"`
	CallingCodes   []string        `json:"calling_codes"`
	Memberships    map[string]bool `json:"memberships"`
}

type nameInfo struct {
	Common   string `json:"common"`
	Official string `json:"official"`
}

type geoInfo struct {
	Continent   string    `json:"continent"`
	Region      string    `json:"region"`
	Subregion   string    `json:"subregion"`
	Landlocked  bool      `json:"landlocked"`
	Borders     []string  `json:"borders"`
	Area        areaInfo  `json:"area"`
	Coordinates coordInfo `json:"coordinates"`
}

type areaInfo struct {
	Km2 float64 `json:"km2"`
}

type coordInfo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type capInfo struct {
	Name string `json:"name"`
}

type langInfo struct {
	Name string `json:"name"`
}

type currInfo struct {
	Code string `json:"code"`
}

type flagInfo struct {
	Emoji          string   `json:"emoji"`
	SVG            string   `json:"svg"`
	PNG            string   `json:"png"`
	DominantColor  string   `json:"dominant_color"`
	ProminentColor string   `json:"prominent_color"`
	Features       []string `json:"features"`
}

type classInfo struct {
	IsSovereign bool `json:"is_sovereign"`
	UNMember    bool `json:"un_member"`
}

type carsInfo struct {
	DrivingSide string `json:"driving_side"`
}

func isISO3Code(id string) bool {
	if len(id) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		if id[i] < 'A' || id[i] > 'Z' {
			return false
		}
	}
	return true
}

func nonNilSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func RunSeeder(ctx context.Context, pool *pgxpool.Pool, filePath string) error {
	fmt.Println("Iniciando processo de Seeding...")

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("erro ao abrir arquivo json: %w", err)
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("erro ao ler arquivo json: %w", err)
	}

	var rawCountries []jsonCountry
	if err := json.Unmarshal(bytes, &rawCountries); err != nil {
		return fmt.Errorf("erro no parse do json: %w", err)
	}

	// Upsert mutable facts atomically while preserving existing image_url overrides (including intentional NULLs).
	query := `
		INSERT INTO countries (
			id, name, official_name, continent, region, subregion,
			capital, population, area_km2, is_landlocked, is_independent,
			is_un_member, driving_side, government_type, flag_emoji,
			flag_svg, dominant_color, prominent_color,
			borders, languages, currencies, timezones, tlds,
			calling_codes, memberships, latitude, longitude, image_url,
			flag_features
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29
		)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			official_name = EXCLUDED.official_name,
			continent = EXCLUDED.continent,
			region = EXCLUDED.region,
			subregion = EXCLUDED.subregion,
			capital = EXCLUDED.capital,
			population = EXCLUDED.population,
			area_km2 = EXCLUDED.area_km2,
			is_landlocked = EXCLUDED.is_landlocked,
			is_independent = EXCLUDED.is_independent,
			is_un_member = EXCLUDED.is_un_member,
			driving_side = EXCLUDED.driving_side,
			government_type = EXCLUDED.government_type,
			flag_emoji = EXCLUDED.flag_emoji,
			flag_svg = EXCLUDED.flag_svg,
			dominant_color = EXCLUDED.dominant_color,
			prominent_color = EXCLUDED.prominent_color,
			borders = EXCLUDED.borders,
			languages = EXCLUDED.languages,
			currencies = EXCLUDED.currencies,
			timezones = EXCLUDED.timezones,
			tlds = EXCLUDED.tlds,
			calling_codes = EXCLUDED.calling_codes,
			memberships = EXCLUDED.memberships,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			flag_features = EXCLUDED.flag_features;
	`

	batch := &pgx.Batch{}
	for _, rc := range rawCountries {
		if !isISO3Code(rc.ID) {
			continue
		}

		c := mapJsonToModel(rc)

		batch.Queue(query,
			c.ID, c.Name, c.OfficialName, c.Continent, c.Region, c.Subregion,
			c.Capital, c.Population, c.AreaKm2, c.IsLandlocked, c.IsIndependent,
			c.IsUNMember, c.DrivingSide, c.GovernmentType, c.FlagEmoji,
			c.FlagSVG, c.DominantColor, c.ProminentColor,
			c.Borders, c.Languages, c.Currencies, c.Timezones, c.TLDs,
			c.CallingCodes, c.Memberships, c.Latitude, c.Longitude,
			countryFlagImageURL(rc.Flag.PNG, rc.Flag.SVG), c.FlagFeatures,
		)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação de seed: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('geobingo:seed:countries'))`); err != nil {
		return fmt.Errorf("erro ao adquirir lock de seed de países: %w", err)
	}

	br := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return fmt.Errorf("erro na inserção do batch %d: %w", i, err)
		}
	}
	if err := br.Close(); err != nil {
		return fmt.Errorf("erro ao finalizar batch de países: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("erro ao confirmar transação de países: %w", err)
	}

	fmt.Printf("Seeding concluído com sucesso! %d países processados.\n", batch.Len())
	return nil
}

func mapJsonToModel(rc jsonCountry) models.Country {
	capital := ""
	if rc.Capital != nil {
		capital = rc.Capital.Name
	}

	langs := make([]string, len(rc.Languages))
	for i, l := range rc.Languages {
		langs[i] = l.Name
	}

	currs := make([]string, len(rc.Currencies))
	for i, c := range rc.Currencies {
		currs[i] = c.Code
	}

	activeMemberships := make([]string, 0, len(rc.Memberships))
	for org, isActive := range rc.Memberships {
		if isActive {
			activeMemberships = append(activeMemberships, org)
		}
	}
	sort.Strings(activeMemberships)

	return models.Country{
		ID:             rc.ID,
		Name:           rc.Name.Common,
		OfficialName:   rc.Name.Official,
		Continent:      rc.Geography.Continent,
		Region:         rc.Geography.Region,
		Subregion:      rc.Geography.Subregion,
		Capital:        capital,
		Population:     rc.Population,
		AreaKm2:        rc.Geography.Area.Km2,
		IsLandlocked:   rc.Geography.Landlocked,
		IsIndependent:  rc.Classification.IsSovereign,
		IsUNMember:     rc.Classification.UNMember,
		DrivingSide:    rc.Cars.DrivingSide,
		GovernmentType: rc.GovernmentType,
		FlagEmoji:      rc.Flag.Emoji,
		FlagSVG:        rc.Flag.SVG,
		DominantColor:  rc.Flag.DominantColor,
		ProminentColor: rc.Flag.ProminentColor,
		FlagFeatures:   nonNilSlice(rc.Flag.Features),
		Borders:        nonNilSlice(rc.Geography.Borders),
		Languages:      langs,
		Currencies:     currs,
		Timezones:      nonNilSlice(rc.Timezones),
		TLDs:           nonNilSlice(rc.TLDs),
		CallingCodes:   nonNilSlice(rc.CallingCodes),
		Memberships:    activeMemberships,
		Latitude:       rc.Geography.Coordinates.Latitude,
		Longitude:      rc.Geography.Coordinates.Longitude,
	}
}
