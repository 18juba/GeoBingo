package jobs

import (
	"context"
	"errors"
	"log"
	"time"

	"GeoBingo/internal/models"
)

type DailyBoardJob struct {
	generator BoardGenerator
	gameMode  string
	location  *time.Location
	now       func() time.Time
	retry     RetryConfig
	logger    *log.Logger
}

func NewDailyBoardJob(
	generator BoardGenerator,
	gameMode string,
	location *time.Location,
	retry RetryConfig,
	logger *log.Logger,
) *DailyBoardJob {
	if location == nil {
		location = time.UTC
	}
	if logger == nil {
		logger = log.Default()
	}
	return &DailyBoardJob{
		generator: generator,
		gameMode:  gameMode,
		location:  location,
		now:       time.Now,
		retry:     normalizeRetryConfig(retry),
		logger:    logger,
	}
}

func (j *DailyBoardJob) Run(ctx context.Context) (*models.DailyBoard, error) {
	if j == nil || j.generator == nil {
		return nil, errors.New("gerador de tabuleiros não configurado")
	}

	tomorrow := j.currentDate().AddDate(0, 0, 1)
	return NewBoardJob(j.generator, j.gameMode, tomorrow, j.retry, j.logger).Run(ctx)
}

func (j *DailyBoardJob) Recover(ctx context.Context) error {
	if j == nil || j.generator == nil {
		return errors.New("gerador de tabuleiros não configurado")
	}

	today := j.currentDate()
	dates := []time.Time{today, today.AddDate(0, 0, 1)}
	var firstErr error

	for _, date := range dates {
		_, err := NewBoardJob(j.generator, j.gameMode, date, j.retry, j.logger).Run(ctx)
		if err == nil {
			continue
		}

		if firstErr == nil {
			firstErr = err
		}
		j.logger.Printf("falha na recuperação do tabuleiro %s: %v", date.Format("2006-01-02"), err)
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
	}

	return firstErr
}

func (j *DailyBoardJob) currentDate() time.Time {
	now := time.Now()
	if j != nil && j.now != nil {
		now = j.now()
	}
	location := time.UTC
	if j != nil && j.location != nil {
		location = j.location
	}
	year, month, day := now.In(location).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
