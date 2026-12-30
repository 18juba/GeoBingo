package integration_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"GeoBingo/internal/models"
	catalogmodule "GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/catalog/importer"
)

func TestEntityImagesMigrationSeedAndHTTP(t *testing.T) {
	pool := testPool(t)
	for _, n := range []int{4, 5, 6, 7, 8, 9, 10} {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO countries(id,name,continent,flag_svg) VALUES
 ('BRA','Brazil','South America','https://flags.restcountries.com/v5/svg/br.svg'),
 ('NPL','Nepal','Asia','https://flagcdn.com/np.svg'),
 ('XXX','Unknown','Asia','https://example.org/custom.svg')`); err != nil {
		t.Fatal(err)
	}
	applyMigrationsFrom(t, pool, 11)
	repo := newTestModules(pool)
	router := testHTTPServer(repo, nil, nil).Handler
	entities := func(theme string) map[string]models.Entity {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("GET", "/themes/"+theme+"/entities", nil))
		if response.Code != 200 {
			t.Fatal(response.Code, response.Body.String())
		}
		var result struct {
			Theme    string          `json:"theme"`
			Entities []models.Entity `json:"entities"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.Theme != theme {
			t.Fatal(result, err)
		}
		// Explicit null is part of the common contract, not an omitted field.
		var raw struct {
			Entities []map[string]json.RawMessage `json:"entities"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		for _, item := range raw.Entities {
			if _, ok := item["image_url"]; !ok {
				t.Fatal("missing image_url")
			}
		}
		byID := map[string]models.Entity{}
		for _, entity := range result.Entities {
			byID[entity.ID] = entity
		}
		return byID
	}
	assertImage := func(item models.Entity, want string) {
		t.Helper()
		if item.ImageURL == nil || *item.ImageURL != want {
			t.Fatal(item, want)
		}
	}
	geo := entities("geography")
	assertImage(geo["BRA"], "https://flags.restcountries.com/v5/w160/br.png")
	assertImage(geo["NPL"], "https://flags.restcountries.com/v5/w160/np.png")
	if geo["XXX"].ImageURL != nil {
		t.Fatal("unknown source received an invented URL")
	}
	if _, err := pool.Exec(ctx, `UPDATE countries SET image_url='https://my-cdn.example/brazil.png', population=1 WHERE id='BRA'; UPDATE countries SET image_url=NULL WHERE id='NPL'`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := importer.RunSeeder(ctx, pool, "../../countries.json"); err != nil {
			t.Fatal(err)
		}
	}
	geo = entities("geography")
	assertImage(geo["BRA"], "https://my-cdn.example/brazil.png")
	assertImage(geo["ARG"], "https://flags.restcountries.com/v5/w160/ar.png")
	if geo["NPL"].ImageURL != nil {
		t.Fatal("seed replaced an intentionally empty image")
	}
	var braPop int64
	if err := pool.QueryRow(ctx, `SELECT population FROM countries WHERE id='BRA'`).Scan(&braPop); err != nil || braPop <= 1 {
		t.Fatalf("seed deveria atualizar fatos de país existente (population=%d, err=%v)", braPop, err)
	}
	hash := strings.Repeat("a", 64)
	if _, err := pool.Exec(ctx, `INSERT INTO brasileirao_imports(content_sha256,metadata) VALUES($1,'{}');`, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO brasileirao_clubs(id,name,aliases,import_sha256) VALUES('flamengo-rj','Flamengo',ARRAY['Flamengo'],$1)`, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO conmebol_imports(content_sha256,metadata) VALUES($1,'{}')`, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO conmebol_clubs(id,name,country,aliases,import_sha256) VALUES('flamengo-rj','Flamengo','BRA',ARRAY['Flamengo'],$1)`, hash); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []string{catalogmodule.ThemeBrasileirao, catalogmodule.ThemeConmebol} {
		if entities(theme)["flamengo-rj"].ImageURL != nil {
			t.Fatal("club image should start null", theme)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE brasileirao_clubs SET image_url='/images/clubs/flamengo.png'; UPDATE conmebol_clubs SET image_url='https://my-cdn.example/flamengo.svg'`); err != nil {
		t.Fatal(err)
	}
	assertImage(entities(catalogmodule.ThemeBrasileirao)["flamengo-rj"], "/images/clubs/flamengo.png")
	assertImage(entities(catalogmodule.ThemeConmebol)["flamengo-rj"], "https://my-cdn.example/flamengo.svg")
	down, err := os.ReadFile("../../db/migrations/000011_entity_images.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatal(err)
	}
	var columns int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema=current_schema() AND column_name='image_url' AND table_name IN ('countries','brasileirao_clubs','conmebol_clubs')`).Scan(&columns); err != nil || columns != 0 {
		t.Fatal(columns, err)
	}
}
