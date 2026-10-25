package repository

import (
	"GeoBingo/internal/models"
	"testing"
)

func TestFootballNormalizationAndCategories(t *testing.T) {
	d := NewFootballDomain(nil)
	for _, value := range []string{" FLAMENGO-RJ ", "flamengo-rj"} {
		id, err := d.Normalize(value)
		if err != nil || id != "flamengo-rj" {
			t.Fatal(id, err)
		}
	}
	for _, value := range []string{"", "São Paulo", "a/b", "a--b", "-club"} {
		if _, err := d.Normalize(value); err == nil {
			t.Fatal("accepted invalid ID", value)
		}
	}
	c := models.Category{GameMode: "football_brasileirao", Slug: "defeated-flamengo-rj", Label: "Venceu Flamengo", GroupKey: "opponent:flamengo-rj", RuleType: "defeated_club", RuleValue: "flamengo-rj"}
	if err := d.ValidateCategory(c); err != nil {
		t.Fatal(err)
	}
	bad := c
	bad.GroupKey = "clubs"
	if d.ValidateCategory(bad) == nil {
		t.Fatal("shared group accepted")
	}
	bad = c
	bad.RuleType = "anything"
	if d.ValidateCategory(bad) == nil {
		t.Fatal("unknown rule accepted")
	}
	bad = c
	bad.RuleValue = "FLAMENGO-RJ"
	if d.ValidateCategory(bad) == nil {
		t.Fatal("noncanonical opponent accepted")
	}
}
