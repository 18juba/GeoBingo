package jobs

import (
	"GeoBingo/internal/models"
	"context"
	"errors"
	"fmt"
)

// ThemeJobs runs each theme even when another catalog cannot generate a board.
// Each DailyBoardJob retains its own retries, metrics and immutable snapshots.
type ThemeJobs struct{ Jobs []*DailyBoardJob }

func (j *ThemeJobs) Run(ctx context.Context) (*models.DailyBoard, error) {
	if j == nil || len(j.Jobs) == 0 {
		return nil, errors.New("nenhum tema configurado")
	}
	var errs []error
	for _, job := range j.Jobs {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if _, err := job.Run(ctx); err != nil {
			errs = append(errs, fmt.Errorf("tema %s: %w", job.gameMode, err))
		}
	}
	return nil, errors.Join(errs...)
}
func (j *ThemeJobs) Recover(ctx context.Context) error {
	if j == nil || len(j.Jobs) == 0 {
		return errors.New("nenhum tema configurado")
	}
	var errs []error
	for _, job := range j.Jobs {
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		if err := job.Recover(ctx); err != nil {
			errs = append(errs, fmt.Errorf("tema %s: %w", job.gameMode, err))
		}
	}
	return errors.Join(errs...)
}
