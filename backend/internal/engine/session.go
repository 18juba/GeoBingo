package engine

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"errors"
)

var (
	ErrDuplicateAnswer = errors.New("respostas duplicadas não são permitidas")
	ErrSessionFinished = errors.New("a partida já foi encerrada")
	ErrSessionConflict = errors.New("a cartela enviada diverge das respostas já registradas")
)

func allCellsTrue() []bool {
	return []bool{true, true, true, true, true, true, true, true, true}
}

// EvaluateMatrix validates a complete 3x3 matrix against a frozen board snapshot.
func EvaluateMatrix(snapshot *models.BoardSnapshot, matrix [][]string) ([]bool, bool, error) {
	if len(matrix) != models.BoardSize {
		return nil, false, game.ErrInvalidMatrix
	}
	results := make([]bool, models.BoardSize*models.BoardSize)
	used := make(map[string]bool, models.BoardSize*models.BoardSize)
	won := true
	for r := 0; r < models.BoardSize; r++ {
		if len(matrix[r]) != models.BoardSize {
			return nil, false, game.ErrInvalidMatrix
		}
		for c := 0; c < models.BoardSize; c++ {
			answer := matrix[r][c]
			correct, err := Match(snapshot, r, c, answer)
			if err != nil {
				return nil, false, err
			}
			if snapshot.Rules.UniqueAnswers && used[answer] {
				correct = false
			} else {
				used[answer] = true
			}
			results[r*models.BoardSize+c] = correct
			if !correct {
				won = false
			}
		}
	}
	return results, won, nil
}

// ApplyGuess updates in-memory progress; the caller must serialize and persist it.
// changed distinguishes attempts from finished/occupied no-ops.
func ApplyGuess(session *models.Session, g models.Guess, answer string) (*models.SessionGuessResult, bool, error) {
	correct, err := Match(session.Snapshot, g.Row, g.Column, answer)
	if err != nil {
		return nil, false, err
	}
	result := &models.SessionGuessResult{Session: session}
	if session.Won || session.Finished || session.CompletedAt != nil {
		result.Reason = "finished"
		return result, false, nil
	}
	if session.Matrix[g.Row][g.Column] != "" {
		result.Reason = "occupied"
		return result, false, nil
	}
	session.Attempts++
	if session.Snapshot.Rules.UniqueAnswers {
		for _, row := range session.Matrix {
			for _, used := range row {
				if used == answer {
					correct = false
					result.Reason = "repeated"
				}
			}
		}
	}
	result.Correct = correct
	if correct {
		session.Matrix[g.Row][g.Column] = answer
	} else if result.Reason == "" {
		result.Reason = "incorrect"
	}
	session.Won = true
	for _, row := range session.Matrix {
		for _, cell := range row {
			if cell == "" {
				session.Won = false
			}
		}
	}
	if session.Won {
		session.Finished = true
		session.CellResults = allCellsTrue()
	}

	return result, true, nil
}

// ApplySubmission atomically evaluates a full 3x3 board and permanently closes the session.
func ApplySubmission(session *models.Session, matrix [][]string) (*models.SessionSubmitResult, error) {
	if session == nil || session.Snapshot == nil {
		return nil, errors.New("sessão inválida")
	}
	if session.Won || session.Finished || session.CompletedAt != nil {
		return nil, ErrSessionFinished
	}
	if len(matrix) != models.BoardSize {
		return nil, game.ErrInvalidMatrix
	}
	seen := make(map[string]bool, models.BoardSize*models.BoardSize)
	copied := make([][]string, models.BoardSize)
	newAttempts := 0
	for r := 0; r < models.BoardSize; r++ {
		if len(matrix[r]) != models.BoardSize {
			return nil, game.ErrInvalidMatrix
		}
		copied[r] = make([]string, models.BoardSize)
		for c := 0; c < models.BoardSize; c++ {
			answer := matrix[r][c]
			if session.Snapshot.Rules.UniqueAnswers {
				if seen[answer] {
					return nil, ErrDuplicateAnswer
				}
				seen[answer] = true
			}
			if recorded := session.Matrix[r][c]; recorded != "" {
				if recorded != answer {
					return nil, ErrSessionConflict
				}
			} else {
				newAttempts++
			}
			copied[r][c] = answer
		}
	}
	cellResults, won, err := EvaluateMatrix(session.Snapshot, copied)
	if err != nil {
		return nil, err
	}
	session.Matrix = copied
	session.Attempts += newAttempts
	session.Won = won
	session.Finished = true
	session.CellResults = cellResults
	return &models.SessionSubmitResult{
		Won:         won,
		CellResults: cellResults,
		Session:     session,
	}, nil
}
