package models

import "time"

type Session struct {
	BoardDate     *time.Time     `json:"-"`
	ID            string         `json:"id"`
	Theme         string         `json:"theme"`
	Modality      string         `json:"modality"`
	ChallengeCode string         `json:"challenge_code,omitempty"`
	BoardID       *int64         `json:"-"`
	PlayerKey     string         `json:"-"`
	Official      bool           `json:"official"`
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
	Modality         string `json:"modality"`
	Date             string `json:"date,omitempty"`
	Difficulty       string `json:"difficulty,omitempty"`
	ChallengeCode    string `json:"challenge_code,omitempty"`
	ParticipantToken string `json:"-"`
	PlayerKey        string `json:"-"`
}

type ChallengeRequest struct {
	Difficulty string `json:"difficulty,omitempty"`
	PlayerName string `json:"player_name,omitempty"`
}

type ChallengeJoinRequest struct {
	PlayerName string `json:"player_name"`
}

type ChallengeProgressRequest struct {
	FilledCount int `json:"filled_count"`
}

type ChallengeParticipant struct {
	ID           int64     `json:"id"`
	PlayerName   string    `json:"player_name"`
	IsHost       bool      `json:"is_host"`
	IsSelf       bool      `json:"is_self"`
	JoinedAt     time.Time `json:"joined_at"`
	FilledCount  int       `json:"filled_count"`
	Finished     bool      `json:"finished"`
	Won          *bool     `json:"won,omitempty"`
	CorrectCount *int      `json:"correct_count,omitempty"`
	DurationMS   *int64    `json:"duration_ms,omitempty"`
}

type ChallengeBoard struct {
	Code             string                 `json:"code"`
	Theme            string                 `json:"theme"`
	Difficulty       string                 `json:"difficulty"`
	Status           string                 `json:"status"`
	RematchCode      string                 `json:"rematch_code,omitempty"`
	StartedAt        *time.Time             `json:"started_at,omitempty"`
	Board            *DailyBoard            `json:"board,omitempty"`
	Participants     []ChallengeParticipant `json:"participants"`
	Joined           bool                   `json:"joined"`
	ParticipantToken string                 `json:"participant_token,omitempty"`
	ExpiresAt        time.Time              `json:"expires_at"`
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
	// BetterThan is the share of today's other players with a worse result.
	BetterThan *int `json:"better_than,omitempty"`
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
