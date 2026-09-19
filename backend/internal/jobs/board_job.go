package jobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"GeoBingo/internal/models"
	"GeoBingo/internal/service"
)

const (
	defaultAttemptTimeout = 2 * time.Minute
	defaultAttempts       = 3
)

type BoardGenerator interface {
	GeneratePastBoard(context.Context, string, time.Time) (*models.DailyBoard, error)
	EnsureBoardForDate(context.Context, string, time.Time) (*models.DailyBoard, error)
}

type RetryConfig struct {
	Attempts       int
	Delays         []time.Duration
	AttemptTimeout time.Duration
	Sleep          func(context.Context, time.Duration) error
	Retryable      func(error) bool
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		Attempts:       defaultAttempts,
		Delays:         []time.Duration{0, 30 * time.Second, 2 * time.Minute},
		AttemptTimeout: defaultAttemptTimeout,
		Sleep:          sleepWithContext,
		Retryable:      defaultRetryable,
	}
}

func NoRetryConfig() RetryConfig {
	return RetryConfig{
		Attempts:       1,
		Delays:         []time.Duration{0},
		AttemptTimeout: defaultAttemptTimeout,
		Sleep:          sleepWithContext,
		Retryable:      defaultRetryable,
	}
}

type BoardJob struct {
	generator BoardGenerator
	gameMode  string
	date      time.Time
	retry     RetryConfig
	logger    *log.Logger
}

func NewBoardJob(generator BoardGenerator, gameMode string, date time.Time, retry RetryConfig, logger *log.Logger) *BoardJob {
	if logger == nil {
		logger = log.Default()
	}
	return &BoardJob{
		generator: generator,
		gameMode:  gameMode,
		date:      date,
		retry:     normalizeRetryConfig(retry),
		logger:    logger,
	}
}

func (j *BoardJob) Run(ctx context.Context) (*models.DailyBoard, error) {
	if j == nil || j.generator == nil {
		return nil, errors.New("gerador de tabuleiros não configurado")
	}
	return runWithRetry(ctx, j.retry, j.logger, j.description("garantir"), func(attemptContext context.Context) (*models.DailyBoard, error) {
		return j.generator.EnsureBoardForDate(attemptContext, j.gameMode, j.date)
	})
}

func (j *BoardJob) RunPast(ctx context.Context) (*models.DailyBoard, error) {
	if j == nil || j.generator == nil {
		return nil, errors.New("gerador de tabuleiros não configurado")
	}
	return runWithRetry(ctx, j.retry, j.logger, j.description("gerar data passada"), func(attemptContext context.Context) (*models.DailyBoard, error) {
		return j.generator.GeneratePastBoard(attemptContext, j.gameMode, j.date)
	})
}

func (j *BoardJob) description(operation string) string {
	return fmt.Sprintf("job de tabuleiro (%s, modo %q, data %s)", operation, j.gameMode, j.date.Format("2006-01-02"))
}

func normalizeRetryConfig(config RetryConfig) RetryConfig {
	if config.Attempts <= 0 {
		config.Attempts = defaultAttempts
	}
	if config.AttemptTimeout <= 0 {
		config.AttemptTimeout = defaultAttemptTimeout
	}
	if len(config.Delays) == 0 {
		config.Delays = DefaultRetryConfig().Delays
	}
	if config.Sleep == nil {
		config.Sleep = sleepWithContext
	}
	if config.Retryable == nil {
		config.Retryable = func(error) bool { return true }
	}
	return config
}

func defaultRetryable(err error) bool {
	return !errors.Is(err, service.ErrInvalidDate) &&
		!errors.Is(err, service.ErrInvalidGameMode) &&
		!errors.Is(err, service.ErrBoardDateMustBeInThePast)
}

func runWithRetry(
	ctx context.Context,
	config RetryConfig,
	logger *log.Logger,
	description string,
	operation func(context.Context) (*models.DailyBoard, error),
) (*models.DailyBoard, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	config = normalizeRetryConfig(config)
	if logger == nil {
		logger = log.Default()
	}

	var lastErr error
	for attempt := 0; attempt < config.Attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if attempt > 0 {
			if err := config.Sleep(ctx, retryDelay(config.Delays, attempt)); err != nil {
				return nil, err
			}
		}

		attemptContext, cancel := context.WithTimeout(ctx, config.AttemptTimeout)
		board, err := operation(attemptContext)
		cancel()
		if err == nil {
			return board, nil
		}

		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !config.Retryable(err) {
			return nil, err
		}
		if attempt < config.Attempts-1 {
			logger.Printf("%s falhou na tentativa %d/%d: %v; tentando novamente", description, attempt+1, config.Attempts, err)
		}
	}

	return nil, fmt.Errorf("%s falhou após %d tentativas: %w", description, config.Attempts, lastErr)
}

func retryDelay(delays []time.Duration, attempt int) time.Duration {
	if len(delays) == 0 {
		return 0
	}
	if attempt >= len(delays) {
		return delays[len(delays)-1]
	}
	return delays[attempt]
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
