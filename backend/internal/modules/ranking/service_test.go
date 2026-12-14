package ranking

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"testing"
	"time"
)

type stubClock struct{ today time.Time }

func (s stubClock) Today() time.Time { return s.today }

type stubThemes struct{ err error }

func (s stubThemes) ValidateTheme(string) error { return s.err }

type stubBoards struct {
	err error
}

func (s stubBoards) GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &models.DailyBoard{ID: 1}, nil
}

type stubRepo struct {
	gotTheme string
	gotDate  time.Time
	board    *models.Leaderboard
}

func (s *stubRepo) Leaderboard(_ context.Context, theme string, date time.Time) (*models.Leaderboard, error) {
	s.gotTheme = theme
	s.gotDate = date
	return s.board, nil
}

func TestRankingServiceValidationAndTodayLeaderboard(t *testing.T) {
	today := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	repo := &stubRepo{board: &models.Leaderboard{Theme: "geography", Total: 1}}
	svc := NewService(repo, stubThemes{}, stubBoards{}, stubClock{today: today})

	lb, err := svc.TodayLeaderboard(context.Background(), " GEOGRAPHY ")
	if err != nil || lb.Total != 1 || repo.gotTheme != "geography" || !repo.gotDate.Equal(today) {
		t.Fatalf("resultado inesperado: lb=%+v err=%v theme=%q date=%v", lb, err, repo.gotTheme, repo.gotDate)
	}

	if _, err := svc.TodayLeaderboard(context.Background(), "bad/theme"); !errors.Is(err, game.ErrInvalidTheme) {
		t.Fatalf("esperava ErrInvalidTheme, recebeu %v", err)
	}

	unregistered := NewService(repo, stubThemes{err: engine.ErrUnsupportedTheme}, stubBoards{}, stubClock{today: today})
	if _, err := unregistered.TodayLeaderboard(context.Background(), "other"); !errors.Is(err, engine.ErrUnsupportedTheme) {
		t.Fatalf("esperava ErrUnsupportedTheme, recebeu %v", err)
	}

	missingBoardErr := errors.New("board not found")
	noBoard := NewService(repo, stubThemes{}, stubBoards{err: missingBoardErr}, stubClock{today: today})
	if _, err := noBoard.TodayLeaderboard(context.Background(), "geography"); !errors.Is(err, missingBoardErr) {
		t.Fatalf("esperava erro de tabuleiro ausente, recebeu %v", err)
	}
}
