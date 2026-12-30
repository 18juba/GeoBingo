package gameplay

import (
	"context"
	"errors"
	"testing"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
)

type stubClock struct{ today time.Time }

func (s stubClock) Today() time.Time { return s.today }

type stubBoards struct {
	board *models.DailyBoard
	err   error
}

func (s stubBoards) GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error) {
	return s.board, s.err
}

type fakeSessionRepo struct {
	session       *models.Session
	guessResult   *models.SessionGuessResult
	submitResult  *models.SessionSubmitResult
	challenge     *models.ChallengeBoard
	challengeSnap *models.BoardSnapshot
	challengeErr  error
	rematchRes    *models.ChallengeBoard
	leagueRes     *models.League
	leagueErr     error
	lastMetric    models.FunnelEventRequest
	metricsErr    error
	backupCreated *models.BackupCreated
	backupRecord  *models.BackupRecord
	backupErr     error
	lastBackupIn  models.BackupPayload
	lastBackupCod string
	cellPicks     map[int]map[string]int
	players       int
	worse         int
	lastSession   NewSession
}

func (f *fakeSessionRepo) CreateSession(_ context.Context, input NewSession) (*models.Session, error) {
	f.lastSession = input
	session := &models.Session{Theme: input.Theme, Modality: input.Modality, BoardID: input.BoardID, Snapshot: input.Snapshot}
	session.ApplySnapshot()
	return session, nil
}
func (f *fakeSessionRepo) CreateChallengeSession(_ context.Context, theme, challengeCode, _ string, snapshot *models.BoardSnapshot) (*models.Session, error) {
	return &models.Session{Theme: theme, Modality: "challenge", ChallengeCode: challengeCode, Snapshot: snapshot}, nil
}
func (f *fakeSessionRepo) GetSession(context.Context, string) (*models.Session, error) {
	return f.session, nil
}
func (f *fakeSessionRepo) SessionGuess(context.Context, string, models.Guess) (*models.SessionGuessResult, error) {
	return f.guessResult, nil
}
func (f *fakeSessionRepo) SessionSubmit(context.Context, string, [][]string) (*models.SessionSubmitResult, error) {
	return f.submitResult, nil
}
func (f *fakeSessionRepo) GetSessionResult(context.Context, string) (*models.GameResult, error) {
	return nil, nil
}
func (f *fakeSessionRepo) PublishResult(context.Context, string, string) (*models.GameResult, error) {
	return nil, nil
}
func (f *fakeSessionRepo) PruneSessions(context.Context) (int64, error) { return 0, nil }
func (f *fakeSessionRepo) CreateChallenge(context.Context, string, string, string, *models.BoardSnapshot) (*models.ChallengeBoard, error) {
	return f.challenge, f.challengeErr
}
func (f *fakeSessionRepo) GetChallenge(context.Context, string, string, string) (*models.ChallengeBoard, *models.BoardSnapshot, error) {
	return f.challenge, f.challengeSnap, f.challengeErr
}
func (f *fakeSessionRepo) JoinChallenge(context.Context, string, string, string, string) (*models.ChallengeBoard, error) {
	return f.challenge, f.challengeErr
}
func (f *fakeSessionRepo) StartChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error) {
	return f.challenge, f.challengeErr
}
func (f *fakeSessionRepo) RematchChallenge(context.Context, string, string, string, *models.BoardSnapshot) (*models.ChallengeBoard, error) {
	if f.rematchRes != nil {
		return f.rematchRes, f.challengeErr
	}
	return f.challenge, f.challengeErr
}
func (f *fakeSessionRepo) UpdateChallengeProgress(context.Context, string, string, string, int) error {
	return f.challengeErr
}
func (f *fakeSessionRepo) CreateLeague(context.Context, string, models.LeagueCreateRequest, string, time.Time) (*models.League, error) {
	return f.leagueRes, f.leagueErr
}
func (f *fakeSessionRepo) GetLeague(context.Context, string, string) (*models.League, error) {
	return f.leagueRes, f.leagueErr
}
func (f *fakeSessionRepo) JoinLeague(context.Context, string, string, string) (*models.League, error) {
	return f.leagueRes, f.leagueErr
}
func (f *fakeSessionRepo) RecordFunnelEvent(_ context.Context, req models.FunnelEventRequest, _ time.Time) error {
	f.lastMetric = req
	return f.metricsErr
}
func (f *fakeSessionRepo) CreateBackup(_ context.Context, payload models.BackupPayload) (*models.BackupCreated, error) {
	f.lastBackupIn = payload
	return f.backupCreated, f.backupErr
}
func (f *fakeSessionRepo) GetBackup(_ context.Context, code string) (*models.BackupRecord, error) {
	f.lastBackupCod = code
	return f.backupRecord, f.backupErr
}
func (f *fakeSessionRepo) GetDailyCellPicks(context.Context, int64) (map[int]map[string]int, error) {
	return f.cellPicks, nil
}
func (f *fakeSessionRepo) DailyStanding(context.Context, int64, int, int64) (int, int, error) {
	return f.players, f.worse, nil
}

func TestServiceValidatesInputsOnCreateGuessAndSubmit(t *testing.T) {
	today := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	svc := NewService(&fakeSessionRepo{}, nil, stubBoards{}, stubClock{today: today})

	if _, err := svc.Create(context.Background(), "bad/theme", models.SessionRequest{}); !errors.Is(err, game.ErrInvalidTheme) {
		t.Fatalf("esperava ErrInvalidTheme, recebeu %v", err)
	}
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "daily", Difficulty: "hard"}); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("esperava ErrInvalidSessionRequest para daily com dificuldade, recebeu %v", err)
	}
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "daily", Date: "2026-04-16"}); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("esperava ErrInvalidSessionRequest para data futura, recebeu %v", err)
	}
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "practice", Date: "2026-04-15"}); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("esperava ErrInvalidSessionRequest para practice com data, recebeu %v", err)
	}
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "arcade"}); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("esperava ErrInvalidSessionRequest para modalidade desconhecida, recebeu %v", err)
	}
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "practice", Difficulty: "impossible"}); !errors.Is(err, engine.ErrInvalidDifficulty) {
		t.Fatalf("esperava ErrInvalidDifficulty, recebeu %v", err)
	}
	if _, err := svc.Guess(context.Background(), "s1", models.Guess{Row: 3, Column: 0, AnswerID: "BRA"}); !errors.Is(err, game.ErrInvalidCell) {
		t.Fatalf("esperava ErrInvalidCell, recebeu %v", err)
	}
	if _, err := svc.Submit(context.Background(), "s1", models.BoardSubmission{Matrix: [][]string{{"a", "b"}}}); !errors.Is(err, game.ErrInvalidMatrix) {
		t.Fatalf("esperava ErrInvalidMatrix, recebeu %v", err)
	}
}

func TestOnlyTodaysBoardCanBeOfficial(t *testing.T) {
	today := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	repo := &fakeSessionRepo{}
	board := &models.DailyBoard{ID: 7, Snapshot: &models.BoardSnapshot{Theme: "geography"}}
	svc := NewService(repo, nil, stubBoards{board: board}, stubClock{today: today})
	for date, official := range map[string]bool{"": true, "2026-04-15": true, "2026-04-14": false} {
		if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "daily", Date: date, PlayerKey: "key"}); err != nil {
			t.Fatal(err)
		}
		if repo.lastSession.Official != official || repo.lastSession.PlayerKey != "key" || !repo.lastSession.Day.Equal(today) {
			t.Fatalf("data %q: tentativa inesperada %+v", date, repo.lastSession)
		}
	}
}

type stubFactReader struct {
	lastIDs []string
	data    map[string][]models.EntityFact
}

func (s *stubFactReader) ListEntityFacts(_ context.Context, _, _ string, ids []string) (map[string][]models.EntityFact, error) {
	s.lastIDs = append([]string(nil), ids...)
	out := map[string][]models.EntityFact{}
	for _, id := range ids {
		if facts, ok := s.data[id]; ok {
			out[id] = facts
		}
	}
	return out, nil
}

func TestServiceFactsGating(t *testing.T) {
	facts := &stubFactReader{data: map[string][]models.EntityFact{
		"BRA": {{ID: 1, EntityID: "BRA", Category: "capital", FactText: "Fact BRA", Source: "derived"}},
		"ARG": {{ID: 2, EntityID: "ARG", Category: "capital", FactText: "Fact ARG", Source: "derived"}},
	}}
	repo := &fakeSessionRepo{
		session: &models.Session{
			Theme:    "geography",
			Modality: "daily",
			Finished: false,
			Matrix:   [][]string{{"BRA", "", ""}, {"", "", ""}, {"", "", ""}},
		},
	}
	svc := NewService(repo, nil, nil, nil)
	svc.SetFactReader(facts)

	if _, err := svc.Facts(context.Background(), "s1", "pt-BR", ""); !errors.Is(err, ErrFactsNotReady) {
		t.Fatalf("esperava ErrFactsNotReady para daily em andamento, recebeu %v", err)
	}
	if _, err := svc.Facts(context.Background(), "s1", "fr-FR", ""); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("esperava ErrInvalidSessionRequest para locale inválido, recebeu %v", err)
	}

	repo.session.Modality = "practice"
	res, err := svc.Facts(context.Background(), "s1", "pt-BR", "")
	if err != nil || len(res.Facts["BRA"]) != 1 || len(res.Facts) != 1 {
		t.Fatalf("resposta inesperada para practice em andamento: %+v %v", res, err)
	}
	if _, err := svc.Facts(context.Background(), "s1", "pt-BR", "ARG"); !errors.Is(err, ErrFactsNotReady) {
		t.Fatalf("esperava ErrFactsNotReady para entidade ainda não acertada, recebeu %v", err)
	}

	repo.session.Modality = "daily"
	repo.session.Finished = true
	repo.session.Won = false
	repo.session.Matrix = [][]string{{"BRA", "ARG", ""}, {"", "", ""}, {"", "", ""}}
	repo.session.CellResults = []bool{true, false, false, false, false, false, false, false, false}
	res, err = svc.Facts(context.Background(), "s1", "en-US", "")
	if err != nil || len(res.Facts["BRA"]) != 1 || len(res.Facts["ARG"]) != 0 {
		t.Fatalf("derrota deveria liberar curiosidades apenas das casas corretas: %+v %v", res, err)
	}
}

func TestServiceReviewGatingAndRarity(t *testing.T) {
	boardID := int64(42)
	snap := &models.BoardSnapshot{
		Theme: "geography",
		Cells: [][]string{
			{"ARG", "BRA", "CHL", "COL"},
			{"PER", "URY", "VEN"},
			{"ECU", "BOL"},
			{"FRA", "DEU"},
			{"ESP", "ITA"},
			{"PRT", "NLD"},
			{"JPN", "KOR"},
			{"AUS", "NZL"},
			{"CAN", "MEX"},
		},
	}
	repo := &fakeSessionRepo{
		session: &models.Session{
			Theme:       "geography",
			Modality:    "daily",
			BoardID:     &boardID,
			Finished:    false,
			Snapshot:    snap,
			Matrix:      [][]string{{"BRA", "AFG", "ECU"}, {"FRA", "ESP", "PRT"}, {"JPN", "AUS", "CAN"}},
			CellResults: []bool{true, false, true, true, true, true, true, true, true},
		},
		cellPicks: map[int]map[string]int{
			0: {"BRA": 1, "ARG": 9},
		},
		players: minimumDailyPlayers - 1,
		worse:   5,
	}
	svc := NewService(repo, nil, nil, nil)
	if _, err := svc.Review(context.Background(), "s1"); !errors.Is(err, ErrReviewNotReady) {
		t.Fatalf("esperava ErrReviewNotReady enquanto partida ativa, recebeu %v", err)
	}

	repo.session.Finished = true
	review, err := svc.Review(context.Background(), "s1")
	if err != nil {
		t.Fatalf("Review retornou erro inesperado: %v", err)
	}
	if len(review.Examples) != 9 || len(review.Examples[1]) != 3 {
		t.Fatalf("exemplos inesperados na célula 1: %+v", review.Examples)
	}
	if review.Rarity != nil || review.BetterThan != nil {
		t.Fatalf("percentuais exibidos com poucos jogadores: %+v", review)
	}

	repo.players = minimumDailyPlayers + 1
	review, err = svc.Review(context.Background(), "s1")
	if err != nil {
		t.Fatal(err)
	}
	if review.BetterThan != nil {
		t.Fatal("treino não deve ser comparado com os resultados do dia")
	}
	if len(review.Rarity) != 9 || review.Rarity[0] == nil || review.Rarity[0].Percentage != 10 {
		t.Fatalf("raridade inesperada na célula 0: %+v", review.Rarity)
	}
	if review.Rarity[1] != nil {
		t.Fatalf("célula incorreta não deve receber raridade: %+v", review.Rarity[1])
	}

	repo.session.Official = true
	review, err = svc.Review(context.Background(), "s1")
	if err != nil || review.BetterThan == nil || *review.BetterThan != 25 {
		t.Fatalf("esperava resultado melhor que 25%% dos outros jogadores: %+v %v", review, err)
	}
}

func TestServiceChallengeSessionCreation(t *testing.T) {
	snap := &models.BoardSnapshot{Theme: "geography"}
	repo := &fakeSessionRepo{
		challenge:     &models.ChallengeBoard{Code: "ABCD2345", Theme: "geography", Difficulty: "medium", Status: ChallengeStatusWaiting},
		challengeSnap: snap,
	}
	svc := NewService(repo, nil, nil, nil)
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "challenge"}); !errors.Is(err, ErrInvalidSessionRequest) {
		t.Fatalf("esperava ErrInvalidSessionRequest sem challenge_code, recebeu %v", err)
	}
	if _, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "challenge", ChallengeCode: "abcd2345"}); !errors.Is(err, ErrChallengeNotStarted) {
		t.Fatalf("esperava ErrChallengeNotStarted enquanto sala aguarda, recebeu %v", err)
	}
	repo.challenge.Status = ChallengeStatusStarted
	sess, err := svc.Create(context.Background(), "geography", models.SessionRequest{Modality: "challenge", ChallengeCode: "abcd2345"})
	if err != nil || sess.Modality != "challenge" || sess.ChallengeCode != "ABCD2345" {
		t.Fatalf("sessão de desafio inesperada: %+v %v", sess, err)
	}
}

func TestServiceBackupValidation(t *testing.T) {
	repo := &fakeSessionRepo{
		backupCreated: &models.BackupCreated{Code: "ABCD2345"},
		backupRecord: &models.BackupRecord{
			Code:     "ABCD2345",
			Passport: map[string]models.BackupPassportEntry{"BRA": {FirstAt: "2026-12-10", Count: 3}},
			History:  []models.BackupGame{},
		},
	}
	svc := NewService(repo, nil, nil, nil)

	valid := models.BackupPayload{
		Passport: map[string]models.BackupPassportEntry{
			"BRA": {FirstAt: "2026-12-10", Count: 3},
			"ENG": {FirstAt: "2026-12-10", Count: 1},
		},
		History: []models.BackupGame{
			{ID: "g1", Date: "2026-12-10", Player: "Lucas", Seconds: 42, Won: true, Countries: []string{"br", "gb-eng", "northern-cyprus", "cl", "pe", "co", "ec", "bo", "py"}},
		},
		Streak: &models.BackupStreak{Current: 3, Best: 5, Last: "2026-12-10", Correct: 8},
	}
	created, err := svc.CreateBackup(context.Background(), valid)
	if err != nil || created.Code != "ABCD2345" {
		t.Fatalf("esperava criação de backup válida, recebeu %+v %v", created, err)
	}
	if len(repo.lastBackupIn.Passport) != 2 || len(repo.lastBackupIn.History) != 1 {
		t.Fatalf("payload inesperado encaminhado ao repositório: %+v", repo.lastBackupIn)
	}

	invalidCases := []models.BackupPayload{
		{Streak: &models.BackupStreak{Current: 0, Best: 5, Last: "2026-12-10", Correct: 8}},
		{Streak: &models.BackupStreak{Current: 6, Best: 5, Last: "2026-12-10", Correct: 8}},
		{Streak: &models.BackupStreak{Current: 3, Best: 5, Last: "2026-02-30", Correct: 8}},
		{Streak: &models.BackupStreak{Current: 3, Best: 5, Last: "2026-12-10", Correct: 10}},
		{Passport: map[string]models.BackupPassportEntry{"bra": {FirstAt: "2026-12-10", Count: 1}}},
		{Passport: map[string]models.BackupPassportEntry{"BRA": {FirstAt: "2026-02-30", Count: 1}}},
		{Passport: map[string]models.BackupPassportEntry{"BRA": {FirstAt: "2026-12-10", Count: 0}}},
		{Passport: map[string]models.BackupPassportEntry{"BRA": {FirstAt: "2026-12-10", Count: 10000}}},
		{History: []models.BackupGame{{ID: "", Date: "2026-12-10", Player: "Lucas", Seconds: 10, Won: true, Countries: []string{"br", "ar", "uy", "cl", "pe", "co", "ec", "bo", "py"}}}},
		{History: []models.BackupGame{{ID: "g1", Date: "2026-12-10", Player: "Bad\nName", Seconds: 10, Won: true, Countries: []string{"br", "ar", "uy", "cl", "pe", "co", "ec", "bo", "py"}}}},
		{History: []models.BackupGame{{ID: "g1", Date: "2026-12-10", Player: "Lucas", Seconds: 10, Won: true, Countries: []string{"BR", "ar", "uy", "cl", "pe", "co", "ec", "bo", "py"}}}},
		{History: []models.BackupGame{{ID: "g1", Date: "2026-12-10", Player: "Lucas", Seconds: -1, Won: true, Countries: []string{"br", "ar", "uy", "cl", "pe", "co", "ec", "bo", "py"}}}},
	}
	for i, tc := range invalidCases {
		if _, err := svc.CreateBackup(context.Background(), tc); !errors.Is(err, ErrInvalidBackup) {
			t.Fatalf("caso inválido %d deveria retornar ErrInvalidBackup, recebeu %v", i, err)
		}
	}

	if _, err := svc.GetBackup(context.Background(), "bad!"); !errors.Is(err, ErrBackupNotFound) {
		t.Fatalf("código inválido deveria retornar ErrBackupNotFound, recebeu %v", err)
	}
	rec, err := svc.GetBackup(context.Background(), "  abcd2345  ")
	if err != nil || rec.Code != "ABCD2345" || repo.lastBackupCod != "ABCD2345" {
		t.Fatalf("normalização de código inesperada: %+v cod=%q err=%v", rec, repo.lastBackupCod, err)
	}
}

func TestServiceLeaguesAndFunnelMetricsValidation(t *testing.T) {
	repo := &fakeSessionRepo{
		leagueRes: &models.League{Code: "LEAG2345", Name: "Amigos", Theme: "geography", Joined: true},
	}
	svc := NewService(repo, nil, nil, stubClock{today: time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)})

	if _, err := svc.CreateLeague(context.Background(), "geography", models.LeagueCreateRequest{Name: "A", PlayerName: "Lucas"}, ""); !errors.Is(err, ErrInvalidLeagueName) {
		t.Fatalf("esperava ErrInvalidLeagueName para nome curto, recebeu %v", err)
	}
	if _, err := svc.CreateLeague(context.Background(), "geography", models.LeagueCreateRequest{Name: "Amigos\nGeo", PlayerName: "Lucas"}, ""); !errors.Is(err, ErrInvalidLeagueName) {
		t.Fatalf("esperava ErrInvalidLeagueName para caractere de controle, recebeu %v", err)
	}
	if _, err := svc.CreateLeague(context.Background(), "geography", models.LeagueCreateRequest{Name: "Amigos", PlayerName: ""}, ""); !errors.Is(err, ErrInvalidPlayerName) {
		t.Fatalf("esperava ErrInvalidPlayerName para jogador vazio, recebeu %v", err)
	}
	if league, err := svc.CreateLeague(context.Background(), "geography", models.LeagueCreateRequest{Name: "Amigos", PlayerName: "Lucas"}, ""); err != nil || league.Code != "LEAG2345" {
		t.Fatalf("esperava criação válida de liga, recebeu %+v %v", league, err)
	}
	today := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	if kind, start, end, err := resolveLeaguePeriod("7d", "", "", today); err != nil || kind != "7d" || start.Format("2006-01-02") != "2026-04-15" || end.Format("2006-01-02") != "2026-04-21" {
		t.Fatalf("período 7d inesperado: kind=%s start=%s end=%s err=%v", kind, start, end, err)
	}
	if kind, start, end, err := resolveLeaguePeriod("30d", "", "", today); err != nil || kind != "30d" || end.Format("2006-01-02") != "2026-05-14" {
		t.Fatalf("período 30d inesperado: kind=%s start=%s end=%s err=%v", kind, start, end, err)
	}
	if _, start, end, err := resolveLeaguePeriod("custom", "2026-04-20", "2026-04-25", today); err != nil || start.Format("2006-01-02") != "2026-04-20" || end.Format("2006-01-02") != "2026-04-25" {
		t.Fatalf("período futuro personalizado deveria ser aceito: %v", err)
	}
	for _, tc := range [][3]string{
		{"custom", "2026-04-14", "2026-04-20"},
		{"custom", "2026-04-20", "2026-04-19"},
		{"custom", "2026-04-15", "2028-04-15"},
		{"yearly", "", ""},
	} {
		if _, _, _, err := resolveLeaguePeriod(tc[0], tc[1], tc[2], today); !errors.Is(err, ErrInvalidLeaguePeriod) {
			t.Fatalf("esperava ErrInvalidLeaguePeriod para %v, recebeu %v", tc, err)
		}
	}

	if err := svc.RecordFunnelEvent(context.Background(), models.FunnelEventRequest{Event: "invalid_event"}); !errors.Is(err, ErrInvalidFunnelEvent) {
		t.Fatalf("esperava ErrInvalidFunnelEvent para evento desconhecido, recebeu %v", err)
	}
	if err := svc.RecordFunnelEvent(context.Background(), models.FunnelEventRequest{Event: "session_won", Modality: "arcade"}); !errors.Is(err, ErrInvalidFunnelEvent) {
		t.Fatalf("esperava ErrInvalidFunnelEvent para modalidade inválida, recebeu %v", err)
	}
	if err := svc.RecordFunnelEvent(context.Background(), models.FunnelEventRequest{Event: "session_won", Theme: "geography", Modality: "daily"}); err != nil {
		t.Fatalf("esperava métrica válida, recebeu %v", err)
	}
	if repo.lastMetric.Event != "session_won" || repo.lastMetric.Theme != "geography" || repo.lastMetric.Modality != "daily" {
		t.Fatalf("métrica normalizada inesperada: %+v", repo.lastMetric)
	}
}
