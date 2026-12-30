package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/gameplay"
)

type sessionServiceStub struct {
	submitCalls   int
	submitRes     *models.SessionSubmitResult
	submitErr     error
	factsRes      *models.SessionFactsResponse
	factsErr      error
	lastLocale    string
	lastEntity    string
	reviewRes     *models.SessionReviewResponse
	reviewErr     error
	challengeRes  *models.ChallengeBoard
	challengeErr  error
	leagueRes     *models.League
	leagueErr     error
	metricsErr    error
	backupCreated *models.BackupCreated
	backupRecord  *models.BackupRecord
	backupErr     error
	lastPlayer    string
}

func (s *sessionServiceStub) GetResult(context.Context, string) (*models.GameResult, error) {
	return nil, nil
}
func (s *sessionServiceStub) PublishResult(context.Context, string, models.PublishResultRequest) (*models.GameResult, error) {
	return nil, nil
}
func (s *sessionServiceStub) Create(context.Context, string, models.SessionRequest) (*models.Session, error) {
	return &models.Session{ID: strings.Repeat("a", 64)}, nil
}
func (s *sessionServiceStub) Get(context.Context, string) (*models.Session, error) {
	return &models.Session{ID: strings.Repeat("a", 64)}, nil
}
func (s *sessionServiceStub) Guess(context.Context, string, models.Guess) (*models.SessionGuessResult, error) {
	return &models.SessionGuessResult{Correct: true}, nil
}
func (s *sessionServiceStub) Submit(context.Context, string, models.BoardSubmission) (*models.SessionSubmitResult, error) {
	s.submitCalls++
	return s.submitRes, s.submitErr
}
func (s *sessionServiceStub) Facts(_ context.Context, _ string, locale, entityID string) (*models.SessionFactsResponse, error) {
	s.lastLocale = locale
	s.lastEntity = entityID
	return s.factsRes, s.factsErr
}
func (s *sessionServiceStub) PreviewFacts(_ context.Context, _ string, locale, entityID string) (*models.SessionFactsResponse, error) {
	s.lastLocale = locale
	s.lastEntity = entityID
	return s.factsRes, s.factsErr
}
func (s *sessionServiceStub) Review(context.Context, string) (*models.SessionReviewResponse, error) {
	return s.reviewRes, s.reviewErr
}
func (s *sessionServiceStub) CreateChallenge(context.Context, string, models.ChallengeRequest) (*models.ChallengeBoard, error) {
	return s.challengeRes, s.challengeErr
}
func (s *sessionServiceStub) GetChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error) {
	return s.challengeRes, s.challengeErr
}
func (s *sessionServiceStub) JoinChallenge(context.Context, string, string, models.ChallengeJoinRequest, string) (*models.ChallengeBoard, error) {
	return s.challengeRes, s.challengeErr
}
func (s *sessionServiceStub) StartChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error) {
	return s.challengeRes, s.challengeErr
}
func (s *sessionServiceStub) RematchChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error) {
	return s.challengeRes, s.challengeErr
}
func (s *sessionServiceStub) UpdateChallengeProgress(context.Context, string, string, string, int) error {
	return s.challengeErr
}
func (s *sessionServiceStub) CreateLeague(_ context.Context, _ string, _ models.LeagueCreateRequest, playerKey string) (*models.League, error) {
	s.lastPlayer = playerKey
	return s.leagueRes, s.leagueErr
}
func (s *sessionServiceStub) GetLeague(context.Context, string, string) (*models.League, error) {
	return s.leagueRes, s.leagueErr
}
func (s *sessionServiceStub) JoinLeague(context.Context, string, models.LeagueJoinRequest, string) (*models.League, error) {
	return s.leagueRes, s.leagueErr
}
func (s *sessionServiceStub) RecordFunnelEvent(context.Context, models.FunnelEventRequest) error {
	return s.metricsErr
}
func (s *sessionServiceStub) CreateBackup(context.Context, models.BackupPayload) (*models.BackupCreated, error) {
	return s.backupCreated, s.backupErr
}
func (s *sessionServiceStub) GetBackup(context.Context, string) (*models.BackupRecord, error) {
	return s.backupRecord, s.backupErr
}

func TestSessionHandlerRejectsNonJSONContentTypeAndOversizedBody(t *testing.T) {
	stub := &sessionServiceStub{}
	h := NewSessionHandler(stub)

	req := httptest.NewRequest(http.MethodPost, "/sessions/abc/submit", strings.NewReader(`{"matrix":[["BRA","ARG","URY"],["CHL","PER","COL"],["ECU","BOL","PRY"]]}`))
	req.Header.Set("Content-Type", "text/plain")
	res := httptest.NewRecorder()
	h.Submit(res, req)
	if res.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("esperava 415, recebeu %d: %s", res.Code, res.Body.String())
	}

	body := `{"matrix":[["BRA","ARG","URY"],["CHL","PER","COL"],["ECU","BOL","PRY"]]}` + strings.Repeat(" ", maxJSONBodyBytes)
	req = httptest.NewRequest(http.MethodPost, "/sessions/abc/submit", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.Submit(res, req)
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "excede o limite") {
		t.Fatalf("esperava 400 limite excedido, recebeu %d: %s", res.Code, res.Body.String())
	}
	if stub.submitCalls != 0 {
		t.Fatalf("não deveria chamar Submit, chamou %d vezes", stub.submitCalls)
	}
}

func TestSessionHandlerSubmitReturnsResultAndMapsConflict(t *testing.T) {
	stub := &sessionServiceStub{
		submitRes: &models.SessionSubmitResult{
			Won:         false,
			CellResults: []bool{true, false, true, true, true, true, true, true, true},
			Session:     &models.Session{ID: strings.Repeat("a", 64), Finished: true, Won: false},
		},
	}
	h := NewSessionHandler(stub)
	req := httptest.NewRequest(http.MethodPost, "/sessions/"+strings.Repeat("a", 64)+"/submit",
		strings.NewReader(`{"matrix":[["BRA","ARG","URY"],["CHL","PER","COL"],["ECU","BOL","PRY"]]}`))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	res := httptest.NewRecorder()
	h.Submit(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d: %s", res.Code, res.Body.String())
	}
	var got models.SessionSubmitResult
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || got.Won || len(got.CellResults) != 9 {
		t.Fatalf("resposta inesperada: %+v %v", got, err)
	}

	stub.submitErr = engine.ErrSessionFinished
	req = httptest.NewRequest(http.MethodPost, "/sessions/"+strings.Repeat("a", 64)+"/submit",
		strings.NewReader(`{"matrix":[["BRA","ARG","URY"],["CHL","PER","COL"],["ECU","BOL","PRY"]]}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.Submit(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("esperava 409, recebeu %d: %s", res.Code, res.Body.String())
	}
}

func TestNilHandlersReturnServiceUnavailableWithoutPanicking(t *testing.T) {
	sessionHandler := NewSessionHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/sessions/abc", nil)
	res := httptest.NewRecorder()
	sessionHandler.Get(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava 503 em SessionHandler nil, recebeu %d", res.Code)
	}

	rankingHandler := NewRankingHandler(nil)
	req = httptest.NewRequest(http.MethodGet, "/themes/geography/daily/today/leaderboard", nil)
	res = httptest.NewRecorder()
	rankingHandler.Leaderboard(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperava 503 em RankingHandler nil, recebeu %d", res.Code)
	}
}

func TestSessionHandlerFactsReturnsPayloadAndMapsConflict(t *testing.T) {
	stub := &sessionServiceStub{
		factsRes: &models.SessionFactsResponse{
			Theme:  "geography",
			Locale: "pt-BR",
			Facts: map[string][]models.EntityFact{
				"BRA": {{ID: 1, EntityID: "BRA", Category: "capital", FactText: "Brasília é a capital.", Source: "derived"}},
			},
		},
	}
	h := NewSessionHandler(stub)
	req := httptest.NewRequest(http.MethodGet, "/sessions/"+strings.Repeat("a", 64)+"/facts?locale=pt-BR&entity_id=BRA", nil)
	res := httptest.NewRecorder()
	h.Facts(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d: %s", res.Code, res.Body.String())
	}
	if stub.lastLocale != "pt-BR" || stub.lastEntity != "BRA" {
		t.Fatalf("parâmetros inesperados: locale=%q entity=%q", stub.lastLocale, stub.lastEntity)
	}
	var got models.SessionFactsResponse
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || len(got.Facts["BRA"]) != 1 {
		t.Fatalf("resposta inesperada: %+v %v", got, err)
	}

	stub.factsErr = gameplay.ErrFactsNotReady
	res = httptest.NewRecorder()
	h.Facts(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("esperava 409, recebeu %d: %s", res.Code, res.Body.String())
	}
}

func TestSessionHandlerReviewAndChallenges(t *testing.T) {
	stub := &sessionServiceStub{
		reviewRes: &models.SessionReviewResponse{
			Theme:    "geography",
			Modality: "daily",
			Examples: [][]string{{"ARG"}, {"PER"}, {"ECU"}, {"FRA"}, {"ESP"}, {"PRT"}, {"JPN"}, {"AUS"}, {"CAN"}},
		},
		challengeRes: &models.ChallengeBoard{
			Code:       "ABCD2345",
			Theme:      "geography",
			Difficulty: "any",
		},
	}
	h := NewSessionHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/sessions/"+strings.Repeat("a", 64)+"/review", nil)
	res := httptest.NewRecorder()
	h.Review(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200 em Review, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.reviewErr = gameplay.ErrReviewNotReady
	res = httptest.NewRecorder()
	h.Review(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("esperava 409 em Review não pronto, recebeu %d", res.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/themes/geography/challenges", strings.NewReader(`{"difficulty":"medium"}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.CreateChallenge(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("esperava 201 em CreateChallenge, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.challengeErr = gameplay.ErrChallengeNotFound
	req = httptest.NewRequest(http.MethodGet, "/themes/geography/challenges/ZZZZ9999", nil)
	res = httptest.NewRecorder()
	h.GetChallenge(res, req)
	if res.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 em desafio inexistente, recebeu %d", res.Code)
	}

	stub.challengeErr = nil
	req = httptest.NewRequest(http.MethodPost, "/themes/geography/challenges/ABCD2345/join", strings.NewReader(`{"player_name":"Lucas"}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.JoinChallenge(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200 em JoinChallenge, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.challengeErr = gameplay.ErrChallengeNeedsPlayers
	req = httptest.NewRequest(http.MethodPost, "/themes/geography/challenges/ABCD2345/start", nil)
	res = httptest.NewRecorder()
	h.StartChallenge(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("esperava 409 em StartChallenge sem 2 jogadores, recebeu %d", res.Code)
	}

	stub.challengeErr = nil
	req = httptest.NewRequest(http.MethodPost, "/challenges/ABCD2345/progress", strings.NewReader(`{"filled_count":4}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.UpdateChallengeProgress(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200 em UpdateChallengeProgress, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.factsRes = &models.SessionFactsResponse{
		Theme:  "geography",
		Locale: "pt-BR",
		Facts:  map[string][]models.EntityFact{"BRA": {{ID: 2, EntityID: "BRA", Category: "nature", FactText: "Amazon.", Source: "curated"}}},
	}
	req = httptest.NewRequest(http.MethodGet, "/sessions/"+strings.Repeat("a", 64)+"/preview-facts?locale=pt-BR&entity_id=BRA", nil)
	res = httptest.NewRecorder()
	h.PreviewFacts(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200 em PreviewFacts, recebeu %d: %s", res.Code, res.Body.String())
	}
}

func TestSessionHandlerBackups(t *testing.T) {
	stub := &sessionServiceStub{
		backupCreated: &models.BackupCreated{Code: "ABCD2345"},
		backupRecord: &models.BackupRecord{
			Code:     "ABCD2345",
			Passport: map[string]models.BackupPassportEntry{"BRA": {FirstAt: "2026-12-10", Count: 2}},
			History:  []models.BackupGame{},
		},
	}
	h := NewSessionHandler(stub)

	req := httptest.NewRequest(http.MethodPost, "/backups", strings.NewReader(`{"passport":{"BRA":{"firstAt":"2026-12-10","count":2}},"history":[]}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.CreateBackup(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("esperava 201 em CreateBackup, recebeu %d: %s", res.Code, res.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/backups", strings.NewReader(`{"passport":{},"history":[],"extra":true}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.CreateBackup(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para campo extra em CreateBackup, recebeu %d", res.Code)
	}

	big := `{"passport":{},"history":[]}` + strings.Repeat(" ", maxBackupBodyBytes)
	req = httptest.NewRequest(http.MethodPost, "/backups", strings.NewReader(big))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.CreateBackup(res, req)
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "65536") {
		t.Fatalf("esperava 400 citando limite de 65536 bytes, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.backupErr = gameplay.ErrInvalidBackup
	req = httptest.NewRequest(http.MethodPost, "/backups", strings.NewReader(`{"passport":{},"history":[]}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.CreateBackup(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 em ErrInvalidBackup, recebeu %d", res.Code)
	}

	stub.backupErr = nil
	req = httptest.NewRequest(http.MethodGet, "/backups/ABCD2345", nil)
	res = httptest.NewRecorder()
	h.GetBackup(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GetBackup, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.backupErr = gameplay.ErrBackupNotFound
	req = httptest.NewRequest(http.MethodGet, "/backups/ZZZZ9999", nil)
	res = httptest.NewRecorder()
	h.GetBackup(res, req)
	if res.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 em GetBackup inexistente, recebeu %d", res.Code)
	}
}

func TestSessionHandlerRematchLeaguesAndMetrics(t *testing.T) {
	stub := &sessionServiceStub{
		challengeRes: &models.ChallengeBoard{Code: "REMATCH1", Theme: "geography", Difficulty: "easy", Status: "waiting"},
		leagueRes:    &models.League{Code: "LEAG2345", Name: "Geo Club", Theme: "geography", Joined: true},
	}
	h := NewSessionHandler(stub)

	req := httptest.NewRequest(http.MethodPost, "/challenges/ABCD2345/rematch", nil)
	res := httptest.NewRecorder()
	h.RematchChallenge(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("esperava 200 em RematchChallenge, recebeu %d: %s", res.Code, res.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/themes/geography/leagues", strings.NewReader(`{"name":"Geo Club","player_name":"Lucas"}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.CreateLeague(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("esperava 201 em CreateLeague, recebeu %d: %s", res.Code, res.Body.String())
	}
	if stub.lastPlayer != "" {
		t.Fatalf("requisição sem identificador não deveria ter jogador, recebeu %q", stub.lastPlayer)
	}

	// The raw token never leaves the handler, and an offensive name is told apart.
	token := strings.Repeat("a", 64)
	stub.leagueErr = gameplay.ErrOffensiveName
	req = httptest.NewRequest(http.MethodPost, "/themes/geography/leagues", strings.NewReader(`{"name":"Geo Club","player_name":"Lucas"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Player", token)
	res = httptest.NewRecorder()
	h.CreateLeague(res, req)
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("esperava 422 em nome ofensivo, recebeu %d", res.Code)
	}
	if len(stub.lastPlayer) != 64 || stub.lastPlayer == token {
		t.Fatalf("identificador deveria chegar ao serviço apenas como hash, recebeu %q", stub.lastPlayer)
	}

	req = httptest.NewRequest(http.MethodPost, "/metrics/events", strings.NewReader(`{"event":"session_started","theme":"geography","modality":"daily"}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.RecordFunnelEvent(res, req)
	if res.Code != http.StatusAccepted {
		t.Fatalf("esperava 202 em RecordFunnelEvent, recebeu %d: %s", res.Code, res.Body.String())
	}

	stub.metricsErr = gameplay.ErrInvalidFunnelEvent
	req = httptest.NewRequest(http.MethodPost, "/metrics/events", strings.NewReader(`{"event":"bad"}`))
	req.Header.Set("Content-Type", "application/json")
	res = httptest.NewRecorder()
	h.RecordFunnelEvent(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 em evento inválido, recebeu %d", res.Code)
	}
}
