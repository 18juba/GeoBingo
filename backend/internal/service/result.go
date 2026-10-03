package service

import (
	"GeoBingo/internal/models"
	"context"
)

func (s *SessionService) GetResult(ctx context.Context, id string) (*models.GameResult, error) {
	return s.repo.GetSessionResult(ctx, id)
}
func (s *SessionService) PublishResult(ctx context.Context, id string, request models.PublishResultRequest) (*models.GameResult, error) {
	return s.repo.PublishResult(ctx, id, request.PlayerName)
}
func (s *SessionService) TodayLeaderboard(ctx context.Context, theme string) (*models.Leaderboard, error) {
	theme, err := parseTheme(theme)
	if err != nil {
		return nil, err
	}
	return s.repo.Leaderboard(ctx, theme, s.boards.currentDate())
}
