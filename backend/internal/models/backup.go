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

type BackupPayload struct {
	Passport map[string]BackupPassportEntry `json:"passport"`
	History  []BackupGame                   `json:"history"`
}

type BackupCreated struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type BackupRecord struct {
	Code      string                         `json:"code"`
	Passport  map[string]BackupPassportEntry `json:"passport"`
	History   []BackupGame                   `json:"history"`
	ExpiresAt time.Time                      `json:"expires_at"`
}
