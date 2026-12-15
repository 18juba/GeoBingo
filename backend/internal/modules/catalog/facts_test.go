package catalog

import (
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
