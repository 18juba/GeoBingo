package models

import (
	"encoding/json"
	"fmt"
)

// Brasileirão is a data import only; it does not register a playable domain.
type BrasileiraoDataset struct {
	Metadata json.RawMessage     `json:"metadata"`
	Clubs    []BrasileiraoClub   `json:"clubs"`
	Seasons  []BrasileiraoSeason `json:"seasons"`
	Matches  []BrasileiraoMatch  `json:"matches"`
}

type BrasileiraoClub struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
}

type BrasileiraoSeason struct {
	Year             int      `json:"year"`
	Division         string   `json:"division"`
	Coverage         string   `json:"coverage"`
	SourceFile       *string  `json:"source_file"`
	Matches          int      `json:"matches"`
	Teams            int      `json:"teams"`
	Finished         int      `json:"finished"`
	Awarded          int      `json:"awarded"`
	Pending          int      `json:"pending"`
	Postponed        int      `json:"postponed"`
	Cancelled        int      `json:"cancelled"`
	ScheduleComplete bool     `json:"schedule_complete"`
	ResultsComplete  bool     `json:"results_complete"`
	Warnings         []string `json:"warnings"`
}

type BrasileiraoScore struct {
	Home int `json:"home"`
	Away int `json:"away"`
}

func (score *BrasileiraoScore) UnmarshalJSON(raw []byte) error {
	var fields struct {
		Home *int `json:"home"`
		Away *int `json:"away"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if fields.Home == nil || fields.Away == nil {
		return fmt.Errorf("placar exige home e away inteiros; ausência não é zero")
	}
	score.Home, score.Away = *fields.Home, *fields.Away
	return nil
}

type BrasileiraoMatch struct {
	ID           string  `json:"id"`
	Season       int     `json:"season"`
	Division     string  `json:"division"`
	Round        int     `json:"round"`
	Date         string  `json:"date"`
	Time         *string `json:"time"`
	HomeClubID   string  `json:"home_club_id"`
	AwayClubID   string  `json:"away_club_id"`
	Status       string  `json:"status"`
	WinnerClubID *string `json:"winner_club_id"`
	Score        struct {
		FullTime *BrasileiraoScore `json:"full_time"`
		HalfTime *BrasileiraoScore `json:"half_time"`
	} `json:"score"`
	Source struct {
		File string `json:"file"`
		Line int    `json:"line"`
		Text string `json:"text"`
	} `json:"source"`
}
