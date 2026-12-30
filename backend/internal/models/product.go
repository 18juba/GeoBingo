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

type LeagueMemberResult struct {
	PlayDate   string `json:"play_date"`
	Difficulty string `json:"difficulty"`
	Correct    int    `json:"correct"`
	DurationMS int64  `json:"duration_ms"`
}

// LeagueStanding adds up one point per correct cell in each daily board.
type LeagueStanding struct {
	ID          int64                `json:"id"`
	PlayerName  string               `json:"player_name"`
	IsSelf      bool                 `json:"is_self"`
	Points      int                  `json:"points"`
	Wins        int                  `json:"wins"`
	AvgDuration *int64               `json:"avg_duration_ms,omitempty"`
	Results     []LeagueMemberResult `json:"results"`
}

type League struct {
	Code         string           `json:"code"`
	Name         string           `json:"name"`
	Theme        string           `json:"theme"`
	DurationKind string           `json:"duration_kind"`
	WindowStart  string           `json:"window_start"`
	WindowEnd    string           `json:"window_end"`
	Joined       bool             `json:"joined"`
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

// RetentionRow describes one day of anonymous players. Return rates stay null
// until enough days have passed to measure them.
type RetentionRow struct {
	Date      string   `json:"date"`
	Active    int64    `json:"active"`
	New       int64    `json:"new"`
	Returning int64    `json:"returning"`
	Day1      *float64 `json:"day1_percent"`
	Day7      *float64 `json:"day7_percent"`
	Day30     *float64 `json:"day30_percent"`
}

type ReminderRequest struct {
	Endpoint string `json:"endpoint"`
	HourUTC  int    `json:"hour_utc"`
}
