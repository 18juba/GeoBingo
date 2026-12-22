package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/boards"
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
	logger    *slog.Logger
}

func NewBoardJob(generator BoardGenerator, gameMode string, date time.Time, retry RetryConfig, logger *slog.Logger) *BoardJob {
	if logger == nil {
		logger = slog.Default()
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
	return j.run(ctx, "garantir", func(attemptContext context.Context) (*models.DailyBoard, error) {
		return j.generator.EnsureBoardForDate(attemptContext, j.gameMode, j.date)
	})
}

func (j *BoardJob) RunPast(ctx context.Context) (*models.DailyBoard, error) {
	if j == nil || j.generator == nil {
		return nil, errors.New("gerador de tabuleiros não configurado")
	}
	return j.run(ctx, "gerar data passada", func(attemptContext context.Context) (*models.DailyBoard, error) {
		return j.generator.GeneratePastBoard(attemptContext, j.gameMode, j.date)
	})
}

func (j *BoardJob) run(ctx context.Context, operation string, action func(context.Context) (*models.DailyBoard, error)) (*models.DailyBoard, error) {
	board, err, attempts := runWithRetry(ctx, j.retry, j.logger, j.description(operation), func(attempt int) {
		j.logger.Debug("tentativa de geração iniciada", "job", "board_generation", "game_mode", j.gameMode, "board_date", j.date.Format("2006-01-02"), "attempt", attempt)
	}, action)

	if err != nil {
		j.logger.Error("job de geração de tabuleiro falhou", "job", "board_generation", "game_mode", j.gameMode, "board_date", j.date.Format("2006-01-02"), "attempts", attempts, "error", err)
	}
	return board, err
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
	return !errors.Is(err, engine.ErrNoValidBoard) && !errors.Is(err, engine.ErrInsufficientCategories) && !errors.Is(err, engine.ErrInvalidDifficulty) && !errors.Is(err, engine.ErrUnsupportedTheme) && !errors.Is(err, boards.ErrInvalidDate) &&
		!errors.Is(err, boards.ErrInvalidTheme) &&
		!errors.Is(err, boards.ErrBoardDateMustBeInThePast)
}

func runWithRetry(
	ctx context.Context,
	config RetryConfig,
	logger *slog.Logger,
	description string,
	onAttempt func(int),
	operation func(context.Context) (*models.DailyBoard, error),
) (*models.DailyBoard, error, int) {
	if ctx == nil {
		ctx = context.Background()
	}
	config = normalizeRetryConfig(config)
	if logger == nil {
		logger = slog.Default()
	}

	var lastErr error
	attempts := 0
	for attempt := 0; attempt < config.Attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err, attempts
		}
		if attempt > 0 {
			if err := config.Sleep(ctx, retryDelay(config.Delays, attempt)); err != nil {
				return nil, err, attempts
			}
		}

		attempts++
		if onAttempt != nil {
			onAttempt(attempts)
		}
		attemptContext, cancel := context.WithTimeout(ctx, config.AttemptTimeout)
		board, err := operation(attemptContext)
		cancel()
		if err == nil {
			return board, nil, attempts
		}

		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err(), attempts
		}
		if !config.Retryable(err) {
			return nil, err, attempts
		}
		if attempt < config.Attempts-1 {
			logger.Warn("tentativa de job falhou; tentando novamente", "description", description, "attempt", attempts, "attempts", config.Attempts, "error", err)
		}
	}

	return nil, fmt.Errorf("%s falhou após %d tentativas: %w", description, config.Attempts, lastErr), attempts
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
