package models

import "time"

type BackupPassportEntry struct {
	FirstAt string `json:"firstAt"`
	Count   int    `json:"count"`
}

type BackupGame struct {
	ID        string   `json:"id"`
	Date      string   `json:"date"`
	Player    string   `json:"player"`
	Seconds   int      `json:"seconds"`
	Won       bool     `json:"won"`
	Countries []string `json:"countries"`
}

// BackupStreak carries the run of daily boards, longer than the kept history.
type BackupStreak struct {
	Current int    `json:"current"`
	Best    int    `json:"best"`
	Last    string `json:"last"`
	Correct int    `json:"correct"`
}

type BackupPayload struct {
	Passport map[string]BackupPassportEntry `json:"passport"`
	History  []BackupGame                   `json:"history"`
	Streak   *BackupStreak                  `json:"streak,omitempty"`
}

type BackupCreated struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type BackupRecord struct {
	Code      string                         `json:"code"`
	Passport  map[string]BackupPassportEntry `json:"passport"`
	History   []BackupGame                   `json:"history"`
	Streak    *BackupStreak                  `json:"streak,omitempty"`
	ExpiresAt time.Time                      `json:"expires_at"`
}
