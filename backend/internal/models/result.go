package models

import "time"

type GameResult struct {
	ID           int64      `json:"id"`
	Theme        string     `json:"theme"`
	Modality     string     `json:"modality"`
	PlayDate     *time.Time `json:"play_date,omitempty"`
	StartedAt    time.Time  `json:"started_at"`
	CompletedAt  time.Time  `json:"completed_at"`
	DurationMS   int64      `json:"duration_ms"`
	Attempts     int        `json:"attempts"`
	Official     bool       `json:"official"`
	Won          bool       `json:"won"`
	CorrectCount int        `json:"correct_count"`
	PlayerName   *string    `json:"player_name,omitempty"`
}
type PublishResultRequest struct {
	PlayerName string `json:"player_name"`
}
type LeaderboardEntry struct {
	Position    int64     `json:"position"`
	ResultID    int64     `json:"result_id"`
	PlayerName  string    `json:"player_name"`
	DurationMS  int64     `json:"duration_ms"`
	Attempts    int       `json:"attempts"`
	CompletedAt time.Time `json:"completed_at"`
}
type Leaderboard struct {
	Theme   string             `json:"theme"`
	Date    string             `json:"date"`
	Total   int64              `json:"total"`
	Entries []LeaderboardEntry `json:"entries"`
}
