package catalog

import (
	"GeoBingo/internal/models"
	"strings"
	"testing"
)

func TestCategoryConditionCoversAllRuleTypes(t *testing.T) {
	cases := []struct {
		ruleType  string
		ruleValue string
		wantSQL   string
	}{
		{"continent", "Europe", "continent = $1"},
		{"subregion", "Caribbean", "subregion = $1"},
		{"government_contains", "monarch", "LOWER(COALESCE(government_type, '')) LIKE '%' || LOWER($1) || '%'"},
		{"language", "Portuguese", "$1 = ANY(languages)"},
		{"currency", "EUR", "$1 = ANY(currencies)"},
		{"membership", "un", "$1 = ANY(memberships)"},
		{"driving_side", "left", "driving_side = $1"},
		{"independent", "true", "is_independent = $1"},
		{"un_member", "false", "is_un_member = $1"},
		{"landlocked", "true", "is_landlocked = $1"},
		{"border_count_min", "3", "COALESCE(cardinality(borders), 0) >= $1"},
		{"border_count_max", "0", "COALESCE(cardinality(borders), 0) <= $1"},
		{"borders_country", "BRA", "$1 = ANY(borders)"},
		{"flag_feature", "star", "$1 = ANY(flag_features)"},
		{"timezone_count_min", "2", "COALESCE(cardinality(timezones), 0) >= $1"},
		{"population_min", "10000000", "population >= $1"},
		{"population_max", "500000", "population < $1"},
		{"area_min", "50000", "area_km2 >= $1"},
		{"area_max", "1000.5", "area_km2 < $1"},
		{"latitude_sign", "positive", "latitude >= $1"},
		{"latitude_sign", "negative", "latitude < $1"},
		{"longitude_sign", "positive", "longitude >= $1"},
		{"longitude_sign", "negative", "longitude < $1"},
	}

	for _, tc := range cases {
		sql, _, err := categoryCondition(models.Category{
			RuleType:  tc.ruleType,
			RuleValue: tc.ruleValue,
		}, 1)
		if err != nil {
			t.Fatalf("%s=%s retornou erro inesperado: %v", tc.ruleType, tc.ruleValue, err)
		}
		if sql != tc.wantSQL {
			t.Fatalf("%s=%s: esperava %q, recebeu %q", tc.ruleType, tc.ruleValue, tc.wantSQL, sql)
		}
	}

	if _, _, err := categoryCondition(models.Category{RuleType: "latitude_sign", RuleValue: "zero"}, 1); err == nil || !strings.Contains(err.Error(), "latitude_sign") {
		t.Fatalf("esperava erro específico para valor inválido de latitude_sign, recebeu %v", err)
	}
	if _, _, err := categoryCondition(models.Category{RuleType: "unknown_rule", RuleValue: "x"}, 1); err == nil {
		t.Fatal("esperava erro para rule_type desconhecido")
	}
}

func TestGeographyValidateCategory(t *testing.T) {
	domain := NewGeographyDomain(nil)
	base := models.Category{
		Slug:      "america-do-sul",
		Label:     "América do Sul",
		GroupKey:  "continent",
		RuleType:  "continent",
		RuleValue: "South America",
		GameMode:  "geography",
	}
	if err := domain.ValidateCategory(base); err != nil {
		t.Fatalf("categoria válida rejeitada: %v", err)
	}

	// 120 accented runes (>120 bytes in UTF-8) should be valid for VARCHAR(120).
	accented := base
	accented.Label = strings.Repeat("á", 120)
	if err := domain.ValidateCategory(accented); err != nil {
		t.Fatalf("label com 120 runas acentuadas deveria ser aceita: %v", err)
	}

	tooLong := base
	tooLong.Label = strings.Repeat("á", 121)
	if err := domain.ValidateCategory(tooLong); err == nil {
		t.Fatal("label com 121 runas deveria ser rejeitada")
	}

	invalids := []models.Category{
		{Slug: "Bad_Slug", Label: "x", GroupKey: "g", RuleType: "continent", RuleValue: "Asia", GameMode: "geography"},
		{Slug: "drive", Label: "x", GroupKey: "g", RuleType: "driving_side", RuleValue: "middle", GameMode: "geography"},
		{Slug: "area", Label: "x", GroupKey: "g", RuleType: "area_min", RuleValue: "NaN", GameMode: "geography"},
		{Slug: "area-neg", Label: "x", GroupKey: "g", RuleType: "area_max", RuleValue: "-10", GameMode: "geography"},
		{Slug: "borders", Label: "x", GroupKey: "g", RuleType: "border_count_min", RuleValue: "-1", GameMode: "geography"},
		{Slug: "wrong-mode", Label: "x", GroupKey: "g", RuleType: "continent", RuleValue: "Asia", GameMode: "football_brasileirao"},
	}
	for _, cat := range invalids {
		if err := domain.ValidateCategory(cat); err == nil {
			t.Fatalf("categoria inválida foi aceita: %+v", cat)
		}
	}
}
