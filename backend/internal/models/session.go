package models

import "time"

type Session struct {
	BoardDate     *time.Time     `json:"-"`
	ID            string         `json:"id"`
	Theme         string         `json:"theme"`
	Modality      string         `json:"modality"`
	ChallengeCode string         `json:"challenge_code,omitempty"`
	BoardID       *int64         `json:"-"`
	Board         *DailyBoard    `json:"board"`
	Snapshot      *BoardSnapshot `json:"-"`
	Matrix        [][]string     `json:"matrix"`
	Attempts      int            `json:"attempts"`
	Won           bool           `json:"won"`
	Finished      bool           `json:"finished"`
	CellResults   []bool         `json:"cell_results,omitempty"`
	StartedAt     time.Time      `json:"started_at"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	DurationMS    int64          `json:"duration_ms"`
	CreatedAt     time.Time      `json:"created_at"`
	ExpiresAt     time.Time      `json:"expires_at"`
}

func (s *Session) ApplySnapshot() {
	s.Board = &DailyBoard{Theme: s.Theme, Modality: s.Modality, Snapshot: s.Snapshot}
	if s.BoardID != nil {
		s.Board.ID = *s.BoardID
	}
	s.Board.ApplySnapshot()
	if s.BoardDate != nil {
		s.Board.PlayDate = *s.BoardDate
	}
}

type SessionRequest struct {
	Modality      string `json:"modality"`
	Date          string `json:"date,omitempty"`
	Difficulty    string `json:"difficulty,omitempty"`
	ChallengeCode string `json:"challenge_code,omitempty"`
}

type ChallengeRequest struct {
	Difficulty string `json:"difficulty,omitempty"`
}

type ChallengeBoard struct {
	Code       string      `json:"code"`
	Theme      string      `json:"theme"`
	Difficulty string      `json:"difficulty"`
	Board      *DailyBoard `json:"board"`
	ExpiresAt  time.Time   `json:"expires_at"`
}

type CellRarity struct {
	EntityID   string `json:"entity_id"`
	PickCount  int    `json:"pick_count"`
	TotalPicks int    `json:"total_picks"`
	Percentage int    `json:"percentage"`
}

type SessionReviewResponse struct {
	Theme    string        `json:"theme"`
	Modality string        `json:"modality"`
	Examples [][]string    `json:"examples"`
	Rarity   []*CellRarity `json:"rarity,omitempty"`
}
type SessionGuessResult struct {
	Correct bool     `json:"correct"`
	Reason  string   `json:"reason,omitempty"`
	Session *Session `json:"session"`
}

type SessionSubmitResult struct {
	Won         bool     `json:"won"`
	CellResults []bool   `json:"cell_results"`
	Session     *Session `json:"session"`
}
