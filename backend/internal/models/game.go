package models

import "time"

const BoardSize = 3

type Category struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Label     string `json:"label"`
	GroupKey  string `json:"group_key"`
	RuleType  string `json:"-"`
	RuleValue string `json:"-"`
	GameMode  string `json:"-"`
}

type DailyBoard struct {
	ID               int64      `json:"id"`
	GameMode         string     `json:"game_mode"`
	PlayDate         time.Time  `json:"play_date"`
	RowCategories    []Category `json:"rows"`
	ColumnCategories []Category `json:"columns"`
	CreatedAt        time.Time  `json:"created_at"`
}

type AvailableBoardDates struct {
	GameMode string   `json:"game_mode"`
	Dates    []string `json:"dates"`
}

type Guess struct {
	Row       int    `json:"row"`
	Column    int    `json:"column"`
	CountryID string `json:"country_id"`
}

type GuessResult struct {
	Correct bool `json:"correct"`
}

type BoardSubmission struct {
	Matrix [][]string `json:"matrix"`
}

type BoardValidationResult struct {
	Won bool `json:"won"`
}
