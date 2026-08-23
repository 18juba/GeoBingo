package repository

import (
	"testing"

	"GeoBingo/internal/models"
)

func TestCategoryConditionRejectsUnknownRule(t *testing.T) {
	_, _, err := categoryCondition(models.Category{RuleType: "raw_sql", RuleValue: "TRUE"}, 1)
	if err == nil {
		t.Fatal("unknown category rule was accepted")
	}
}

func TestCategoryConditionUsesParameterizedValue(t *testing.T) {
	condition, argument, err := categoryCondition(models.Category{
		RuleType: "continent", RuleValue: "Europe' OR TRUE --",
	}, 4)
	if err != nil {
		t.Fatalf("categoryCondition returned error: %v", err)
	}
	if condition != "continent = $4" {
		t.Fatalf("condition = %q", condition)
	}
	if argument != "Europe' OR TRUE --" {
		t.Fatalf("argument = %q", argument)
	}
}
