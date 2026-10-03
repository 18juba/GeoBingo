package service

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
)

var ErrInvalidSessionRequest = errors.New("modalidade, data ou dificuldade inválida")

type SessionService struct {
	repo   *repository.GameRepository
	boards *BoardService
}

func NewSessionService(repo *repository.GameRepository, boards *BoardService) *SessionService {
	return &SessionService{repo, boards}
}
func (s *SessionService) Create(ctx context.Context, theme string, request models.SessionRequest) (*models.Session, error) {
	mode, err := parseTheme(theme)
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
		date := s.boards.currentDate()
		if request.Date != "" {
			date, err = parseDate(request.Date)
			if err != nil {
				return nil, err
			}
		}
		if date.After(s.boards.currentDate()) {
			return nil, ErrInvalidSessionRequest
		}
		board, err := s.repo.GetDailyBoardByDate(ctx, mode, date)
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
	catalog, err := s.repo.LoadCatalog(ctx, mode)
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
func (s *SessionService) Get(ctx context.Context, id string) (*models.Session, error) {
	return s.repo.GetSession(ctx, id)
}
func (s *SessionService) Guess(ctx context.Context, id string, g models.Guess) (*models.SessionGuessResult, error) {
	if g.Row < 0 || g.Row >= 3 || g.Column < 0 || g.Column >= 3 {
		return nil, ErrInvalidCell
	}
	result, err := s.repo.SessionGuess(ctx, id, g)
	if err != nil {
		return nil, err
	}
	if s.boards != nil && s.boards.metrics != nil {
		outcome := result.Reason
		if outcome == "" {
			if result.Correct {
				outcome = "correct"
			} else {
				outcome = "incorrect"
			}
		}
		s.boards.metrics.ObserveGuess(result.Session.Theme, outcome)
	}
	return result, nil
}
