package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"GeoBingo/internal/cache"
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/observability"
	"GeoBingo/internal/repository"

	"github.com/redis/go-redis/v9"
)

const (
	defaultGenerationAttempts = 1000
	redisFailureCooldown      = 5 * time.Second
)

var (
	ErrInvalidDate              = errors.New("data deve estar no formato AAAA-MM-DD")
	ErrInvalidCell              = errors.New("linha e coluna devem estar entre 0 e 2")
	ErrInvalidMatrix            = errors.New("a matriz enviada deve ser exatamente 3x3")
	ErrInvalidTheme             = errors.New("tema inválido")
	ErrBoardDateMustBeInThePast = errors.New("a data do tabuleiro deve ser estritamente anterior a hoje")
)

type InvalidBoardAnswerError struct {
	Row      int
	Column   int
	AnswerID string
}

func (e *InvalidBoardAnswerError) Error() string {
	return fmt.Sprintf("resposta %q não encontrada", e.AnswerID)
}

func (e *InvalidBoardAnswerError) Unwrap() error {
	return engine.ErrUnknownEntity
}

type boardRepository interface {
	LoadCatalog(context.Context, string) (*engine.Catalog, error)
	SaveSnapshotBoard(context.Context, string, time.Time, *models.BoardSnapshot) (*models.DailyBoard, error)
	NormalizeAnswer(string, string) (string, error)
	GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error)
	GetBoardDates(context.Context, string) ([]time.Time, error)
}
type BoardService struct {
	repo                  boardRepository
	redis                 *redis.Client
	location              *time.Location
	difficulty            string
	now                   func() time.Time
	metrics               *observability.Metrics
	redisUnavailableUntil atomic.Int64
}

func NewBoardService(repo boardRepository, redisClient *redis.Client, location *time.Location) *BoardService {
	return NewBoardServiceWithMetrics(repo, redisClient, location, nil)
}
func NewBoardServiceWithMetrics(repo boardRepository, redisClient *redis.Client, location *time.Location, metrics *observability.Metrics) *BoardService {
	if location == nil {
		location = time.UTC
	}
	return &BoardService{repo: repo, redis: redisClient, location: location, metrics: metrics}
}
func normalizeTheme(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func parseTheme(value string) (string, error) {
	mode := normalizeTheme(value)
	if mode == "" {
		return "", ErrInvalidTheme
	}
	for _, character := range mode {
		if (character < 'a' || character > 'z') &&
			(character < '0' || character > '9') &&
			character != '-' && character != '_' {
			return "", ErrInvalidTheme
		}
	}
	return mode, nil
}

func (s *BoardService) GenerateNextBoard(ctx context.Context, gameMode string) (*models.DailyBoard, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	tomorrow := s.currentDate().AddDate(0, 0, 1)
	return s.generateDailyBoard(ctx, mode, tomorrow)
}

func (s *BoardService) GeneratePastBoard(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	date = dateOnly(date)
	if !date.Before(s.currentDate()) {
		return nil, ErrBoardDateMustBeInThePast
	}
	return s.generateDailyBoard(ctx, mode, date)
}

func (s *BoardService) EnsureBoardForDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return nil, err
	}
	return s.generateDailyBoard(ctx, mode, dateOnly(date))
}

func (s *BoardService) GetTodayBoard(ctx context.Context, gameMode string) (*models.DailyBoard, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	today := s.currentDate()
	return s.getBoardByDate(ctx, mode, today)
}

func (s *BoardService) generateDailyBoard(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	date = dateOnly(date)
	if existing, err := s.repo.GetDailyBoardByDate(ctx, mode, date); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrBoardNotFound) {
		return nil, err
	}

	catalog, err := s.repo.LoadCatalog(ctx, mode)
	if err != nil {
		return nil, err
	}
	snapshot, err := engine.Generate(ctx, catalog, date.UnixNano(), s.difficulty, defaultGenerationAttempts)
	if err != nil {
		return nil, err
	}
	board, err := s.repo.SaveSnapshotBoard(ctx, mode, date, snapshot)
	if err != nil {
		return nil, err
	}
	s.cacheBoard(ctx, mode, board, 48*time.Hour)
	s.invalidateBoardDatesCache(ctx, mode)
	return board, nil
}
func (s *BoardService) GetBoardByDate(ctx context.Context, gameMode, dateString string) (*models.DailyBoard, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return nil, err
	}
	date, err := parseDate(dateString)
	if err != nil {
		return nil, err
	}
	return s.getBoardByDate(ctx, mode, date)
}

func (s *BoardService) getBoardByDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	key := boardCacheKey(gameMode, date)
	if s.cacheEnabled("get") {
		cacheContext, cancel := cacheOperationContext(ctx)
		value, err := s.redis.Get(cacheContext, key).Bytes()
		cancel()
		if err == nil {
			var board models.DailyBoard
			if json.Unmarshal(value, &board) == nil {
				s.observeCache("get", "hit")
				board.Theme = gameMode
				return &board, nil
			}
			s.observeCache("get", "error")
		} else if errors.Is(err, redis.Nil) {
			s.observeCache("get", "miss")
		} else {
			s.markRedisUnavailable(ctx, "get")
		}
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, gameMode, date)
	if err != nil {
		return nil, err
	}
	s.cacheBoard(ctx, gameMode, board, 24*time.Hour)
	return board, nil
}

func (s *BoardService) GetAvailableBoardDates(ctx context.Context, gameMode string) (models.AvailableBoardDates, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return models.AvailableBoardDates{}, err
	}

	key := boardDatesCacheKey(mode)
	if s.cacheEnabled("get_dates") {
		cacheContext, cancel := cacheOperationContext(ctx)
		value, err := s.redis.Get(cacheContext, key).Bytes()
		cancel()
		if err == nil {
			var dates []string
			if json.Unmarshal(value, &dates) == nil {
				s.observeCache("get_dates", "hit")
				return models.AvailableBoardDates{Theme: mode, Dates: dates}, nil
			}
			s.observeCache("get_dates", "error")
		} else if errors.Is(err, redis.Nil) {
			s.observeCache("get_dates", "miss")
		} else {
			s.markRedisUnavailable(ctx, "get_dates")
		}
	}

	boardDates, err := s.repo.GetBoardDates(ctx, mode)
	if err != nil {
		return models.AvailableBoardDates{}, err
	}

	dates := make([]string, 0, len(boardDates))
	for _, boardDate := range boardDates {
		dates = append(dates, dateOnly(boardDate).Format("2006-01-02"))
	}

	s.cacheBoardDates(ctx, mode, dates, 24*time.Hour)
	return models.AvailableBoardDates{Theme: mode, Dates: dates}, nil
}

func (s *BoardService) CheckGuess(ctx context.Context, gameMode, dateString string, guess models.Guess) (models.GuessResult, error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return models.GuessResult{}, err
	}
	date, err := parseDate(dateString)
	if err != nil {
		return models.GuessResult{}, err
	}
	guess.AnswerID, err = s.normalizeAnswer(mode, guess.AnswerID)
	if err != nil {
		return models.GuessResult{}, err
	}
	if guess.Row < 0 || guess.Row >= models.BoardSize || guess.Column < 0 || guess.Column >= models.BoardSize {
		return models.GuessResult{}, ErrInvalidCell
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, mode, date)
	if err != nil {
		return models.GuessResult{}, err
	}
	correct, err := s.matchAnswer(ctx, board, guess.Row, guess.Column, guess.AnswerID)
	if err != nil {
		s.observeGuess(mode, "error")
		return models.GuessResult{}, err
	}
	if correct {
		s.observeGuess(mode, "correct")
	} else {
		s.observeGuess(mode, "incorrect")
	}
	return models.GuessResult{Correct: correct}, nil
}

func (s *BoardService) cacheBoard(ctx context.Context, mode string, board *models.DailyBoard, ttl time.Duration) {
	if !s.cacheEnabled("set") {
		return
	}
	value, err := json.Marshal(board)
	if err != nil {
		s.observeCache("set", "error")
		return
	}
	cacheContext, cancel := cacheOperationContext(ctx)
	err = s.redis.Set(cacheContext, boardCacheKey(mode, board.PlayDate), value, ttl).Err()
	cancel()
	if err != nil {
		s.markRedisUnavailable(ctx, "set")
		return
	}
	s.observeCache("set", "success")
}

func (s *BoardService) cacheBoardDates(ctx context.Context, mode string, dates []string, ttl time.Duration) {
	if !s.cacheEnabled("set_dates") {
		return
	}
	value, err := json.Marshal(dates)
	if err != nil {
		s.observeCache("set_dates", "error")
		return
	}
	cacheContext, cancel := cacheOperationContext(ctx)
	err = s.redis.Set(cacheContext, boardDatesCacheKey(mode), value, ttl).Err()
	cancel()
	if err != nil {
		s.markRedisUnavailable(ctx, "set_dates")
		return
	}
	s.observeCache("set_dates", "success")
}

func (s *BoardService) invalidateBoardDatesCache(ctx context.Context, mode string) {
	if !s.cacheEnabled("delete_dates") {
		return
	}
	cacheContext, cancel := cacheOperationContext(ctx)
	err := s.redis.Del(cacheContext, boardDatesCacheKey(mode)).Err()
	cancel()
	if err != nil {
		s.markRedisUnavailable(ctx, "delete_dates")
		return
	}
	s.observeCache("delete_dates", "success")
}

func (s *BoardService) cacheEnabled(operation string) bool {
	if s == nil || s.redis == nil {
		s.observeCache(operation, "disabled")
		return false
	}
	if time.Now().UnixNano() < s.redisUnavailableUntil.Load() {
		s.observeCache(operation, "circuit_open")
		return false
	}
	return true
}

func (s *BoardService) markRedisUnavailable(ctx context.Context, operation string) {
	s.observeCache(operation, "error")
	if s == nil || (ctx != nil && ctx.Err() != nil) {
		return
	}

	retryAfter := time.Now().Add(redisFailureCooldown).UnixNano()
	for {
		current := s.redisUnavailableUntil.Load()
		if current >= retryAfter {
			return
		}
		if s.redisUnavailableUntil.CompareAndSwap(current, retryAfter) {
			return
		}
	}
}

func cacheOperationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, cache.RedisOperationTimeout)
}

func parseDate(value string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return date, nil
}

func (s *BoardService) boardLocation() *time.Location {
	if s.location == nil {
		return time.UTC
	}
	return s.location
}

func (s *BoardService) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *BoardService) currentDate() time.Time {
	return dateOnly(s.currentTime().In(s.boardLocation()))
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func boardCacheKey(mode string, date time.Time) string {
	return "board:v3:" + mode + ":" + date.Format("2006-01-02")
}

func boardDatesCacheKey(mode string) string {
	return "board:v3:" + mode + ":dates"
}

func (s *BoardService) CheckFullBoard(ctx context.Context, gameMode, dateString string, submission models.BoardSubmission) (result models.BoardValidationResult, returnErr error) {
	mode, err := parseTheme(gameMode)
	if err != nil {
		return models.BoardValidationResult{}, err
	}
	defer func() {
		outcome := "error"
		if returnErr == nil {
			if result.Won {
				outcome = "won"
			} else {
				outcome = "lost"
			}
		}
		s.observeValidation(mode, outcome)
	}()
	date, err := parseDate(dateString)
	if err != nil {
		return models.BoardValidationResult{}, err
	}

	if len(submission.Matrix) != models.BoardSize {
		return models.BoardValidationResult{}, ErrInvalidMatrix
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, mode, date)
	if err != nil {
		return models.BoardValidationResult{}, err
	}

	usedAnswers := make(map[string]bool)
	won := true
	var firstInvalidAnswer *InvalidBoardAnswerError

	for r := 0; r < models.BoardSize; r++ {
		if len(submission.Matrix[r]) != models.BoardSize {
			return models.BoardValidationResult{}, ErrInvalidMatrix
		}

		for c := 0; c < models.BoardSize; c++ {
			answerID, err := s.normalizeAnswer(mode, submission.Matrix[r][c])
			if err != nil {
				return models.BoardValidationResult{}, err
			}

			// Em GeoBingo não se pode repetir o mesmo país no tabuleiro
			if usedAnswers[answerID] && board.Snapshot.Rules.UniqueAnswers {
				won = false
			} else {
				usedAnswers[answerID] = true
			}

			correct, err := s.matchAnswer(ctx, board, r, c, answerID)
			if err != nil {
				if errors.Is(err, engine.ErrUnknownEntity) {
					if firstInvalidAnswer == nil {
						firstInvalidAnswer = &InvalidBoardAnswerError{
							Row: r, Column: c, AnswerID: answerID,
						}
					}
					won = false
					continue
				}
				return models.BoardValidationResult{}, err
			}

			if !correct {
				won = false
			}
		}
	}

	if firstInvalidAnswer != nil {
		return models.BoardValidationResult{}, firstInvalidAnswer
	}
	return models.BoardValidationResult{Won: won}, nil
}

func (s *BoardService) observeGuess(gameMode, result string) {
	if s != nil && s.metrics != nil {
		s.metrics.ObserveGuess(gameMode, result)
	}
}

func (s *BoardService) observeValidation(gameMode, result string) {
	if s != nil && s.metrics != nil {
		s.metrics.ObserveValidation(gameMode, result)
	}
}

func (s *BoardService) observeCache(operation, outcome string) {
	if s != nil && s.metrics != nil {
		s.metrics.ObserveCache(operation, outcome)
	}
}
