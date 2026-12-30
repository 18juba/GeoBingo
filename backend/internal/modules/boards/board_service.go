package boards

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"

	"GeoBingo/internal/cache"
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"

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
type boardDifficultiesReader interface {
	GetBoardDifficulties(context.Context, string, time.Time) (map[time.Time]string, error)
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
	redisUnavailableUntil atomic.Int64
}

func NewService(repo boardRepository, catalog Catalog, redisClient *redis.Client, location *time.Location) *Service {
	if location == nil {
		location = time.UTC
	}
	return &Service{repo: repo, catalog: catalog, redis: redisClient, location: location}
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

// dailyDifficultyForDate picks a deterministic 6/10 easy, 3/10 medium, 1/10 hard mix.
func dailyDifficultyForDate(date time.Time) string {
	sum := sha256.Sum256([]byte("geobingo-daily-difficulty:" + dateOnly(date).Format("2006-01-02")))
	bucket := binary.BigEndian.Uint64(sum[:8]) % 10
	switch {
	case bucket < 6:
		return "easy"
	case bucket < 9:
		return "medium"
	default:
		return "hard"
	}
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
	targetDifficulty := s.difficulty
	usedDefaultMix := false
	if targetDifficulty == "" || targetDifficulty == "any" {
		targetDifficulty = dailyDifficultyForDate(date)
		usedDefaultMix = true
	}
	snapshot, err := engine.Generate(ctx, catalog, seed, targetDifficulty, defaultGenerationAttempts)
	if err != nil && usedDefaultMix && errors.Is(err, engine.ErrNoValidBoard) {
		snapshot, err = engine.Generate(ctx, catalog, seed, "any", defaultGenerationAttempts)
	}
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
	if s.cacheEnabled() {
		cacheContext, cancel := cacheOperationContext(ctx)
		value, err := s.redis.Get(cacheContext, key).Bytes()
		cancel()
		if err == nil {
			var board models.DailyBoard
			if json.Unmarshal(value, &board) == nil {
				board.Theme = gameMode
				return &board, nil
			}
		} else if !errors.Is(err, redis.Nil) {
			s.markRedisUnavailable(ctx)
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

	var difficulties map[string]string
	if reader, ok := s.repo.(boardDifficultiesReader); ok {
		rawDiffs, err := reader.GetBoardDifficulties(ctx, mode, today)
		if err != nil {
			return models.AvailableBoardDates{}, err
		}
		difficulties = make(map[string]string, len(rawDiffs))
		for boardDate, diff := range rawDiffs {
			d := dateOnly(boardDate)
			if d.After(today) {
				continue
			}
			if diff == "easy" || diff == "medium" || diff == "hard" {
				difficulties[d.Format("2006-01-02")] = diff
			}
		}
	}

	return models.AvailableBoardDates{Theme: mode, Dates: dates, Difficulties: difficulties}, nil
}

func (s *Service) cacheBoard(ctx context.Context, mode string, board *models.DailyBoard, ttl time.Duration) {
	if !s.cacheEnabled() {
		return
	}
	value, err := json.Marshal(board)
	if err != nil {
		return
	}
	cacheContext, cancel := cacheOperationContext(ctx)
	err = s.redis.Set(cacheContext, boardCacheKey(mode, board.PlayDate), value, ttl).Err()
	cancel()
	if err != nil {
		s.markRedisUnavailable(ctx)
	}
}

func (s *Service) cacheEnabled() bool {
	if s == nil || s.redis == nil {
		return false
	}
	if time.Now().UnixNano() < s.redisUnavailableUntil.Load() {
		return false
	}
	return true
}

func (s *Service) markRedisUnavailable(ctx context.Context) {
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

// GetDailyBoardByDate supplies the full immutable snapshot to other modules.
// Public Redis entries deliberately contain no private solution data.
func (s *Service) GetDailyBoardByDate(ctx context.Context, theme string, date time.Time) (*models.DailyBoard, error) {
	return s.repo.GetDailyBoardByDate(ctx, theme, date)
}
