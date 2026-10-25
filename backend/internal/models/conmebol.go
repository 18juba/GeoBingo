package models

import "encoding/json"

type FootballScore = BrasileiraoScore
type ConmebolDataset struct {
	Metadata json.RawMessage  `json:"metadata"`
	Clubs    []ConmebolClub   `json:"clubs"`
	Seasons  []ConmebolSeason `json:"seasons"`
	Matches  []ConmebolMatch  `json:"matches"`
}
type ConmebolClub struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Country string   `json:"country"`
	Aliases []string `json:"aliases"`
}
type ConmebolSeason struct {
	Year                      int      `json:"year"`
	Competition               string   `json:"competition"`
	Coverage                  string   `json:"coverage"`
	SourceFile                *string  `json:"source_file"`
	Matches                   int      `json:"matches"`
	Teams                     int      `json:"teams"`
	UnknownParticipantMatches int      `json:"unknown_participant_matches"`
	ReviewMatches             int      `json:"review_matches"`
	Finished                  int      `json:"finished"`
	Awarded                   int      `json:"awarded"`
	Pending                   int      `json:"pending"`
	Postponed                 int      `json:"postponed"`
	Cancelled                 int      `json:"cancelled"`
	ScheduleComplete          bool     `json:"schedule_complete"`
	ResultsComplete           bool     `json:"results_complete"`
	Warnings                  []string `json:"warnings"`
}
type ConmebolStage struct {
	Key      string  `json:"key"`
	Kind     string  `json:"kind"`
	Label    string  `json:"label"`
	Group    *string `json:"group"`
	Round    *int    `json:"round"`
	Matchday *int    `json:"matchday"`
}
type ConmebolMatch struct {
	ID              string        `json:"id"`
	Season          int           `json:"season"`
	Competition     string        `json:"competition"`
	Stage           ConmebolStage `json:"stage"`
	Date            string        `json:"date"`
	Time            *string       `json:"time"`
	HomeClubID      *string       `json:"home_club_id"`
	AwayClubID      *string       `json:"away_club_id"`
	HomePlaceholder *string       `json:"home_placeholder"`
	AwayPlaceholder *string       `json:"away_placeholder"`
	Status          string        `json:"status"`
	Score           struct {
		FullTime       *FootballScore `json:"full_time"`
		HalfTime       *FootballScore `json:"half_time"`
		RegulationTime *FootballScore `json:"regulation_time"`
		AfterExtraTime *FootballScore `json:"after_extra_time"`
		Penalties      *FootballScore `json:"penalties"`
	} `json:"score"`
	WinnerClubID        *string  `json:"winner_club_id"`
	PenaltyWinnerClubID *string  `json:"penalty_winner_club_id"`
	CountsAsWin         *bool    `json:"counts_as_win"`
	QualityIssues       []string `json:"quality_issues"`
	Source              struct {
		File string `json:"file"`
		Line int    `json:"line"`
		Text string `json:"text"`
	} `json:"source"`
}
