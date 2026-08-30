package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"

	"github.com/redis/go-redis/v9"
)

const (
	defaultGenerationAttempts = 1000
	minimumCellCandidates     = 2
	defaultGameMode           = "geography"
)

var (
	ErrInvalidDate    = errors.New("data deve estar no formato AAAA-MM-DD")
	ErrInvalidCell    = errors.New("linha e coluna devem estar entre 0 e 2")
	ErrInvalidCountry = errors.New("código do país deve ter 3 letras")
	ErrInvalidMatrix  = errors.New("a matriz enviada deve ser exatamente 3x3")
)

type InvalidBoardCountryError struct {
	Row       int
	Column    int
	CountryID string
}

func (e *InvalidBoardCountryError) Error() string {
	return fmt.Sprintf("país %q não encontrado", e.CountryID)
}

func (e *InvalidBoardCountryError) Unwrap() error {
	return repository.ErrCountryNotFound
}

type boardRepository interface {
	GetActiveCategories(context.Context) ([]models.Category, error)
	CandidateCountryIDs(context.Context, models.Category, models.Category) ([]string, error)
	SaveDailyBoard(context.Context, time.Time, []int64, []int64) (*models.DailyBoard, error)
	GetDailyBoardByDate(context.Context, time.Time) (*models.DailyBoard, error)
	CountryMatches(context.Context, string, models.Category, models.Category) (bool, error)
}

type BoardService struct {
	repo     boardRepository
	redis    *redis.Client
	location *time.Location
	mode     string
}

func NewBoardService(repo *repository.GameRepository, redisClient *redis.Client, location *time.Location) *BoardService {
	return NewBoardServiceWithMode(repo, redisClient, location, defaultGameMode)
}

func NewBoardServiceWithMode(repo *repository.GameRepository, redisClient *redis.Client, location *time.Location, mode string) *BoardService {
	if location == nil {
		location = time.UTC
	}
	mode = strings.TrimSpace(mode)
	if mode == "" {
		mode = defaultGameMode
	}
	return &BoardService{
		repo: repo, redis: redisClient, location: location, mode: mode,
	}
}

func (s *BoardService) GenerateNextDailyBoard(ctx context.Context) (*models.DailyBoard, error) {
	now := time.Now().In(s.location).AddDate(0, 0, 1)
	return s.GenerateDailyBoard(ctx, dateOnly(now))
}

func (s *BoardService) GetTodayBoard(ctx context.Context) (*models.DailyBoard, error) {
	today := dateOnly(time.Now().In(s.location))
	board, err := s.GetBoardByDate(ctx, today.Format("2006-01-02"))
	if errors.Is(err, repository.ErrBoardNotFound) {
		return s.GenerateDailyBoard(ctx, today)
	}
	return board, err
}

func (s *BoardService) GenerateDailyBoard(ctx context.Context, date time.Time) (*models.DailyBoard, error) {
	date = dateOnly(date)
	if existing, err := s.repo.GetDailyBoardByDate(ctx, date); err == nil {
		return existing, nil
	} else if !errors.Is(err, repository.ErrBoardNotFound) {
		return nil, err
	}

	categories, err := s.repo.GetActiveCategories(ctx)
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

		board, err := s.repo.SaveDailyBoard(ctx, date, categoryIDs(rows), categoryIDs(columns))
		if err != nil {
			return nil, err
		}
		s.cacheBoard(ctx, board, 48*time.Hour)
		return board, nil
	}
	return nil, fmt.Errorf("não foi possível gerar um tabuleiro válido após %d tentativas", defaultGenerationAttempts)
}

func (s *BoardService) GetBoardByDate(ctx context.Context, dateString string) (*models.DailyBoard, error) {
	date, err := parseDate(dateString)
	if err != nil {
		return nil, err
	}
	key := s.cacheKey(date)
	if s.redis != nil {
		if value, err := s.redis.Get(ctx, key).Bytes(); err == nil {
			var board models.DailyBoard
			if json.Unmarshal(value, &board) == nil {
				return &board, nil
			}
		}
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	s.cacheBoard(ctx, board, 24*time.Hour)
	return board, nil
}

func (s *BoardService) CheckGuess(ctx context.Context, dateString string, guess models.Guess) (models.GuessResult, error) {
	date, err := parseDate(dateString)
	if err != nil {
		return models.GuessResult{}, err
	}
	guess.CountryID = strings.ToUpper(strings.TrimSpace(guess.CountryID))
	if guess.Row < 0 || guess.Row >= models.BoardSize || guess.Column < 0 || guess.Column >= models.BoardSize {
		return models.GuessResult{}, ErrInvalidCell
	}
	if len(guess.CountryID) != 3 {
		return models.GuessResult{}, ErrInvalidCountry
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, date)
	if err != nil {
		return models.GuessResult{}, err
	}
	correct, err := s.repo.CountryMatches(ctx, guess.CountryID, board.RowCategories[guess.Row], board.ColumnCategories[guess.Column])
	if err != nil {
		return models.GuessResult{}, err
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

func hasDistinctCountryAssignment(cells [][]string) bool {
	sort.Slice(cells, func(i, j int) bool { return len(cells[i]) < len(cells[j]) })
	used := make(map[string]bool, len(cells))
	var visit func(int) bool
	visit = func(index int) bool {
		if index == len(cells) {
			return true
		}
		for _, countryID := range cells[index] {
			if used[countryID] {
				continue
			}
			used[countryID] = true
			if visit(index + 1) {
				return true
			}
			delete(used, countryID)
		}
		return false
	}
	return visit(0)
}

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

func (s *BoardService) cacheBoard(ctx context.Context, board *models.DailyBoard, ttl time.Duration) {
	if s.redis == nil {
		return
	}
	value, err := json.Marshal(board)
	if err == nil {
		_ = s.redis.Set(ctx, s.cacheKey(board.PlayDate), value, ttl).Err()
	}
}

func parseDate(value string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return date, nil
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func (s *BoardService) cacheKey(date time.Time) string {
	mode := s.mode
	if mode == "" {
		mode = defaultGameMode
	}
	return boardCacheKey(mode, date)
}

func boardCacheKey(mode string, date time.Time) string {
	return "board:" + mode + ":" + date.Format("2006-01-02")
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

func (s *BoardService) CheckFullBoard(ctx context.Context, dateString string, submission models.BoardSubmission) (models.BoardValidationResult, error) {
	date, err := parseDate(dateString)
	if err != nil {
		return models.BoardValidationResult{}, err
	}

	if len(submission.Matrix) != models.BoardSize {
		return models.BoardValidationResult{}, ErrInvalidMatrix
	}

	board, err := s.repo.GetDailyBoardByDate(ctx, date)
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
			countryID := strings.ToUpper(strings.TrimSpace(submission.Matrix[r][c]))

			if len(countryID) != 3 {
				return models.BoardValidationResult{}, ErrInvalidCountry
			}

			// Em GeoBingo não se pode repetir o mesmo país no tabuleiro
			if usedCountries[countryID] {
				won = false
			} else {
				usedCountries[countryID] = true
			}

			correct, err := s.repo.CountryMatches(ctx, countryID, board.RowCategories[r], board.ColumnCategories[c])
			if err != nil {
				if errors.Is(err, repository.ErrCountryNotFound) {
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
