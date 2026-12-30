package models

import "time"

type AchievementsRequest struct {
	IDs []string `json:"ids"`
}

// GroupAchievement exposes only aggregate progress counts, never member country IDs.
type GroupAchievement struct {
	Slug      string `json:"slug"`
	Label     string `json:"label"`
	Unlocked  int    `json:"unlocked"`
	Total     int    `json:"total"`
	Completed bool   `json:"completed"`
}

type AchievementsResponse struct {
	Theme  string             `json:"theme"`
	Groups []GroupAchievement `json:"groups"`
}

type LeagueCreateRequest struct {
	Name         string `json:"name"`
	PlayerName   string `json:"player_name"`
	DurationKind string `json:"duration_kind,omitempty"`
	StartDate    string `json:"start_date,omitempty"`
	EndDate      string `json:"end_date,omitempty"`
}

type LeagueJoinRequest struct {
	PlayerName string `json:"player_name"`
}

type LeagueRecordRequest struct {
	SessionID string `json:"session_id"`
}

type LeagueMemberResult struct {
	PlayDate   string `json:"play_date"`
	Difficulty string `json:"difficulty"`
	DurationMS int64  `json:"duration_ms"`
}

type LeagueStanding struct {
	ID           int64                `json:"id"`
	PlayerName   string               `json:"player_name"`
	IsSelf       bool                 `json:"is_self"`
	Wins         int                  `json:"wins"`
	BestDuration *int64               `json:"best_duration_ms,omitempty"`
	AvgDuration  *int64               `json:"avg_duration_ms,omitempty"`
	LastPlayDate string               `json:"last_play_date,omitempty"`
	Results      []LeagueMemberResult `json:"results"`
}

type League struct {
	Code         string           `json:"code"`
	Name         string           `json:"name"`
	Theme        string           `json:"theme"`
	DurationKind string           `json:"duration_kind"`
	WindowStart  string           `json:"window_start"`
	WindowEnd    string           `json:"window_end"`
	Joined       bool             `json:"joined"`
	MemberToken  string           `json:"member_token,omitempty"`
	Standings    []LeagueStanding `json:"standings"`
	CreatedAt    time.Time        `json:"created_at"`
}

type FunnelEventRequest struct {
	Event    string `json:"event"`
	Theme    string `json:"theme,omitempty"`
	Modality string `json:"modality,omitempty"`
}

type FunnelMetricRow struct {
	Date     string `json:"date"`
	Event    string `json:"event"`
	Theme    string `json:"theme"`
	Modality string `json:"modality"`
	Count    int64  `json:"count"`
}
