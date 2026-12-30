package importer

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestBuildCountryFactsFromRealCatalog(t *testing.T) {
	raw, err := os.ReadFile("../../../../countries.json")
	if err != nil {
		t.Fatalf("failed to read countries.json: %v", err)
	}
	var countries []factCountry
	if err := json.Unmarshal(raw, &countries); err != nil {
		t.Fatalf("failed to parse countries.json: %v", err)
	}
	facts := BuildCountryFacts(countries)
	if len(facts) < 3000 {
		t.Fatalf("expected thousands of facts across 250 countries x 3 locales, got %d", len(facts))
	}

	byCountryLocale := map[string][]derivedFact{}
	for _, fact := range facts {
		if fact.Locale != "pt-BR" && fact.Locale != "en-US" && fact.Locale != "es-ES" {
			t.Fatalf("unexpected locale: %s", fact.Locale)
		}
		if len([]rune(fact.FactText)) == 0 || len([]rune(fact.FactText)) > 500 {
			t.Fatalf("fact length out of range for %s/%s: %q", fact.EntityID, fact.Locale, fact.FactText)
		}
		if strings.Contains(fact.FactText, "%!") {
			t.Fatalf("broken fmt verb in fact: %q", fact.FactText)
		}
		key := fact.EntityID + "|" + fact.Locale
		byCountryLocale[key] = append(byCountryLocale[key], fact)
	}

	for _, id := range []string{"BRA", "JPN", "SGP", "FRA", "VAT", "ENG", "SCO", "WAL", "NIR", "XAB", "XNC", "XSL", "XSO"} {
		for _, locale := range supportedFactLocales {
			list := byCountryLocale[id+"|"+locale]
			if len(list) < 6 {
				t.Fatalf("expected >= 6 facts for %s (%s), got %d", id, locale, len(list))
			}
		}
	}

	// Verify Brazil border fact uses localized neighbor count and driving side is right.
	var foundBraBorder, foundSgpCapital bool
	for _, f := range byCountryLocale["BRA|pt-BR"] {
		if f.FactKey == "borders" && strings.Contains(f.FactText, "10 países") {
			foundBraBorder = true
		}
	}
	for _, f := range byCountryLocale["SGP|pt-BR"] {
		if f.FactKey == "capital" && strings.Contains(f.FactText, "mesmo nome") {
			foundSgpCapital = true
		}
	}
	if !foundBraBorder {
		t.Fatal("expected BRA pt-BR borders fact to mention 10 countries")
	}
	if !foundSgpCapital {
		t.Fatal("expected SGP pt-BR capital fact to mention same name")
	}
}
