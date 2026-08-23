package database

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"

	"github.com/jackc/pgx/v5"
)

type jsonCountry struct {
	ID             string   `json:"id"`
	Name           nameInfo `json:"name"`
	Geography      geoInfo  `json:"geography"`
	Capital        *capInfo `json:"capital"`
	Population     int64    `json:"population"`
	Languages      []lang   `json:"languages"`
	Currencies     []curr   `json:"currencies"`
	GovernmentType string   `json:"government_type"`
	Flag           flagInfo `json:"flag"`
}

type nameInfo struct {
	Common   string `json:"common"`
	Official string `json:"official"`
}

type geoInfo struct {
	Continent  string   `json:"continent"`
	Region     string   `json:"region"`
	Subregion  string   `json:"subregion"`
	Landlocked bool     `json:"landlocked"`
	Borders    []string `json:"borders"`
	Area       struct {
		Km2 float64 `json:"km2"`
	} `json:"area"`
}

type capInfo struct {
	Name string `json:"name"`
}

type lang struct {
	Name string `json:"name"`
}

type curr struct {
	Code string `json:"code"`
}

type flagInfo struct {
	Emoji string `json:"emoji"`
}

func RunSeeder(ctx context.Context, repo *repository.CountryRepository, filePath string) error {
	log.Println("Iniciando processo de Seeding...")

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

	batch := &pgx.Batch{}

	query := `
		INSERT INTO countries (
			id, name, official_name, continent, region, subregion, 
			capital, population, area_km2, is_landlocked, 
			government_type, flag_emoji, borders, languages, currencies
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		)
		ON CONFLICT (id) DO NOTHING;
	`

	for _, rc := range rawCountries {
		if len(rc.ID) != 3 {
			continue
		}

		c := mapJsonToModel(rc)

		batch.Queue(query,
			c.ID, c.Name, c.OfficialName, c.Continent, c.Region, c.Subregion,
			c.Capital, c.Population, c.AreaKm2, c.IsLandlocked,
			c.GovernmentType, c.FlagEmoji, c.Borders, c.Languages, c.Currencies,
		)
	}

	br := repo.GetDB().SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < batch.Len(); i++ {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("erro ao executar inserção no batch (index %d): %w", i, err)
		}
	}

	log.Printf("Seeding concluído! %d países inseridos/verificados com sucesso.\n", batch.Len())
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

	borders := rc.Geography.Borders
	if borders == nil {
		borders = []string{}
	}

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
		GovernmentType: rc.GovernmentType,
		FlagEmoji:      rc.Flag.Emoji,
		Borders:        borders,
		Languages:      langs,
		Currencies:     currs,
	}
}
