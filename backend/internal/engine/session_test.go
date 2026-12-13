package engine

import (
	"context"
	"testing"

	"GeoBingo/internal/models"
)

func TestApplyGuessProgressAndNoOps(t *testing.T) {
	// All cells accept the catalog entities, allowing a complete distinct solution.
	catalog := catalogFixture()
	snapshot, err := Generate(context.Background(), catalog, 1, "any", 100)
	if err != nil {
		t.Fatal(err)
	}
	session := &models.Session{Snapshot: snapshot, Matrix: [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}}}
	answer := snapshot.Cells[0][0]
	guess := models.Guess{Row: 0, Column: 0}
	result, changed, err := ApplyGuess(session, guess, answer)
	if err != nil || !changed || !result.Correct || session.Attempts != 1 {
		t.Fatal(result, changed, err)
	}
	result, changed, err = ApplyGuess(session, guess, answer)
	if err != nil || changed || result.Reason != "occupied" || session.Attempts != 1 {
		t.Fatal(result, changed, err)
	}
	result, changed, err = ApplyGuess(session, models.Guess{Row: 0, Column: 1}, answer)
	if err != nil || !changed || result.Reason != "repeated" || session.Attempts != 2 {
		t.Fatal(result, changed, err)
	}
	session.Won = true
	result, changed, err = ApplyGuess(session, guess, answer)
	if err != nil || changed || result.Reason != "finished" || session.Attempts != 2 {
		t.Fatal(result, changed, err)
	}
}

func TestApplyGuessCompletesNineDistinctAnswers(t *testing.T) {
	catalog := catalogFixture()
	snapshot, err := Generate(context.Background(), catalog, 1, "any", 100)
	if err != nil {
		t.Fatal(err)
	}
	session := &models.Session{Snapshot: snapshot, Matrix: [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}}}
	for i := 0; i < 9; i++ {
		result, changed, err := ApplyGuess(session, models.Guess{Row: i / 3, Column: i % 3}, snapshot.EntityIDs[i])
		if err != nil || !changed || !result.Correct {
			t.Fatal(result, changed, err)
		}
		if session.Won != (i == 8) {
			t.Fatalf("unexpected win after %d answers", i+1)
		}
	}
	if session.Attempts != 9 {
		t.Fatal(session.Attempts)
	}
}
