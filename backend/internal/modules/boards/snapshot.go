package boards

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
)

func (s *Service) SetDifficulty(value string) error {
	if err := engine.ValidateDifficulty(value); err != nil {
		return err
	}
	s.difficulty = value
	return nil
}
func (s *Service) normalizeAnswer(theme, id string) (string, error) {
	return s.catalog.NormalizeAnswer(theme, id)
}
func (s *Service) matchAnswer(_ context.Context, board *models.DailyBoard, row, column int, id string) (bool, error) {
	return engine.Match(board.Snapshot, row, column, id)
}
