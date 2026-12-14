package jobs

import (
	"GeoBingo/internal/models"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ThemeJobs runs each theme even when another catalog cannot generate a board.
// Each DailyBoardJob retains its own retries, metrics and immutable snapshots.
type ThemeJobs struct{ Jobs []*DailyBoardJob }

func (j *ThemeJobs) targetDate() time.Time {
	for _, job := range j.Jobs {
		if job != nil {
			return job.currentDate()
		}
	}
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func (j *ThemeJobs) Run(ctx context.Context) (*models.DailyBoard, error) {
	if j == nil || len(j.Jobs) == 0 {
		return nil, errors.New("nenhum tema configurado")
	}
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// Pin tomorrow once so retries crossing midnight never skip today's board for other themes.
	tomorrow := j.targetDate().AddDate(0, 0, 1)
	errs := make([]error, len(j.Jobs))
	var wg sync.WaitGroup
	for idx, job := range j.Jobs {
		if job == nil {
			continue
		}
		wg.Add(1)
		go func(i int, item *DailyBoardJob) {
			defer wg.Done()
			if _, err := item.RunForDate(ctx, tomorrow); err != nil {
				errs[i] = fmt.Errorf("tema %s: %w", item.gameMode, err)
			}
		}(idx, job)
	}
	wg.Wait()
	return nil, errors.Join(errs...)
}

func (j *ThemeJobs) Recover(ctx context.Context) error {
	if j == nil || len(j.Jobs) == 0 {
		return errors.New("nenhum tema configurado")
	}
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	today := j.targetDate()
	errs := make([]error, len(j.Jobs))
	var wg sync.WaitGroup
	for idx, job := range j.Jobs {
		if job == nil {
			continue
		}
		wg.Add(1)
		go func(i int, item *DailyBoardJob) {
			defer wg.Done()
			if err := item.RecoverForDate(ctx, today); err != nil {
				errs[i] = fmt.Errorf("tema %s: %w", item.gameMode, err)
			}
		}(idx, job)
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (j *ThemeJobs) Reconcile(ctx context.Context) error {
	if j == nil || len(j.Jobs) == 0 {
		return errors.New("nenhum tema configurado")
	}
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	today := j.targetDate()
	errs := make([]error, len(j.Jobs))
	var wg sync.WaitGroup
	for idx, job := range j.Jobs {
		if job == nil {
			continue
		}
		wg.Add(1)
		go func(i int, item *DailyBoardJob) {
			defer wg.Done()
			if err := item.ReconcileForDate(ctx, today); err != nil {
				errs[i] = fmt.Errorf("tema %s: %w", item.gameMode, err)
			}
		}(idx, job)
	}
	wg.Wait()
	return errors.Join(errs...)
}
