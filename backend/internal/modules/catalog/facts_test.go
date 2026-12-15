package catalog

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateFactDefinitions(t *testing.T) {
	items, err := ValidateFactDefinitions("geography", []FactDefinition{
		{
			EntityID:    " bra ",
			Locale:      "pt-BR",
			FactKey:     "curated-1",
			Category:    "geography",
			FactText:    "  O Brasil abriga a maior parte da Amazônia.  ",
			SpoilerTags: []string{"continent:South America", "continent:South America", " borders "},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if items[0].EntityID != "BRA" || items[0].Status != "draft" {
		t.Fatalf("unexpected normalized item: %+v", items[0])
	}
	if len(items[0].SpoilerTags) != 2 || items[0].SpoilerTags[0] != "borders" {
		t.Fatalf("unexpected spoiler tags: %+v", items[0].SpoilerTags)
	}

	cases := []struct {
		name string
		item FactDefinition
	}{
		{"invalid locale", FactDefinition{EntityID: "BRA", Locale: "fr-FR", FactKey: "k", Category: "c", FactText: "ok"}},
		{"empty text", FactDefinition{EntityID: "BRA", Locale: "pt-BR", FactKey: "k", Category: "c", FactText: "   "}},
		{"too long text", FactDefinition{EntityID: "BRA", Locale: "pt-BR", FactKey: "k", Category: "c", FactText: strings.Repeat("a", 501)}},
		{"invalid status", FactDefinition{EntityID: "BRA", Locale: "pt-BR", FactKey: "k", Category: "c", FactText: "ok", Status: "published"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ValidateFactDefinitions("geography", []FactDefinition{tc.item}); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
	if _, err := ValidateFactDefinitions("geography", []FactDefinition{
		{EntityID: "BRA", Locale: "pt-BR", FactKey: "dup", Category: "c", FactText: "um"},
		{EntityID: "bra", Locale: "pt-BR", FactKey: "dup", Category: "c", FactText: "dois"},
	}); err == nil {
		t.Fatal("expected duplicate fact error")
	}
}

func TestGeographyCuratedFactsFile(t *testing.T) {
	factsPath := filepath.Join("..", "..", "..", "data", "facts", "geography.curated.json")
	file, err := os.Open(factsPath)
	if err != nil {
		t.Fatalf("failed to open curated facts file %s: %v", factsPath, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(io.LimitReader(file, maxFactFileBytes))
	decoder.DisallowUnknownFields()
	var items []FactDefinition
	if err := decoder.Decode(&items); err != nil {
		t.Fatalf("failed to decode curated facts JSON: %v", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("expected single JSON array in curated facts file")
	}

	validated, err := ValidateFactDefinitions("geography", items)
	if err != nil {
		t.Fatalf("curated facts failed validation: %v", err)
	}

	countriesPath := filepath.Join("..", "..", "..", "countries.json")
	rawCountries, err := os.ReadFile(countriesPath)
	if err != nil {
		t.Fatalf("failed to read countries.json: %v", err)
	}
	var countries []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rawCountries, &countries); err != nil {
		t.Fatalf("failed to parse countries.json: %v", err)
	}
	known := make(map[string]bool, len(countries))
	for _, c := range countries {
		if len(c.ID) == 3 {
			known[c.ID] = true
		}
	}

	byEntityLocale := make(map[string]map[string]int)
	for _, item := range validated {
		if !known[item.EntityID] {
			t.Errorf("curated fact %s/%s references unknown ISO-3 country %q", item.EntityID, item.FactKey, item.EntityID)
		}
		if byEntityLocale[item.EntityID] == nil {
			byEntityLocale[item.EntityID] = make(map[string]int)
		}
		byEntityLocale[item.EntityID][item.Locale]++
	}
	for entityID := range known {
		counts := byEntityLocale[entityID]
		if counts == nil {
			t.Errorf("missing curated facts for ISO-3 country %s", entityID)
			continue
		}
		base := counts["pt-BR"]
		for _, locale := range supportedFactLocales {
			if counts[locale] == 0 || counts[locale] != base {
				t.Errorf("locale parity mismatch for %s: %v", entityID, counts)
				break
			}
		}
	}
}
