package service

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
)

func (s *BoardService) SetDifficulty(value string) error {
	if err := engine.ValidateDifficulty(value); err != nil {
		return err
	}
	s.difficulty = value
	return nil
}
func (s *BoardService) normalizeAnswer(theme, id string) (string, error) {
	return s.repo.NormalizeAnswer(theme, id)
}
func (s *BoardService) matchAnswer(_ context.Context, board *models.DailyBoard, row, column int, id string) (bool, error) {
	return engine.Match(board.Snapshot, row, column, id)
}
