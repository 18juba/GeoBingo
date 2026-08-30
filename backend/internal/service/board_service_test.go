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
}

func (s *boardRepositoryStub) GetActiveCategories(context.Context, string) ([]models.Category, error) {
	return nil, nil
}

func (s *boardRepositoryStub) CandidateCountryIDs(context.Context, models.Category, models.Category) ([]string, error) {
	return nil, nil
}

func (s *boardRepositoryStub) SaveDailyBoard(context.Context, string, time.Time, []int64, []int64) (*models.DailyBoard, error) {
	return s.board, nil
}

func (s *boardRepositoryStub) GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error) {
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

	if got, want := boardCacheKey("geography", date), "board:geography:2026-08-29"; got != want {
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
