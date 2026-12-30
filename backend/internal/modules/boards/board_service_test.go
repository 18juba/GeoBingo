package boards

import (
	"context"
	"errors"
	"testing"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
)

type boardRepositoryStub struct {
	board          *models.DailyBoard
	dates          []time.Time
	difficulties   map[time.Time]string
	missingBoard   bool
	savedCalls     int
	requestedModes []string
	requestedDates []time.Time
	lastMaxDate    time.Time
}

func fixtureCatalog() *engine.Catalog {
	c := &engine.Catalog{Theme: "geography", Candidates: map[int64][]string{}, EntityIDs: []string{"AAA", "BBB", "CCC", "DDD", "EEE", "FFF", "GGG", "HHH", "III"}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "countries_and_territories"}}
	for i := int64(1); i <= 6; i++ {
		c.Categories = append(c.Categories, models.Category{ID: i, GroupKey: string(rune('a' + i)), GameMode: "geography"})
		c.Candidates[i] = append([]string{}, c.EntityIDs...)
	}
	return c
}
func (s *boardRepositoryStub) ValidateTheme(theme string) error {
	if theme == "geography" || theme == "football_brasileirao" || theme == "football_conmebol" {
		return nil
	}
	return engine.ErrUnsupportedTheme
}
func (s *boardRepositoryStub) LoadCatalog(context.Context, string) (*engine.Catalog, error) {
	return fixtureCatalog(), nil
}
func (s *boardRepositoryStub) SaveSnapshotBoard(_ context.Context, theme string, date time.Time, snapshot *models.BoardSnapshot) (*models.DailyBoard, error) {
	s.savedCalls++
	s.requestedModes = append(s.requestedModes, theme)
	s.requestedDates = append(s.requestedDates, date)
	s.missingBoard = false
	s.board = &models.DailyBoard{Theme: theme, PlayDate: date, Snapshot: snapshot}
	s.board.ApplySnapshot()
	return s.board, nil
}
func (s *boardRepositoryStub) GetDailyBoardByDate(_ context.Context, theme string, date time.Time) (*models.DailyBoard, error) {
	s.requestedModes = append(s.requestedModes, theme)
	s.requestedDates = append(s.requestedDates, date)
	if s.missingBoard || s.board == nil {
		return nil, ErrBoardNotFound
	}
	return s.board, nil
}
func (s *boardRepositoryStub) GetBoardDates(_ context.Context, _ string, maxDate time.Time) ([]time.Time, error) {
	s.lastMaxDate = maxDate
	filtered := make([]time.Time, 0, len(s.dates))
	for _, d := range s.dates {
		if !dateOnly(d).After(maxDate) {
			filtered = append(filtered, d)
		}
	}
	return filtered, nil
}
func (s *boardRepositoryStub) GetBoardDifficulties(_ context.Context, _ string, maxDate time.Time) (map[time.Time]string, error) {
	out := make(map[time.Time]string)
	for d, diff := range s.difficulties {
		if !dateOnly(d).After(maxDate) {
			out[d] = diff
		}
	}
	return out, nil
}
func testBoard() *models.DailyBoard {
	snapshot, err := engine.Generate(context.Background(), fixtureCatalog(), 1, "any", 100)
	if err != nil {
		panic(err)
	}
	b := &models.DailyBoard{Theme: "geography", Snapshot: snapshot}
	b.ApplySnapshot()
	return b
}

func TestGetBoardByDateRejectsFutureDatesAndUnknownThemes(t *testing.T) {
	repo := &boardRepositoryStub{board: testBoard()}
	service := &Service{
		repo:     repo,
		catalog:  repo,
		location: time.UTC,
		now: func() time.Time {
			return time.Date(2026, time.August, 29, 12, 0, 0, 0, time.UTC)
		},
	}

	if _, err := service.GetBoardByDate(context.Background(), "geography", "2026-08-29"); err != nil {
		t.Fatalf("hoje deveria ser permitido, recebeu: %v", err)
	}
	if _, err := service.GetBoardByDate(context.Background(), "geography", "2026-08-30"); !errors.Is(err, ErrBoardNotFound) {
		t.Fatalf("data futura deveria retornar ErrBoardNotFound, recebeu: %v", err)
	}
	if _, err := service.GetBoardByDate(context.Background(), "unknown-theme", "2026-08-29"); !errors.Is(err, engine.ErrUnsupportedTheme) {
		t.Fatalf("tema desconhecido deveria retornar ErrUnsupportedTheme, recebeu: %v", err)
	}
}

func TestGetAvailableBoardDatesExcludesFutureBoardsAndValidatesTheme(t *testing.T) {
	repo := &boardRepositoryStub{
		dates: []time.Time{
			time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC),
			time.Date(2026, time.August, 29, 0, 0, 0, 0, time.UTC),
			time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC),
		},
		difficulties: map[time.Time]string{
			time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC): "easy",
			time.Date(2026, time.August, 29, 0, 0, 0, 0, time.UTC): "hard",
			time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC): "medium",
		},
	}
	service := &Service{
		repo:     repo,
		catalog:  repo,
		location: time.UTC,
		now: func() time.Time {
			return time.Date(2026, time.August, 29, 23, 55, 0, 0, time.UTC)
		},
	}

	result, err := service.GetAvailableBoardDates(context.Background(), "GEOGRAPHY")
	if err != nil {
		t.Fatalf("esperava lista de datas, recebeu erro: %v", err)
	}
	if len(result.Dates) != 2 || result.Dates[0] != "2026-08-27" || result.Dates[1] != "2026-08-29" {
		t.Fatalf("data futura vazou na lista: %#v", result.Dates)
	}
	if result.Difficulties["2026-08-27"] != "easy" || result.Difficulties["2026-08-29"] != "hard" || result.Difficulties["2026-08-30"] != "" {
		t.Fatalf("dificuldades inesperadas: %#v", result.Difficulties)
	}
	if _, err := service.GetAvailableBoardDates(context.Background(), "fake-theme"); !errors.Is(err, engine.ErrUnsupportedTheme) {
		t.Fatalf("tema desconhecido deveria retornar erro, recebeu: %v", err)
	}
}
func TestBoardCacheKeyIncludesGameMode(t *testing.T) {
	date := time.Date(2026, time.August, 29, 0, 0, 0, 0, time.UTC)

	if got, want := boardCacheKey("geography", date), "board:v3:geography:2026-08-29"; got != want {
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
	service := &Service{
		repo: repo,
		now: func() time.Time {
			return time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC)
		},
	}

	result, err := service.GetAvailableBoardDates(context.Background(), "GEOGRAPHY")

	if err != nil {
		t.Fatalf("esperava lista de datas, recebeu erro: %v", err)
	}
	if result.Theme != "geography" {
		t.Fatalf("esperava modo geography, recebeu %q", result.Theme)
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
	boardService := &Service{
		repo:     repo,
		catalog:  repo,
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
	boardService := &Service{
		repo:     repo,
		catalog:  repo,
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
	boardService := &Service{
		repo:     repo,
		catalog:  repo,
		location: location,
		now: func() time.Time {
			return time.Date(2026, time.September, 14, 12, 0, 0, 0, location)
		},
	}

	_, err = boardService.GetTodayBoard(context.Background(), "geography")
	if !errors.Is(err, ErrBoardNotFound) {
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
	repo := &boardRepositoryStub{missingBoard: true}
	boardService := &Service{
		repo:     repo,
		catalog:  repo,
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

func TestDailyDifficultyForDateFollowsSixThreeOneMix(t *testing.T) {
	counts := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	const totalDays = 1000
	for i := 0; i < totalDays; i++ {
		d := dailyDifficultyForDate(start.AddDate(0, 0, i))
		if _, ok := counts[d]; !ok {
			t.Fatalf("dificuldade inválida: %q", d)
		}
		counts[d]++
	}
	if got := dailyDifficultyForDate(start); got != dailyDifficultyForDate(start) {
		t.Fatalf("dailyDifficultyForDate não é determinística")
	}
	if counts["easy"] < 540 || counts["easy"] > 660 {
		t.Fatalf("proporção easy fora da faixa esperada (~600): %+v", counts)
	}
	if counts["medium"] < 240 || counts["medium"] > 360 {
		t.Fatalf("proporção medium fora da faixa esperada (~300): %+v", counts)
	}
	if counts["hard"] < 60 || counts["hard"] > 140 {
		t.Fatalf("proporção hard fora da faixa esperada (~100): %+v", counts)
	}
}
