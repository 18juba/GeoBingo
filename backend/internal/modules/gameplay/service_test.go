package gameplay

import (
	"context"
	"testing"

	"GeoBingo/internal/models"
)

type fakeSessionRepo struct {
	guessResult  *models.SessionGuessResult
	submitResult *models.SessionSubmitResult
}

func (f *fakeSessionRepo) CreateSession(context.Context, string, string, *int64, *models.BoardSnapshot) (*models.Session, error) {
	return nil, nil
}
func (f *fakeSessionRepo) GetSession(context.Context, string) (*models.Session, error) {
	return nil, nil
}
func (f *fakeSessionRepo) SessionGuess(context.Context, string, models.Guess) (*models.SessionGuessResult, error) {
	return f.guessResult, nil
}
func (f *fakeSessionRepo) SessionSubmit(context.Context, string, [][]string) (*models.SessionSubmitResult, error) {
	return f.submitResult, nil
}
func (f *fakeSessionRepo) GetSessionResult(context.Context, string) (*models.GameResult, error) {
	return nil, nil
}
func (f *fakeSessionRepo) PublishResult(context.Context, string, string) (*models.GameResult, error) {
	return nil, nil
}
func (f *fakeSessionRepo) PruneSessions(context.Context) (int64, error) { return 0, nil }

type recordingMetrics struct {
	guesses     [][2]string
	validations [][2]string
}

func (r *recordingMetrics) ObserveGuess(gameMode, result string) {
	r.guesses = append(r.guesses, [2]string{gameMode, result})
}

func (r *recordingMetrics) ObserveValidation(gameMode, result string) {
	r.validations = append(r.validations, [2]string{gameMode, result})
}

func TestServiceRecordsGuessAndValidationMetrics(t *testing.T) {
	metrics := &recordingMetrics{}
	repo := &fakeSessionRepo{
		guessResult: &models.SessionGuessResult{
			Correct: true,
			Session: &models.Session{Theme: "geography"},
		},
		submitResult: &models.SessionSubmitResult{
			Won:     true,
			Session: &models.Session{Theme: "football_brasileirao"},
		},
	}
	svc := NewServiceWithMetrics(repo, nil, nil, nil, metrics)

	if _, err := svc.Guess(context.Background(), "s1", models.Guess{Row: 0, Column: 0, AnswerID: "BRA"}); err != nil {
		t.Fatal(err)
	}
	repo.guessResult = &models.SessionGuessResult{
		Correct: false,
		Reason:  "duplicate",
		Session: &models.Session{Theme: "geography"},
	}
	if _, err := svc.Guess(context.Background(), "s1", models.Guess{Row: 0, Column: 1, AnswerID: "BRA"}); err != nil {
		t.Fatal(err)
	}

	submission := models.BoardSubmission{Matrix: [][]string{{"a", "b", "c"}, {"d", "e", "f"}, {"g", "h", "i"}}}
	if _, err := svc.Submit(context.Background(), "s2", submission); err != nil {
		t.Fatal(err)
	}
	repo.submitResult = &models.SessionSubmitResult{
		Won:     false,
		Session: &models.Session{Theme: "football_conmebol"},
	}
	if _, err := svc.Submit(context.Background(), "s3", submission); err != nil {
		t.Fatal(err)
	}

	wantGuesses := [][2]string{{"geography", "correct"}, {"geography", "duplicate"}}
	if len(metrics.guesses) != len(wantGuesses) || metrics.guesses[0] != wantGuesses[0] || metrics.guesses[1] != wantGuesses[1] {
		t.Fatalf("métricas de palpite inesperadas: %+v", metrics.guesses)
	}
	wantValidations := [][2]string{{"football_brasileirao", "won"}, {"football_conmebol", "lost"}}
	if len(metrics.validations) != len(wantValidations) || metrics.validations[0] != wantValidations[0] || metrics.validations[1] != wantValidations[1] {
		t.Fatalf("métricas de validação inesperadas: %+v", metrics.validations)
	}
}
