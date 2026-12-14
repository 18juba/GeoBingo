package boards

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"

	"GeoBingo/internal/cache"
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"GeoBingo/internal/observability"

	"github.com/redis/go-redis/v9"
)

const (
	defaultGenerationAttempts = 1000
	redisFailureCooldown      = 5 * time.Second
)

var (
	ErrInvalidDate              = game.ErrInvalidDate
	ErrInvalidCell              = game.ErrInvalidCell
	ErrInvalidMatrix            = game.ErrInvalidMatrix
	ErrInvalidTheme             = game.ErrInvalidTheme
	ErrBoardDateMustBeInThePast = errors.New("a data do tabuleiro deve ser estritamente anterior a hoje")
)

type boardRepository interface {
	SaveSnapshotBoard(context.Context, string, time.Time, *models.BoardSnapshot) (*models.DailyBoard, error)
	GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error)
	GetBoardDates(context.Context, string, time.Time) ([]time.Time, error)
}
type Catalog interface {
	ValidateTheme(string) error
	LoadCatalog(context.Context, string) (*engine.Catalog, error)
}

type Service struct {
	catalog               Catalog
	repo                  boardRepository
	redis                 *redis.Client
	location              *time.Location
	difficulty            string
	now                   func() time.Time
	metrics               *observability.Metrics
	redisUnavailableUntil atomic.Int64
}

func NewService(repo boardRepository, catalog Catalog, redisClient *redis.Client, location *time.Location) *Service {
	return NewServiceWithMetrics(repo, catalog, redisClient, location, nil)
}
func NewServiceWithMetrics(repo boardRepository, catalog Catalog, redisClient *redis.Client, location *time.Location, metrics *observability.Metrics) *Service {
	if location == nil {
		location = time.UTC
	}
	return &Service{repo: repo, catalog: catalog, redis: redisClient, location: location, metrics: metrics}
}
func (s *Service) validateTheme(mode string) error {
	if s.catalog == nil {
		return nil
	}
	return s.catalog.ValidateTheme(mode)
}
func (s *Service) GenerateNextBoard(ctx context.Context, gameMode string) (*models.DailyBoard, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	tomorrow := s.currentDate().AddDate(0, 0, 1)
	return s.generateDailyBoard(ctx, mode, tomorrow)
}

func (s *Service) GeneratePastBoard(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	date = dateOnly(date)
	if !date.Before(s.currentDate()) {
		return nil, ErrBoardDateMustBeInThePast
	}
	return s.generateDailyBoard(ctx, mode, date)
}

func (s *Service) EnsureBoardForDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return nil, err
	}
	return s.generateDailyBoard(ctx, mode, dateOnly(date))
}

func (s *Service) GetTodayBoard(ctx context.Context, gameMode string) (*models.DailyBoard, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return nil, err
	}
	if err := s.validateTheme(mode); err != nil {
		return nil, err
	}

	today := s.currentDate()
	return s.getBoardByDate(ctx, mode, today)
}

func (s *Service) generateDailyBoard(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return nil, err
	}

	date = dateOnly(date)
	if existing, err := s.repo.GetDailyBoardByDate(ctx, mode, date); err == nil {
		return existing, nil
	} else if !errors.Is(err, ErrBoardNotFound) {
		return nil, err
	}

	catalog, err := s.catalog.LoadCatalog(ctx, mode)
	if err != nil {
		return nil, err
	}
	var seedBytes [8]byte
	if _, err := rand.Read(seedBytes[:]); err != nil {
		return nil, err
	}
	seed := int64(binary.LittleEndian.Uint64(seedBytes[:]))
	snapshot, err := engine.Generate(ctx, catalog, seed, s.difficulty, defaultGenerationAttempts)
	if err != nil {
		return nil, err
	}
	board, err := s.repo.SaveSnapshotBoard(ctx, mode, date, snapshot)
	if err != nil {
		return nil, err
	}
	s.cacheBoard(ctx, mode, board, 48*time.Hour)
	return board, nil
}
func (s *Service) GetBoardByDate(ctx context.Context, gameMode, dateString string) (*models.DailyBoard, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return nil, err
	}
	if err := s.validateTheme(mode); err != nil {
		return nil, err
	}
	date, err := game.ParseDate(dateString)
	if err != nil {
		return nil, err
	}
	if dateOnly(date).After(s.currentDate()) {
		return nil, ErrBoardNotFound
	}
	return s.getBoardByDate(ctx, mode, date)
}

func (s *Service) getBoardByDate(ctx context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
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

func (s *Service) GetAvailableBoardDates(ctx context.Context, gameMode string) (models.AvailableBoardDates, error) {
	mode, err := game.ParseTheme(gameMode)
	if err != nil {
		return models.AvailableBoardDates{}, err
	}
	if err := s.validateTheme(mode); err != nil {
		return models.AvailableBoardDates{}, err
	}

	today := s.currentDate()
	boardDates, err := s.repo.GetBoardDates(ctx, mode, today)
	if err != nil {
		return models.AvailableBoardDates{}, err
	}

	dates := make([]string, 0, len(boardDates))
	for _, boardDate := range boardDates {
		d := dateOnly(boardDate)
		if d.After(today) {
			continue
		}
		dates = append(dates, d.Format("2006-01-02"))
	}

	return models.AvailableBoardDates{Theme: mode, Dates: dates}, nil
}

func (s *Service) cacheBoard(ctx context.Context, mode string, board *models.DailyBoard, ttl time.Duration) {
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

func (s *Service) cacheEnabled(operation string) bool {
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

func (s *Service) markRedisUnavailable(ctx context.Context, operation string) {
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

func (s *Service) boardLocation() *time.Location {
	if s.location == nil {
		return time.UTC
	}
	return s.location
}

func (s *Service) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *Service) currentDate() time.Time {
	return dateOnly(s.currentTime().In(s.boardLocation()))
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func boardCacheKey(mode string, date time.Time) string {
	return "board:v3:" + mode + ":" + date.Format("2006-01-02")
}

func (s *Service) observeCache(operation, outcome string) {
	if s != nil && s.metrics != nil {
		s.metrics.ObserveCache(operation, outcome)
	}
}

// GetDailyBoardByDate supplies the full immutable snapshot to other modules.
// Public Redis entries deliberately contain no private solution data.
func (s *Service) GetDailyBoardByDate(ctx context.Context, theme string, date time.Time) (*models.DailyBoard, error) {
	return s.repo.GetDailyBoardByDate(ctx, theme, date)
}
