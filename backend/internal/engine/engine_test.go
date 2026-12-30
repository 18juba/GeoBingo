package engine

import (
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func catalogFixture() *Catalog {
	c := &Catalog{Theme: "football", Candidates: map[int64][]string{}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "players"}, EntityIDs: []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9", "p10"}}
	for i := int64(1); i <= 6; i++ {
		c.Categories = append(c.Categories, models.Category{ID: i, GroupKey: string(rune('a' + i)), GameMode: "football", RuleType: "club", RuleValue: "example"})
		c.Candidates[i] = append([]string{}, c.EntityIDs...)
	}
	return c
}
func TestDistinctAssignmentFindsHallConflict(t *testing.T) {
	// Every cell has two candidates and the union has nine entities, but the
	// first three cells compete for only two entities.
	cells := [][]string{{"a", "b"}, {"a", "b"}, {"a", "b"}, {"c", "d"}, {"d", "e"}, {"e", "f"}, {"f", "g"}, {"g", "h"}, {"h", "i"}}
	if DistinctAssignment(cells) {
		t.Fatal("accepted an impossible assignment")
	}
	cells[2] = []string{"b", "c"}
	if !DistinctAssignment(cells) {
		t.Fatal("failed to reassign shared candidates")
	}
}
func TestGenerateIsThemeIndependentAndDeterministic(t *testing.T) {
	a, err := Generate(context.Background(), catalogFixture(), 12, "easy", 100)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(context.Background(), catalogFixture(), 12, "easy", 100)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) || a.Theme != "football" || len(a.Cells) != 9 {
		t.Fatal("generation is not deterministic and generic")
	}
	correct, err := Match(a, 0, 0, "p1")
	if err != nil || !correct {
		t.Fatal(correct, err)
	}
}
func TestSnapshotSurvivesCatalogMutation(t *testing.T) {
	c := catalogFixture()
	s, err := Generate(context.Background(), c, 12, "any", 100)
	if err != nil {
		t.Fatal(err)
	}
	version := s.DatasetVersion
	c.Categories[0].Label = "changed"
	c.Candidates[1] = []string{}
	c.EntityIDs[0] = "new"
	if err := c.Seal(); err != nil { // the mutation deliberately invalidates the catalog
		c.EntityIDs = append(c.EntityIDs, "p1")
		if err := c.Seal(); err != nil {
			t.Fatal(err)
		}
	}
	if c.Version == version {
		t.Fatal("dataset version did not change")
	}
	if correct, err := Match(s, 0, 0, "p1"); err != nil || !correct {
		t.Fatal("snapshot changed", err)
	}
}
func TestPublicBoardNeverExposesAcceptedAnswers(t *testing.T) {
	snapshot, err := Generate(context.Background(), catalogFixture(), 12, "any", 100)
	if err != nil {
		t.Fatal(err)
	}
	board := models.DailyBoard{Snapshot: snapshot, Modality: "daily"}
	board.ApplySnapshot()
	raw, err := json.Marshal(board)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"snapshot", "cells", "entity_ids", "rule_value", "rule_type"} {
		if _, ok := result[key]; ok {
			t.Fatalf("leaked %s", key)
		}
	}
	rows := result["rows"].([]any)
	if _, ok := rows[0].(map[string]any)["rule_value"]; ok {
		t.Fatal("leaked private category rule")
	}
}
func TestDifficultyCancellationAndScarcity(t *testing.T) {
	if _, err := Generate(context.Background(), catalogFixture(), 0, "unknown", 10); !errors.Is(err, ErrInvalidDifficulty) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Generate(ctx, catalogFixture(), 0, "any", 10); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	c := catalogFixture()
	for id := range c.Candidates {
		c.Candidates[id] = []string{"p1", "p2"}
	}
	if _, err := Generate(context.Background(), c, 0, "any", 10); err == nil {
		t.Fatal("accepted a board with only two distinct responses")
	}
	if _, err := Generate(context.Background(), catalogFixture(), 0, "hard", 10); err == nil {
		t.Fatal("ignored requested difficulty")
	}
}
func TestDifficultyFollowsTheHardestCell(t *testing.T) {
	wide := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	for _, tc := range []struct {
		hardest []string
		want    string
	}{
		{wide[:8], "easy"},
		{wide[:7], "medium"},
		{wide[:3], "medium"},
		{wide[:2], "hard"},
	} {
		cells := [][]string{wide, wide, wide, wide, tc.hardest, wide, wide, wide, wide}
		if got := Statistics(cells, nil).Difficulty; got != tc.want {
			t.Fatalf("hardest cell with %d answers: expected %s, got %s", len(tc.hardest), tc.want, got)
		}
	}
	// Two obscure territories do not make a cell easier.
	statistics := Statistics([][]string{{"a", "b", "c", "d"}}, []string{"c", "d"})
	if statistics.Minimum != 4 || statistics.MinimumFamiliar != 2 || statistics.Difficulty != "hard" {
		t.Fatalf("unfamiliar answers were counted: %+v", statistics)
	}
}
func TestGenerateNeverLeavesACellWithoutFamiliarAnswers(t *testing.T) {
	c := catalogFixture()
	c.Familiar = []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9"}
	// The only categories in the first group cross the others in unfamiliar answers only.
	c.EntityIDs = append(c.EntityIDs, "x1", "x2", "x3")
	for i := int64(2); i <= 6; i++ {
		c.Candidates[i] = append(c.Candidates[i], "x1", "x2", "x3")
	}
	c.Candidates[1] = []string{"x1", "x2", "x3"}
	if _, err := Generate(context.Background(), c, 0, "any", 100); !errors.Is(err, ErrNoValidBoard) {
		t.Fatalf("expected no valid board, got %v", err)
	}
	c.Categories = append(c.Categories, models.Category{ID: 7, GroupKey: "spare", GameMode: "football"})
	c.Candidates[7] = append([]string{}, c.Candidates[2]...)
	snapshot, err := Generate(context.Background(), c, 0, "any", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range append(snapshot.Rows, snapshot.Columns...) {
		if category.ID == 1 {
			t.Fatal("board uses a category without familiar answers")
		}
	}
}
func TestNormalization(t *testing.T) {
	for _, value := range []string{"123", "B1A", "éAA", "BR", "BRASIL"} {
		if _, err := NormalizeGeography(value); err == nil {
			t.Fatalf("accepted %q", value)
		}
	}
	if got, err := NormalizeGeography(" bra "); err != nil || got != "BRA" {
		t.Fatal(got, err)
	}
}
