package gameplay

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"time"
)

var ErrInvalidSessionRequest = errors.New("modalidade, data ou dificuldade inválida")

type sessionRepository interface {
	CreateSession(context.Context, string, string, *int64, *models.BoardSnapshot) (*models.Session, error)
	GetSession(context.Context, string) (*models.Session, error)
	SessionGuess(context.Context, string, models.Guess) (*models.SessionGuessResult, error)
	SessionSubmit(context.Context, string, [][]string) (*models.SessionSubmitResult, error)
	GetSessionResult(context.Context, string) (*models.GameResult, error)
	PublishResult(context.Context, string, string) (*models.GameResult, error)
	PruneSessions(context.Context) (int64, error)
}

// Catalog and DailyBoards are read-only ports owned by gameplay.
type Catalog interface {
	LoadCatalog(context.Context, string) (*engine.Catalog, error)
}
type DailyBoards interface {
	GetDailyBoardByDate(context.Context, string, time.Time) (*models.DailyBoard, error)
}

type Service struct {
	repo    sessionRepository
	catalog Catalog
	boards  DailyBoards
	clock   game.Clock
}

func NewService(repo sessionRepository, catalog Catalog, boards DailyBoards, clock game.Clock) *Service {
	return &Service{repo: repo, catalog: catalog, boards: boards, clock: clock}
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
		if request.Difficulty != "" && request.Difficulty != "any" {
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
	if request.Modality != "practice" || request.Date != "" {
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
