package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
)

type boardRepositoryStub struct {
	board            *models.DailyBoard
	incorrectCountry string
	unknownCountry   string
	calls            []string
	dates            []time.Time
	missingBoard     bool
	savedCalls       int
	requestedModes   []string
	requestedDates   []time.Time
	activeCategories []models.Category
	candidateIDs     []string
}

func (s *boardRepositoryStub) GetActiveCategories(context.Context, string) ([]models.Category, error) {
	return s.activeCategories, nil
}

func (s *boardRepositoryStub) CandidateCountryIDs(context.Context, models.Category, models.Category) ([]string, error) {
	return s.candidateIDs, nil
}

func (s *boardRepositoryStub) SaveDailyBoard(_ context.Context, gameMode string, date time.Time, _ []int64, _ []int64) (*models.DailyBoard, error) {
	s.savedCalls++
	s.requestedModes = append(s.requestedModes, gameMode)
	s.requestedDates = append(s.requestedDates, date)
	s.missingBoard = false
	return s.board, nil
}

func (s *boardRepositoryStub) GetDailyBoardByDate(_ context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	s.requestedModes = append(s.requestedModes, gameMode)
	s.requestedDates = append(s.requestedDates, date)
	if s.missingBoard || s.board == nil {
		return nil, repository.ErrBoardNotFound
	}
	return s.board, nil
}

func (s *boardRepositoryStub) GetBoardDates(context.Context, string) ([]time.Time, error) {
	return s.dates, nil
}

func (s *boardRepositoryStub) CountryMatches(_ context.Context, countryID string, _ models.Category, _ models.Category) (bool, error) {
	s.calls = append(s.calls, countryID)
	if countryID == s.unknownCountry {
		return false, repository.ErrCountryNotFound
	}
	return countryID != s.incorrectCountry, nil
}

func testBoard() *models.DailyBoard {
	return &models.DailyBoard{
		RowCategories:    make([]models.Category, models.BoardSize),
		ColumnCategories: make([]models.Category, models.BoardSize),
	}
}

func testMatrix() [][]string {
	return [][]string{
		{"AAA", "BBB", "CCC"},
		{"DDD", "EEE", "FFF"},
		{"GGG", "HHH", "III"},
	}
}

func TestCheckFullBoardChecksEveryCell(t *testing.T) {
	repo := &boardRepositoryStub{
		board:            testBoard(),
		incorrectCountry: "CCC",
	}
	service := &BoardService{repo: repo}

	result, err := service.CheckFullBoard(context.Background(), "geography", "2026-08-29", models.BoardSubmission{Matrix: testMatrix()})

	if err != nil {
		t.Fatalf("esperava resultado de validação, recebeu erro: %v", err)
	}
	if result.Won {
		t.Fatal("esperava que o tabuleiro fosse considerado perdido")
	}
	if len(repo.calls) != models.BoardSize*models.BoardSize {
		t.Fatalf("esperava verificar 9 células, verificou %d", len(repo.calls))
	}
}

func TestCheckFullBoardReportsUnknownCountryCellAfterCheckingMatrix(t *testing.T) {
	repo := &boardRepositoryStub{
		board:          testBoard(),
		unknownCountry: "CCC",
	}
	service := &BoardService{repo: repo}

	_, err := service.CheckFullBoard(context.Background(), "geography", "2026-08-29", models.BoardSubmission{Matrix: testMatrix()})

	var countryError *InvalidBoardCountryError
	if !errors.As(err, &countryError) {
		t.Fatalf("esperava erro de país inválido, recebeu: %v", err)
	}
	if countryError.Row != 0 || countryError.Column != 2 {
		t.Fatalf("esperava célula (0, 2), recebeu (%d, %d)", countryError.Row, countryError.Column)
	}
	if len(repo.calls) != models.BoardSize*models.BoardSize {
		t.Fatalf("esperava verificar 9 células, verificou %d", len(repo.calls))
	}
}

func TestBoardCacheKeyIncludesGameMode(t *testing.T) {
	date := time.Date(2026, time.August, 29, 0, 0, 0, 0, time.UTC)

	if got, want := boardCacheKey("geography", date), "board:v2:geography:2026-08-29"; got != want {
		t.Fatalf("esperava chave %q, recebeu %q", want, got)
	}
}

func TestGetAvailableBoardDatesFiltersByModeAndFormatsDates(t *testing.T) {
	repo := &boardRepositoryStub{
		dates: []time.Time{
			time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC),
			time.Date(2026, time.August, 29, 0, 0, 0, 0, time.UTC),
		},
	}
	service := &BoardService{repo: repo}

	result, err := service.GetAvailableBoardDates(context.Background(), "GEOGRAPHY")

	if err != nil {
		t.Fatalf("esperava lista de datas, recebeu erro: %v", err)
	}
	if result.GameMode != "geography" {
		t.Fatalf("esperava modo geography, recebeu %q", result.GameMode)
	}
	if len(result.Dates) != 2 || result.Dates[0] != "2026-08-27" || result.Dates[1] != "2026-08-29" {
		t.Fatalf("datas inesperadas: %#v", result.Dates)
	}
}

func TestGenerateNextBoardUsesModeAndTomorrow(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar fuso: %v", err)
	}
	repo := &boardRepositoryStub{board: testBoard()}
	boardService := &BoardService{
		repo:     repo,
		location: location,
		now: func() time.Time {
			return time.Date(2026, time.September, 14, 23, 30, 0, 0, location)
		},
	}

	if _, err := boardService.GenerateNextBoard(context.Background(), "GEOGRAPHY"); err != nil {
		t.Fatalf("esperava geração do próximo tabuleiro, recebeu: %v", err)
	}
	if len(repo.requestedModes) != 1 || repo.requestedModes[0] != "geography" {
		t.Fatalf("modo inesperado: %#v", repo.requestedModes)
	}
	expected := time.Date(2026, time.September, 15, 0, 0, 0, 0, time.UTC)
	if len(repo.requestedDates) != 1 || !repo.requestedDates[0].Equal(expected) {
		t.Fatalf("data inesperada: %#v", repo.requestedDates)
	}
}

func TestGeneratePastBoardAcceptsOnlyDatesBeforeToday(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar fuso: %v", err)
	}
	repo := &boardRepositoryStub{board: testBoard()}
	boardService := &BoardService{
		repo:     repo,
		location: location,
		now: func() time.Time {
			return time.Date(2026, time.September, 14, 15, 0, 0, 0, time.UTC)
		},
	}

	yesterday := time.Date(2026, time.September, 13, 12, 0, 0, 0, location)
	if _, err := boardService.GeneratePastBoard(context.Background(), "geography", yesterday); err != nil {
		t.Fatalf("esperava aceitar ontem, recebeu: %v", err)
	}
	if _, err := boardService.GeneratePastBoard(context.Background(), "geography", time.Date(2026, time.September, 14, 12, 0, 0, 0, location)); !errors.Is(err, ErrBoardDateMustBeInThePast) {
		t.Fatalf("esperava rejeitar hoje, recebeu: %v", err)
	}
	if _, err := boardService.GeneratePastBoard(context.Background(), "geography", time.Date(2026, time.September, 15, 12, 0, 0, 0, location)); !errors.Is(err, ErrBoardDateMustBeInThePast) {
		t.Fatalf("esperava rejeitar data futura, recebeu: %v", err)
	}
}

func TestGetTodayBoardDoesNotGenerateWhenMissing(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar fuso: %v", err)
	}
	repo := &boardRepositoryStub{missingBoard: true}
	boardService := &BoardService{
		repo:     repo,
		location: location,
		now: func() time.Time {
			return time.Date(2026, time.September, 14, 12, 0, 0, 0, location)
		},
	}

	_, err = boardService.GetTodayBoard(context.Background(), "geography")
	if !errors.Is(err, repository.ErrBoardNotFound) {
		t.Fatalf("esperava tabuleiro ausente, recebeu: %v", err)
	}
	if repo.savedCalls != 0 {
		t.Fatalf("não esperava geração automática, recebeu %d salvamentos", repo.savedCalls)
	}
}

func TestGenerateBoardWorksWithoutRedis(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar fuso: %v", err)
	}
	repo := &boardRepositoryStub{
		board: &models.DailyBoard{
			GameMode:         "geography",
			RowCategories:    make([]models.Category, models.BoardSize),
			ColumnCategories: make([]models.Category, models.BoardSize),
		},
		missingBoard: true,
		candidateIDs: []string{"AAA", "BBB", "CCC", "DDD", "EEE", "FFF", "GGG", "HHH", "III"},
		activeCategories: []models.Category{
			{ID: 1, GroupKey: "group-1"},
			{ID: 2, GroupKey: "group-2"},
			{ID: 3, GroupKey: "group-3"},
			{ID: 4, GroupKey: "group-4"},
			{ID: 5, GroupKey: "group-5"},
			{ID: 6, GroupKey: "group-6"},
		},
	}
	boardService := &BoardService{
		repo:     repo,
		location: location,
		now: func() time.Time {
			return time.Date(2026, time.September, 14, 12, 0, 0, 0, location)
		},
	}

	if _, err := boardService.GenerateNextBoard(context.Background(), "geography"); err != nil {
		t.Fatalf("esperava gerar tabuleiro sem Redis, recebeu: %v", err)
	}
	if repo.savedCalls != 1 {
		t.Fatalf("esperava um salvamento, recebeu %d", repo.savedCalls)
	}
}
