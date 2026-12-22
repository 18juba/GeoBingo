package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"GeoBingo/internal/models"
)

type DailyBoardJob struct {
	generator BoardGenerator
	gameMode  string
	location  *time.Location
	now       func() time.Time
	retry     RetryConfig
	logger    *slog.Logger
}

func NewDailyBoardJob(
	generator BoardGenerator,
	gameMode string,
	location *time.Location,
	retry RetryConfig,
	logger *slog.Logger,
) *DailyBoardJob {
	if location == nil {
		location = time.UTC
	}
	if logger == nil {
		logger = slog.Default()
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
	return j.RunForDate(ctx, tomorrow)
}

func (j *DailyBoardJob) RunForDate(ctx context.Context, date time.Time) (*models.DailyBoard, error) {
	if j == nil || j.generator == nil {
		return nil, errors.New("gerador de tabuleiros não configurado")
	}
	return NewBoardJob(j.generator, j.gameMode, date, j.retry, j.logger).Run(ctx)
}

func (j *DailyBoardJob) Recover(ctx context.Context) error {
	if j == nil || j.generator == nil {
		return errors.New("gerador de tabuleiros não configurado")
	}
	return j.RecoverForDate(ctx, j.currentDate())
}

func (j *DailyBoardJob) RecoverForDate(ctx context.Context, today time.Time) error {
	if j == nil || j.generator == nil {
		return errors.New("gerador de tabuleiros não configurado")
	}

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
		j.logger.Error("falha na recuperação do tabuleiro", "game_mode", j.gameMode, "board_date", date.Format("2006-01-02"), "error", err)
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
	}

	return firstErr
}

func (j *DailyBoardJob) ReconcileForDate(ctx context.Context, today time.Time) error {
	if j == nil || j.generator == nil {
		return errors.New("gerador de tabuleiros não configurado")
	}
	_, err := NewBoardJob(j.generator, j.gameMode, today, j.retry, j.logger).Run(ctx)
	if err != nil {
		j.logger.Error("falha na reconciliação do tabuleiro", "game_mode", j.gameMode, "board_date", today.Format("2006-01-02"), "error", err)
	}
	return err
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
