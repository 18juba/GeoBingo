package gameplay

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"time"
)

var (
	ErrInvalidSessionRequest = errors.New("modalidade, data ou dificuldade inválida")
	ErrFactsNotReady         = errors.New("curiosidades disponíveis apenas após acertar a casa no treino ou concluir a partida")
	ErrReviewNotReady        = errors.New("revisão disponível apenas após concluir a partida")
)

type sessionRepository interface {
	CreateSession(context.Context, string, string, *int64, *models.BoardSnapshot) (*models.Session, error)
	CreateChallengeSession(context.Context, string, string, string, *models.BoardSnapshot) (*models.Session, error)
	GetSession(context.Context, string) (*models.Session, error)
	SessionGuess(context.Context, string, models.Guess) (*models.SessionGuessResult, error)
	SessionSubmit(context.Context, string, [][]string) (*models.SessionSubmitResult, error)
	GetSessionResult(context.Context, string) (*models.GameResult, error)
	PublishResult(context.Context, string, string) (*models.GameResult, error)
	PruneSessions(context.Context) (int64, error)
	CreateChallenge(context.Context, string, string, string, *models.BoardSnapshot) (*models.ChallengeBoard, error)
	GetChallenge(context.Context, string, string, string) (*models.ChallengeBoard, *models.BoardSnapshot, error)
	JoinChallenge(context.Context, string, string, string, string) (*models.ChallengeBoard, error)
	StartChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error)
	RematchChallenge(context.Context, string, string, string, *models.BoardSnapshot) (*models.ChallengeBoard, error)
	UpdateChallengeProgress(context.Context, string, string, string, int) error
	CreateLeague(context.Context, string, models.LeagueCreateRequest, string, time.Time) (*models.League, error)
	GetLeague(context.Context, string, string, time.Time) (*models.League, error)
	JoinLeague(context.Context, string, string, string, time.Time) (*models.League, error)
	RecordLeagueResult(context.Context, string, string, string, time.Time) (*models.League, error)
	RecordFunnelEvent(context.Context, models.FunnelEventRequest, time.Time) error
	CreateBackup(context.Context, models.BackupPayload) (*models.BackupCreated, error)
	GetBackup(context.Context, string) (*models.BackupRecord, error)
	GetDailyCellPicks(context.Context, int64) (map[int]map[string]int, error)
}

// Catalog and DailyBoards are read-only ports owned by gameplay.
type Catalog interface {
	LoadCatalog(context.Context, string) (*engine.Catalog, error)
}
type DailyBoards interface {
	GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error)
}
type FactReader interface {
	ListEntityFacts(context.Context, string, string, []string) (map[string][]models.EntityFact, error)
}

type Service struct {
	repo    sessionRepository
	catalog Catalog
	boards  DailyBoards
	clock   game.Clock
	facts   FactReader
}

func NewService(repo sessionRepository, catalog Catalog, boards DailyBoards, clock game.Clock) *Service {
	return &Service{repo: repo, catalog: catalog, boards: boards, clock: clock}
}

func (s *Service) SetFactReader(reader FactReader) {
	s.facts = reader
}
func (s *Service) Create(ctx context.Context, theme string, request models.SessionRequest) (*models.Session, error) {
	mode, err := game.ParseTheme(theme)
	if err != nil {
		return nil, err
	}
	if request.Modality == "" {
		request.Modality = "daily"
	}
	if err := engine.ValidateDifficulty(request.Difficulty); err != nil {
		return nil, err
	}
	if request.Modality == "daily" {
		if (request.Difficulty != "" && request.Difficulty != "any") || request.ChallengeCode != "" {
			return nil, ErrInvalidSessionRequest
		}
		date := s.clock.Today()
		if request.Date != "" {
			date, err = game.ParseDate(request.Date)
			if err != nil {
				return nil, err
			}
		}
		if date.After(s.clock.Today()) {
			return nil, ErrInvalidSessionRequest
		}
		board, err := s.boards.GetDailyBoardByDate(ctx, mode, date)
		if err != nil {
			return nil, err
		}
		session, err := s.repo.CreateSession(ctx, mode, "daily", &board.ID, board.Snapshot)
		if err == nil {
			session.Board.PlayDate = board.PlayDate
		}
		return session, err
	}
	if request.Modality == "challenge" {
		code := normalizeChallengeCode(request.ChallengeCode)
		if code == "" || request.Date != "" || (request.Difficulty != "" && request.Difficulty != "any") {
			return nil, ErrInvalidSessionRequest
		}
		challenge, snapshot, err := s.repo.GetChallenge(ctx, mode, code, request.ParticipantToken)
		if err != nil {
			return nil, err
		}
		if challenge.Status != ChallengeStatusStarted {
			return nil, ErrChallengeNotStarted
		}
		return s.repo.CreateChallengeSession(ctx, mode, challenge.Code, request.ParticipantToken, snapshot)
	}
	if request.Modality != "practice" || request.Date != "" || request.ChallengeCode != "" {
		return nil, ErrInvalidSessionRequest
	}
	catalog, err := s.catalog.LoadCatalog(ctx, mode)
	if err != nil {
		return nil, err
	}
	var seed [8]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return nil, err
	}
	snapshot, err := engine.Generate(ctx, catalog, int64(binary.LittleEndian.Uint64(seed[:])), request.Difficulty, 1000)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateSession(ctx, mode, "practice", nil, snapshot)
}

func (s *Service) CreateChallenge(ctx context.Context, theme string, request models.ChallengeRequest) (*models.ChallengeBoard, error) {
	mode, err := game.ParseTheme(theme)
	if err != nil {
		return nil, err
	}
	difficulty := request.Difficulty
	if difficulty == "" {
		difficulty = "any"
	}
	if err := engine.ValidateDifficulty(difficulty); err != nil {
		return nil, err
	}
	playerName := ""
	if strings.TrimSpace(request.PlayerName) != "" {
		playerName, err = normalizePlayerName(request.PlayerName)
		if err != nil {
			return nil, err
		}
	}
	catalog, err := s.catalog.LoadCatalog(ctx, mode)
	if err != nil {
		return nil, err
	}
	var seed [8]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return nil, err
	}
	snapshot, err := engine.Generate(ctx, catalog, int64(binary.LittleEndian.Uint64(seed[:])), difficulty, 1000)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateChallenge(ctx, mode, difficulty, playerName, snapshot)
}

func parseOptionalTheme(theme string) (string, error) {
	if strings.TrimSpace(theme) == "" {
		return "", nil
	}
	return game.ParseTheme(theme)
}

func (s *Service) GetChallenge(ctx context.Context, theme, code, participantToken string) (*models.ChallengeBoard, error) {
	mode, err := parseOptionalTheme(theme)
	if err != nil {
		return nil, err
	}
	challenge, _, err := s.repo.GetChallenge(ctx, mode, code, participantToken)
	return challenge, err
}

func (s *Service) JoinChallenge(ctx context.Context, theme, code string, request models.ChallengeJoinRequest, existingToken string) (*models.ChallengeBoard, error) {
	mode, err := parseOptionalTheme(theme)
	if err != nil {
		return nil, err
	}
	return s.repo.JoinChallenge(ctx, mode, code, request.PlayerName, existingToken)
}

func (s *Service) StartChallenge(ctx context.Context, theme, code, participantToken string) (*models.ChallengeBoard, error) {
	mode, err := parseOptionalTheme(theme)
	if err != nil {
		return nil, err
	}
	return s.repo.StartChallenge(ctx, mode, code, participantToken)
}

func (s *Service) RematchChallenge(ctx context.Context, theme, code, participantToken string) (*models.ChallengeBoard, error) {
	mode, err := parseOptionalTheme(theme)
	if err != nil {
		return nil, err
	}
	existing, _, err := s.repo.GetChallenge(ctx, mode, code, participantToken)
	if err != nil {
		return nil, err
	}
	if !existing.Joined {
		return nil, ErrChallengeNotMember
	}
	if existing.RematchCode != "" {
		if target, _, err := s.repo.GetChallenge(ctx, mode, existing.RematchCode, participantToken); err == nil {
			if target.Joined {
				return target, nil
			}
			// Fall through to repo RematchChallenge so the opponent joins cleanly in the same tx.
			dummySnap, loadErr := s.generateRematchSnapshot(ctx, existing.Theme, existing.Difficulty)
			if loadErr != nil {
				return nil, loadErr
			}
			return s.repo.RematchChallenge(ctx, mode, code, participantToken, dummySnap)
		}
	}
	snapshot, err := s.generateRematchSnapshot(ctx, existing.Theme, existing.Difficulty)
	if err != nil {
		return nil, err
	}
	return s.repo.RematchChallenge(ctx, mode, code, participantToken, snapshot)
}

func (s *Service) generateRematchSnapshot(ctx context.Context, theme, difficulty string) (*models.BoardSnapshot, error) {
	if difficulty == "" {
		difficulty = "any"
	}
	catalog, err := s.catalog.LoadCatalog(ctx, theme)
	if err != nil {
		return nil, err
	}
	var seed [8]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return nil, err
	}
	return engine.Generate(ctx, catalog, int64(binary.LittleEndian.Uint64(seed[:])), difficulty, 1000)
}

func (s *Service) today() time.Time {
	if s.clock != nil {
		return s.clock.Today()
	}
	return time.Now().UTC()
}

func (s *Service) CreateLeague(ctx context.Context, theme string, request models.LeagueCreateRequest, existingToken string) (*models.League, error) {
	mode, err := game.ParseTheme(theme)
	if err != nil {
		return nil, err
	}
	if _, err := normalizeLeagueName(request.Name); err != nil {
		return nil, err
	}
	if _, err := normalizePlayerName(request.PlayerName); err != nil {
		return nil, err
	}
	kind, start, end, err := resolveLeaguePeriod(request.DurationKind, request.StartDate, request.EndDate, s.today())
	if err != nil {
		return nil, err
	}
	request.DurationKind = kind
	request.StartDate = start.Format("2006-01-02")
	request.EndDate = end.Format("2006-01-02")
	return s.repo.CreateLeague(ctx, mode, request, existingToken, s.today())
}

func (s *Service) GetLeague(ctx context.Context, code, memberToken string) (*models.League, error) {
	return s.repo.GetLeague(ctx, code, memberToken, s.today())
}

func (s *Service) JoinLeague(ctx context.Context, code string, request models.LeagueJoinRequest, existingToken string) (*models.League, error) {
	if _, err := normalizePlayerName(request.PlayerName); err != nil {
		return nil, err
	}
	return s.repo.JoinLeague(ctx, code, request.PlayerName, existingToken, s.today())
}

func (s *Service) RecordLeagueResult(ctx context.Context, code, memberToken string, request models.LeagueRecordRequest) (*models.League, error) {
	return s.repo.RecordLeagueResult(ctx, code, memberToken, strings.TrimSpace(request.SessionID), s.today())
}

func (s *Service) RecordFunnelEvent(ctx context.Context, request models.FunnelEventRequest) error {
	clean, err := normalizeFunnelEvent(request)
	if err != nil {
		return err
	}
	return s.repo.RecordFunnelEvent(ctx, clean, s.today())
}

func (s *Service) UpdateChallengeProgress(ctx context.Context, theme, code, participantToken string, filledCount int) error {
	if filledCount < 0 || filledCount > models.BoardSize*models.BoardSize {
		return ErrInvalidSessionRequest
	}
	mode, err := parseOptionalTheme(theme)
	if err != nil {
		return err
	}
	return s.repo.UpdateChallengeProgress(ctx, mode, code, participantToken, filledCount)
}

func (s *Service) CreateBackup(ctx context.Context, payload models.BackupPayload) (*models.BackupCreated, error) {
	clean, err := validateBackupPayload(payload)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateBackup(ctx, clean)
}

func (s *Service) GetBackup(ctx context.Context, code string) (*models.BackupRecord, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrBackupNotFound
	}
	return s.repo.GetBackup(ctx, normalized)
}

// Review returns valid candidate examples and (for daily boards) answer rarity strictly after a session finishes.
func (s *Service) Review(ctx context.Context, id string) (*models.SessionReviewResponse, error) {
	session, err := s.repo.GetSession(ctx, id)
	if err != nil {
		return nil, err
	}
	if !session.Finished || session.Snapshot == nil {
		return nil, ErrReviewNotReady
	}
	used := make(map[string]bool, models.BoardSize*models.BoardSize)
	for _, row := range session.Matrix {
		for _, val := range row {
			if val != "" {
				used[val] = true
			}
		}
	}
	examples := make([][]string, models.BoardSize*models.BoardSize)
	for i := 0; i < models.BoardSize*models.BoardSize; i++ {
		if i >= len(session.Snapshot.Cells) {
			examples[i] = []string{}
			continue
		}
		own := session.Matrix[i/models.BoardSize][i%models.BoardSize]
		fresh := make([]string, 0, 3)
		fallback := make([]string, 0, 3)
		for _, cand := range session.Snapshot.Cells[i] {
			if cand == own {
				continue
			}
			if !used[cand] {
				if len(fresh) < 3 {
					fresh = append(fresh, cand)
				}
			} else if len(fallback) < 3 {
				fallback = append(fallback, cand)
			}
			if len(fresh) == 3 {
				break
			}
		}
		for _, cand := range fallback {
			if len(fresh) >= 3 {
				break
			}
			fresh = append(fresh, cand)
		}
		examples[i] = fresh
	}

	var rarity []*models.CellRarity
	if session.Modality == "daily" && session.BoardID != nil {
		picksByCell, err := s.repo.GetDailyCellPicks(ctx, *session.BoardID)
		if err != nil {
			return nil, err
		}
		rarity = make([]*models.CellRarity, models.BoardSize*models.BoardSize)
		for i := 0; i < models.BoardSize*models.BoardSize; i++ {
			if i >= len(session.CellResults) || !session.CellResults[i] {
				continue
			}
			entityID := session.Matrix[i/models.BoardSize][i%models.BoardSize]
			if entityID == "" {
				continue
			}
			cellMap := picksByCell[i]
			total := 0
			for _, count := range cellMap {
				total += count
			}
			pickCount := cellMap[entityID]
			if total == 0 || pickCount == 0 {
				pickCount = 1
				total = 1
			}
			pct := int(math.Round(float64(pickCount) * 100.0 / float64(total)))
			if pct < 1 {
				pct = 1
			}
			if pct > 100 {
				pct = 100
			}
			rarity[i] = &models.CellRarity{
				EntityID:   entityID,
				PickCount:  pickCount,
				TotalPicks: total,
				Percentage: pct,
			}
		}
	}

	return &models.SessionReviewResponse{
		Theme:    session.Theme,
		Modality: session.Modality,
		Examples: examples,
		Rarity:   rarity,
	}, nil
}
func (s *Service) Get(ctx context.Context, id string) (*models.Session, error) {
	return s.repo.GetSession(ctx, id)
}
func (s *Service) Guess(ctx context.Context, id string, g models.Guess) (*models.SessionGuessResult, error) {
	if g.Row < 0 || g.Row >= 3 || g.Column < 0 || g.Column >= 3 {
		return nil, game.ErrInvalidCell
	}
	return s.repo.SessionGuess(ctx, id, g)
}
func (s *Service) Submit(ctx context.Context, id string, submission models.BoardSubmission) (*models.SessionSubmitResult, error) {
	if len(submission.Matrix) != models.BoardSize {
		return nil, game.ErrInvalidMatrix
	}
	for _, row := range submission.Matrix {
		if len(row) != models.BoardSize {
			return nil, game.ErrInvalidMatrix
		}
	}
	return s.repo.SessionSubmit(ctx, id, submission.Matrix)
}
func (s *Service) PruneSessions(ctx context.Context) (int64, error) {
	return s.repo.PruneSessions(ctx)
}

func isSupportedFactLocale(locale string) bool {
	switch locale {
	case "pt-BR", "en-US", "es-ES":
		return true
	default:
		return false
	}
}

// Facts exposes approved educational facts strictly for already-validated answers
// (locked practice cells or finished sessions).
func (s *Service) Facts(ctx context.Context, id, locale, entityID string) (*models.SessionFactsResponse, error) {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		locale = "pt-BR"
	}
	if !isSupportedFactLocale(locale) {
		return nil, ErrInvalidSessionRequest
	}
	session, err := s.repo.GetSession(ctx, id)
	if err != nil {
		return nil, err
	}
	if !session.Finished && session.Modality != "practice" {
		return nil, ErrFactsNotReady
	}
	allowed := make([]string, 0, models.BoardSize*models.BoardSize)
	allowedSet := make(map[string]string, models.BoardSize*models.BoardSize)
	useResults := session.Finished && !session.Won && len(session.CellResults) == models.BoardSize*models.BoardSize
	for r, row := range session.Matrix {
		for c, val := range row {
			if val == "" {
				continue
			}
			if useResults && !session.CellResults[r*models.BoardSize+c] {
				continue
			}
			lower := strings.ToLower(val)
			if _, exists := allowedSet[lower]; exists {
				continue
			}
			allowedSet[lower] = val
			allowed = append(allowed, val)
		}
	}
	entityID = strings.TrimSpace(entityID)
	if entityID != "" {
		canonical, ok := allowedSet[strings.ToLower(entityID)]
		if !ok {
			return nil, ErrFactsNotReady
		}
		allowed = []string{canonical}
	}
	facts := map[string][]models.EntityFact{}
	if s.facts != nil && len(allowed) > 0 {
		facts, err = s.facts.ListEntityFacts(ctx, session.Theme, locale, allowed)
		if err != nil {
			return nil, err
		}
		if facts == nil {
			facts = map[string][]models.EntityFact{}
		}
	}
	return &models.SessionFactsResponse{
		Theme:  session.Theme,
		Locale: locale,
		Facts:  facts,
	}, nil
}
