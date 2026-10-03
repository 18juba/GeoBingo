package service

import (
	"GeoBingo/internal/engine"
)

func (s *BoardService) SetDifficulty(value string) error {
	if err := engine.ValidateDifficulty(value); err != nil {
		return err
	}
	s.difficulty = value
	return nil
}
