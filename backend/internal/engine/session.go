package engine

import "GeoBingo/internal/models"

// ApplyGuess updates in-memory progress; the caller must serialize and persist it.
// changed distinguishes attempts from finished/occupied no-ops.
func ApplyGuess(session *models.Session, g models.Guess, answer string) (*models.SessionGuessResult, bool, error) {
	correct, err := Match(session.Snapshot, g.Row, g.Column, answer)
	if err != nil {
		return nil, false, err
	}
	result := &models.SessionGuessResult{Session: session}
	if session.Won {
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

	return result, true, nil
}
