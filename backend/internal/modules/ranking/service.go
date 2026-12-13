// Package ranking provides the public read model of published daily results.
package ranking

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"time"
)

type Repository interface {
	Leaderboard(context.Context, string, time.Time) (*models.Leaderboard, error)
}
type Themes interface{ ValidateTheme(string) error }
type DailyBoards interface {
	GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error)
}
type Service struct {
	repo   Repository
	themes Themes
	boards DailyBoards
	clock  game.Clock
}

func NewService(repo Repository, themes Themes, boards DailyBoards, clock game.Clock) *Service {
	return &Service{repo: repo, themes: themes, boards: boards, clock: clock}
}
func (s *Service) TodayLeaderboard(ctx context.Context, theme string) (*models.Leaderboard, error) {
	return s.Leaderboard(ctx, theme, s.clock.Today())
}
func (s *Service) Leaderboard(ctx context.Context, theme string, date time.Time) (*models.Leaderboard, error) {
	theme, err := game.ParseTheme(theme)
	if err != nil {
		return nil, err
	}
	if err := s.themes.ValidateTheme(theme); err != nil {
		return nil, err
	}
	if _, err := s.boards.GetDailyBoardByDate(ctx, theme, date); err != nil {
		return nil, err
	}
	return s.repo.Leaderboard(ctx, theme, date)
}
