package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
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
	minimumCellCandidates     = 2
	defaultGameMode           = "geography"
	redisFailureCooldown      = 5 * time.Second
)

var (
	ErrInvalidDate              = errors.New("data deve estar no formato AAAA-MM-DD")
	ErrInvalidCell              = errors.New("linha e coluna devem estar entre 0 e 2")
	ErrInvalidCountry           = errors.New("código do país deve ter 3 letras")
	ErrInvalidMatrix            = errors.New("a matriz enviada deve ser exatamente 3x3")
	ErrInvalidGameMode          = errors.New("modo de jogo inválido")
	ErrBoardDateMustBeInThePast = errors.New("a data do tabuleiro deve ser estritamente anterior a hoje")
)

type InvalidBoardCountryError struct {
	Row       int
	Column    int
	CountryID string
}

func (e *InvalidBoardCountryError) Error() string {
	return fmt.Sprintf("resposta %q não encontrada", e.CountryID)
}

func (e *InvalidBoardCountryError) Unwrap() error {
	return repository.ErrCountryNotFound
}

type boardRepository interface {
	GetActiveCategories(context.Context, string) ([]models.Category, error)
	CandidateCountryIDs(context.Context, models.Category, models.Category) ([]string, error)
	SaveDailyBoard(context.Context, string, time.Time, []int64, []int64) (*models.DailyBoard, error)
	GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error)
	GetBoardDates(context.Context, string) ([]time.Time, error)
	CountryMatches(context.Context, string, models.Category, models.Category) (bool, error)
}

type BoardService struct {
	repo                  boardRepository
	redis                 *redis.Client
	location              *time.Location
	mode                  string
	difficulty            string
	now                   func() time.Time
	metrics               *observability.Metrics
	redisUnavailableUntil atomic.Int64
}

func NewBoardService(repo *repository.GameRepository, redisClient *redis.Client, location *time.Location) *BoardService {
	return NewBoardServiceWithModeAndMetrics(repo, redisClient, location, defaultGameMode, nil)
}

func NewBoardServiceWithMetrics(repo *repository.GameRepository, redisClient *redis.Client, location *time.Location, metrics *observability.Metrics) *BoardService {
	return NewBoardServiceWithModeAndMetrics(repo, redisClient, location, defaultGameMode, metrics)
}

func NewBoardServiceWithMode(repo *repository.GameRepository, redisClient *redis.Client, location *time.Location, mode string) *BoardService {
	return NewBoardServiceWithModeAndMetrics(repo, redisClient, location, mode, nil)
}

func NewBoardServiceWithModeAndMetrics(repo *repository.GameRepository, redisClient *redis.Client, location *time.Location, mode string, metrics *observability.Metrics) *BoardService {
	if location == nil {
		location = time.UTC
	}
	mode = normalizeGameMode(mode)
	if mode == "" {
		mode = defaultGameMode
	}
	return &BoardService{
		repo: repo, redis: redisClient, location: location, mode: mode, metrics: metrics,
	}
}

func normalizeGameMode(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func parseGameMode(value string) (string, error) {
	mode := normalizeGameMode(value)
	if mode == "" {
		return "", ErrInvalidGameMode
	}
	for _, character := range mode {
		if (character < 'a' || character > 'z') &&
			(character < '0' || character > '9') &&
			character != '-' && character != '_' {
			return "", ErrInvalidGameMode
		}
	}
	return mode, nil
}

func (s *BoardService) gameMode() string {
	mode := normalizeGameMode(s.mode)
	if mode == "" {
		return defaultGameMode
	}
	return mode
}

func (s *BoardService) GenerateNextBoard(ctx context.Context, gameMode string) (*models.DailyBoard, error) {
	mode, err := parseGameMode(gameMode)
	if err != nil {
		return nil, err
	}

	tomorrow := s.currentDate().AddDate(0, 0, 1)
	return s.generateDailyBoard(ctx, mode, tomorrow)
}

func (s *BoardService) GeneratePastBoard(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := parseGameMode(gameMode)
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
	mode, err := parseGameMode(gameMode)
	if err != nil {
		return nil, err
	}
	return s.generateDailyBoard(ctx, mode, dateOnly(date))
}

func (s *BoardService) GenerateNextDailyBoard(ctx context.Context) (*models.DailyBoard, error) {
	return s.GenerateNextBoard(ctx, s.gameMode())
}

func (s *BoardService) GetTodayBoard(ctx context.Context, gameMode string) (*models.DailyBoard, error) {
	mode, err := parseGameMode(gameMode)
	if err != nil {
		return nil, err
	}

	today := s.currentDate()
	return s.getBoardByDate(ctx, mode, today)
}

func (s *BoardService) GenerateDailyBoard(ctx context.Context, date time.Time) (*models.DailyBoard, error) {
	return s.EnsureBoardForDate(ctx, s.gameMode(), date)
}

func (s *BoardService) generateDailyBoard(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := parseGameMode(gameMode)
	if err != nil {
		return nil, err
	}

	date = dateOnly(date)
	if existing, err := s.repo.GetDailyBoardByDate(ctx, mode, date); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrBoardNotFound) {
		return nil, err
	}

	if versioned, ok := s.repo.(catalogRepository); ok {
		catalog, err := versioned.LoadCatalog(ctx, mode)
		if err != nil {
			return nil, err
		}
		snapshot, err := engine.Generate(ctx, catalog, date.UnixNano(), s.difficulty, defaultGenerationAttempts)
		if err != nil {
			return nil, err
		}
		board, err := versioned.SaveSnapshotBoard(ctx, mode, date, snapshot)
		if err != nil {
			return nil, err
		}
		s.cacheBoard(ctx, mode, board, 48*time.Hour)
		s.invalidateBoardDatesCache(ctx, mode)
		return board, nil
	}
	categories, err := s.repo.GetActiveCategories(ctx, mode)
	if err != nil {
		return nil, err
	}
	if distinctGroups(categories) < models.BoardSize*2 {
		return nil, fmt.Errorf("são necessários ao menos %d grupos de categorias ativos", models.BoardSize*2)
	}
	random := rand.New(rand.NewSource(date.UnixNano()))

	for attempt := 0; attempt < defaultGenerationAttempts; attempt++ {
		selected := pickCategories(random, categories, models.BoardSize*2)
		if len(selected) != models.BoardSize*2 {
			continue
		}
		rows, columns := selected[:models.BoardSize], selected[models.BoardSize:]
		valid, err := s.isBoardValid(ctx, rows, columns)
		if err != nil {
			return nil, err
		}
		if !valid {
			continue
		}

		board, err := s.repo.SaveDailyBoard(ctx, mode, date, categoryIDs(rows), categoryIDs(columns))
		if err != nil {
			return nil, err
		}
		s.cacheBoard(ctx, mode, board, 48*time.Hour)
		s.invalidateBoardDatesCache(ctx, mode)
		return board, nil
	}
	return nil, fmt.Errorf("não foi possível gerar um tabuleiro válido após %d tentativas", defaultGenerationAttempts)
}

func (s *BoardService) GetBoardByDate(ctx context.Context, gameMode, dateString string) (*models.DailyBoard, error) {
	mode, err := parseGameMode(gameMode)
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
				board.GameMode = gameMode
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
	mode, err := parseGameMode(gameMode)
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
				return models.AvailableBoardDates{GameMode: mode, Dates: dates}, nil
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
	return models.AvailableBoardDates{GameMode: mode, Dates: dates}, nil
}

func (s *BoardService) CheckGuess(ctx context.Context, gameMode, dateString string, guess models.Guess) (models.GuessResult, error) {
	mode, err := parseGameMode(gameMode)
	if err != nil {
		return models.GuessResult{}, err
	}
	date, err := parseDate(dateString)
	if err != nil {
		return models.GuessResult{}, err
	}
	if guess.AnswerID != "" {
		if guess.CountryID != "" && strings.TrimSpace(guess.CountryID) != strings.TrimSpace(guess.AnswerID) {
			return models.GuessResult{}, engine.ErrInvalidAnswer
		}
		guess.CountryID = guess.AnswerID
	}
	guess.CountryID, err = s.normalizeAnswer(mode, guess.CountryID)
	if err != nil {
		return models.GuessResult{}, err
	}
	if guess.Row < 0 || guess.Row >= models.BoardSize || guess.Column < 0 || guess.Column >= models.BoardSize {
		return models.GuessResult{}, ErrInvalidCell
	}
	if guess.CountryID == "" {
		return models.GuessResult{}, ErrInvalidCountry
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, mode, date)
	if err != nil {
		return models.GuessResult{}, err
	}
	correct, err := s.matchAnswer(ctx, board, guess.Row, guess.Column, guess.CountryID)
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

func (s *BoardService) isBoardValid(ctx context.Context, rows, columns []models.Category) (bool, error) {
	cells := make([][]string, 0, models.BoardSize*models.BoardSize)
	for _, row := range rows {
		for _, column := range columns {
			ids, err := s.repo.CandidateCountryIDs(ctx, row, column)
			if err != nil {
				return false, err
			}
			if len(ids) < minimumCellCandidates {
				return false, nil
			}
			cells = append(cells, ids)
		}
	}
	return hasDistinctCountryAssignment(cells), nil
}

func hasDistinctCountryAssignment(cells [][]string) bool { return engine.DistinctAssignment(cells) }

func pickCategories(random *rand.Rand, categories []models.Category, count int) []models.Category {
	permutation := random.Perm(len(categories))
	selected := make([]models.Category, 0, count)
	groups := make(map[string]bool, count)
	for _, index := range permutation {
		category := categories[index]
		if groups[category.GroupKey] {
			continue
		}
		groups[category.GroupKey] = true
		selected = append(selected, category)
		if len(selected) == count {
			return selected
		}
	}
	return nil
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
	return "board:v2:" + mode + ":" + date.Format("2006-01-02")
}

func boardDatesCacheKey(mode string) string {
	return "board:v2:" + mode + ":dates"
}

func categoryIDs(categories []models.Category) []int64 {
	ids := make([]int64, len(categories))
	for index, category := range categories {
		ids[index] = category.ID
	}
	return ids
}

func distinctGroups(categories []models.Category) int {
	groups := make(map[string]struct{}, len(categories))
	for _, category := range categories {
		groups[category.GroupKey] = struct{}{}
	}
	return len(groups)
}

func (s *BoardService) CheckFullBoard(ctx context.Context, gameMode, dateString string, submission models.BoardSubmission) (result models.BoardValidationResult, returnErr error) {
	mode, err := parseGameMode(gameMode)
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

	usedCountries := make(map[string]bool)
	won := true
	var firstInvalidCountry *InvalidBoardCountryError

	for r := 0; r < models.BoardSize; r++ {
		if len(submission.Matrix[r]) != models.BoardSize {
			return models.BoardValidationResult{}, ErrInvalidMatrix
		}

		for c := 0; c < models.BoardSize; c++ {
			countryID, err := s.normalizeAnswer(mode, submission.Matrix[r][c])
			if err != nil {
				return models.BoardValidationResult{}, err
			}

			if countryID == "" {
				return models.BoardValidationResult{}, ErrInvalidCountry
			}

			// Em GeoBingo não se pode repetir o mesmo país no tabuleiro
			if usedCountries[countryID] && (board.Snapshot == nil || board.Snapshot.Rules.UniqueAnswers) {
				won = false
			} else {
				usedCountries[countryID] = true
			}

			correct, err := s.matchAnswer(ctx, board, r, c, countryID)
			if err != nil {
				if errors.Is(err, repository.ErrCountryNotFound) || errors.Is(err, engine.ErrUnknownEntity) {
					if firstInvalidCountry == nil {
						firstInvalidCountry = &InvalidBoardCountryError{
							Row: r, Column: c, CountryID: countryID,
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

	if firstInvalidCountry != nil {
		return models.BoardValidationResult{}, firstInvalidCountry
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
