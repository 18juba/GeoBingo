package gameplay

import (
	"GeoBingo/internal/models"
	"context"
)

func (s *Service) GetResult(ctx context.Context, id string) (*models.GameResult, error) {
	return s.repo.GetSessionResult(ctx, id)
}
func (s *Service) PublishResult(ctx context.Context, id string, request models.PublishResultRequest) (*models.GameResult, error) {
	return s.repo.PublishResult(ctx, id, request.PlayerName)
}
