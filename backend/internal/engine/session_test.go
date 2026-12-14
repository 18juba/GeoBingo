package engine

import (
	"context"
	"errors"
	"testing"

	"GeoBingo/internal/game"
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
	if !session.Finished || len(session.CellResults) != 9 {
		t.Fatalf("expected finished session with 9 results: %+v", session)
	}
}

func TestApplySubmissionClosesSessionOnWinAndLoss(t *testing.T) {
	catalog := catalogFixture()
	snapshot, err := Generate(context.Background(), catalog, 1, "any", 100)
	if err != nil {
		t.Fatal(err)
	}
	// Make cell 0 reject EntityIDs[0] so submitting EntityIDs[0..8] loses on cell 0.
	snapshot.Cells[0] = []string{snapshot.EntityIDs[1], snapshot.EntityIDs[2]}
	matrix := [][]string{
		{snapshot.EntityIDs[0], snapshot.EntityIDs[1], snapshot.EntityIDs[2]},
		{snapshot.EntityIDs[3], snapshot.EntityIDs[4], snapshot.EntityIDs[5]},
		{snapshot.EntityIDs[6], snapshot.EntityIDs[7], snapshot.EntityIDs[8]},
	}
	lost := &models.Session{Snapshot: snapshot, Matrix: [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}}}
	result, err := ApplySubmission(lost, matrix)
	if err != nil {
		t.Fatal(err)
	}
	if result.Won || !lost.Finished || lost.Won || lost.Attempts != 9 {
		t.Fatalf("expected definitive loss closure: %+v %+v", result, lost)
	}
	if len(result.CellResults) != 9 || result.CellResults[0] || !result.CellResults[1] {
		t.Fatalf("unexpected cell results: %#v", result.CellResults)
	}
	// Re-submitting or guessing after a loss must be blocked.
	if _, err := ApplySubmission(lost, matrix); !errors.Is(err, ErrSessionFinished) {
		t.Fatalf("expected ErrSessionFinished, got %v", err)
	}
	guessResult, changed, err := ApplyGuess(lost, models.Guess{Row: 0, Column: 0}, snapshot.EntityIDs[1])
	if err != nil || changed || guessResult.Reason != "finished" {
		t.Fatalf("expected finished no-op after loss, got %+v %v %v", guessResult, changed, err)
	}

	// Duplicate and invalid shape rejections.
	fresh := &models.Session{Snapshot: snapshot, Matrix: [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}}}
	dup := [][]string{
		{snapshot.EntityIDs[0], snapshot.EntityIDs[0], snapshot.EntityIDs[2]},
		{snapshot.EntityIDs[3], snapshot.EntityIDs[4], snapshot.EntityIDs[5]},
		{snapshot.EntityIDs[6], snapshot.EntityIDs[7], snapshot.EntityIDs[8]},
	}
	if _, err := ApplySubmission(fresh, dup); !errors.Is(err, ErrDuplicateAnswer) {
		t.Fatalf("expected ErrDuplicateAnswer, got %v", err)
	}
	if _, err := ApplySubmission(fresh, [][]string{{"AAA"}}); !errors.Is(err, game.ErrInvalidMatrix) {
		t.Fatalf("expected ErrInvalidMatrix, got %v", err)
	}
	// Winning submission.
	snapshot.Cells[0] = append([]string{}, snapshot.EntityIDs...)
	winResult, err := ApplySubmission(fresh, matrix)
	if err != nil || !winResult.Won || !fresh.Won || !fresh.Finished || fresh.Attempts != 9 {
		t.Fatalf("expected winning submission: %+v %+v %v", winResult, fresh, err)
	}
}
