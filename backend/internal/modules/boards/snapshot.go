package boards

import (
	"GeoBingo/internal/engine"
)

func (s *Service) SetDifficulty(value string) error {
	if err := engine.ValidateDifficulty(value); err != nil {
		return err
	}
	s.difficulty = value
	return nil
}
