package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"GeoBingo/internal/models"
	"GeoBingo/internal/observability"
)

type DailyBoardJob struct {
	generator BoardGenerator
	gameMode  string
	location  *time.Location
	now       func() time.Time
	retry     RetryConfig
	logger    *slog.Logger
	observer  observability.JobObserver
	trigger   string
}

func NewDailyBoardJob(
	generator BoardGenerator,
	gameMode string,
	location *time.Location,
	retry RetryConfig,
	logger *slog.Logger,
) *DailyBoardJob {
	return NewDailyBoardJobWithObserver(generator, gameMode, location, retry, logger, nil, TriggerManual)
}

func NewDailyBoardJobWithObserver(
	generator BoardGenerator,
	gameMode string,
	location *time.Location,
	retry RetryConfig,
	logger *slog.Logger,
	observer observability.JobObserver,
	trigger string,
) *DailyBoardJob {
	if location == nil {
		location = time.UTC
	}
	if logger == nil {
		logger = slog.Default()
	}
	if trigger == "" {
		trigger = TriggerManual
	}
	return &DailyBoardJob{
		generator: generator,
		gameMode:  gameMode,
		location:  location,
		now:       time.Now,
		retry:     normalizeRetryConfig(retry),
		logger:    logger,
		observer:  observer,
		trigger:   trigger,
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
	return NewBoardJobWithObserver(j.generator, j.gameMode, date, j.retry, j.logger, j.observer, j.trigger).Run(ctx)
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
		_, err := NewBoardJobWithObserver(j.generator, j.gameMode, date, j.retry, j.logger, j.observer, TriggerStartupRecovery).Run(ctx)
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
	_, err := NewBoardJobWithObserver(j.generator, j.gameMode, today, j.retry, j.logger, j.observer, TriggerReconciliation).Run(ctx)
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
