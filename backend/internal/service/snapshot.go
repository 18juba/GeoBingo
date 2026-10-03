package service

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"context"
	"errors"
	"time"
)

type catalogRepository interface {
	LoadCatalog(context.Context, string) (*engine.Catalog, error)
	SaveSnapshotBoard(context.Context, string, time.Time, *models.BoardSnapshot) (*models.DailyBoard, error)
	NormalizeAnswer(string, string) (string, error)
}

func (s *BoardService) SetDifficulty(value string) error {
	if err := engine.ValidateDifficulty(value); err != nil {
		return err
	}
	s.difficulty = value
	return nil
}
func (s *BoardService) normalizeAnswer(theme, id string) (string, error) {
	if r, ok := s.repo.(catalogRepository); ok {
		return r.NormalizeAnswer(theme, id)
	}
	result, err := engine.NormalizeGeography(id)
	if err != nil {
		return "", ErrInvalidCountry
	}
	return result, nil
}
func (s *BoardService) matchAnswer(ctx context.Context, b *models.DailyBoard, row, column int, id string) (bool, error) {
	if b.Snapshot != nil {
		correct, err := engine.Match(b.Snapshot, row, column, id)
		if errors.Is(err, engine.ErrUnknownEntity) && b.Theme == "geography" {
			return false, repository.ErrCountryNotFound
		}
		return correct, err
	}
	return s.repo.CountryMatches(ctx, id, b.RowCategories[row], b.ColumnCategories[column])
}
