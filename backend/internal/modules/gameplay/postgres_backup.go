package gameplay

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	maxBackupPassportEntries = 400
	maxBackupHistoryEntries  = 100
	maxBackupPassportCount   = 9999
	maxBackupGameSeconds     = 1_000_000_000
	maxBackupGameIDBytes     = 80
	maxBackupPlayerRunes     = 40
	maxBackupStreak          = 99_999
	backupCountriesCount     = models.BoardSize * models.BoardSize
)

var (
	ErrBackupNotFound = errors.New("código de backup não encontrado ou expirado")
	ErrInvalidBackup  = errors.New("dados de backup inválidos")
)

func isISO3Code(value string) bool {
	if len(value) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		if value[i] < 'A' || value[i] > 'Z' {
			return false
		}
	}
	return true
}

func isCountryHistoryCode(value string) bool {
	if len(value) == 2 {
		return value[0] >= 'a' && value[0] <= 'z' && value[1] >= 'a' && value[1] <= 'z'
	}
	if len(value) == 6 && value[2] == '-' {
		for i, ch := range []byte(value) {
			if i == 2 {
				continue
			}
			if ch < 'a' || ch > 'z' {
				return false
			}
		}
		return true
	}
	if len(value) < 4 || len(value) > 32 {
		return false
	}
	prevDash := true
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '-' {
			if prevDash || i == len(value)-1 {
				return false
			}
			prevDash = true
			continue
		}
		if ch < 'a' || ch > 'z' {
			return false
		}
		prevDash = false
	}
	return true
}

func hasDisallowedBackupRune(value string) bool {
	if !utf8.ValidString(value) {
		return true
	}
	for _, r := range value {
		if isDisallowedNameRune(r) {
			return true
		}
	}
	return false
}

func validateBackupPayload(payload models.BackupPayload) (models.BackupPayload, error) {
	if len(payload.Passport) > maxBackupPassportEntries || len(payload.History) > maxBackupHistoryEntries {
		return models.BackupPayload{}, ErrInvalidBackup
	}

	passport := make(map[string]models.BackupPassportEntry, len(payload.Passport))
	for rawKey, entry := range payload.Passport {
		if !isISO3Code(rawKey) {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if len(entry.FirstAt) != 10 {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if _, err := game.ParseDate(entry.FirstAt); err != nil {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if entry.Count < 1 || entry.Count > maxBackupPassportCount {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		passport[rawKey] = models.BackupPassportEntry{
			FirstAt: entry.FirstAt,
			Count:   entry.Count,
		}
	}

	history := make([]models.BackupGame, 0, len(payload.History))
	for _, item := range payload.History {
		if len(item.ID) == 0 || len(item.ID) > maxBackupGameIDBytes || hasDisallowedBackupRune(item.ID) {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if len(item.Date) != 10 {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if _, err := game.ParseDate(item.Date); err != nil {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if hasDisallowedBackupRune(item.Player) || utf8.RuneCountInString(item.Player) > maxBackupPlayerRunes {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if item.Seconds < 0 || item.Seconds > maxBackupGameSeconds {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		if len(item.Countries) != backupCountriesCount {
			return models.BackupPayload{}, ErrInvalidBackup
		}
		countries := make([]string, backupCountriesCount)
		for i, code := range item.Countries {
			if !isCountryHistoryCode(code) {
				return models.BackupPayload{}, ErrInvalidBackup
			}
			countries[i] = code
		}
		history = append(history, models.BackupGame{
			ID:        item.ID,
			Date:      item.Date,
			Player:    item.Player,
			Seconds:   item.Seconds,
			Won:       item.Won,
			Countries: countries,
		})
	}

	if streak := payload.Streak; streak != nil {
		_, err := game.ParseDate(streak.Last)
		if err != nil || len(streak.Last) != 10 || streak.Current < 1 || streak.Best < streak.Current ||
			streak.Best > maxBackupStreak || streak.Correct < 0 || streak.Correct > backupCountriesCount {
			return models.BackupPayload{}, ErrInvalidBackup
		}
	}

	return models.BackupPayload{
		Passport: passport,
		History:  history,
		Streak:   payload.Streak,
	}, nil
}

func (r *PostgresRepository) CreateBackup(ctx context.Context, payload models.BackupPayload) (*models.BackupCreated, error) {
	clean, err := validateBackupPayload(payload)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return nil, err
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := generateChallengeCode()
		if err != nil {
			return nil, err
		}
		var created models.BackupCreated
		err = r.db.QueryRow(ctx, `
			INSERT INTO local_backups (code, payload, expires_at)
			VALUES ($1, $2, NOW() + interval '24 hours')
			RETURNING code, expires_at
		`, code, raw).Scan(&created.Code, &created.ExpiresAt)
		if err == nil {
			return &created, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue
		}
		return nil, err
	}
	return nil, errors.New("não foi possível gerar código único de backup")
}

func (r *PostgresRepository) GetBackup(ctx context.Context, code string) (*models.BackupRecord, error) {
	normalized := normalizeChallengeCode(code)
	if !validChallengeCode(normalized) {
		return nil, ErrBackupNotFound
	}
	var record models.BackupRecord
	var raw []byte
	err := r.db.QueryRow(ctx, `
		SELECT code, payload, expires_at
		FROM local_backups
		WHERE code = $1 AND expires_at > NOW()
	`, normalized).Scan(&record.Code, &raw, &record.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBackupNotFound
	}
	if err != nil {
		return nil, err
	}
	var payload models.BackupPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	if payload.Passport == nil {
		payload.Passport = map[string]models.BackupPassportEntry{}
	}
	if payload.History == nil {
		payload.History = []models.BackupGame{}
	}
	record.Passport = payload.Passport
	record.History = payload.History
	record.Streak = payload.Streak
	return &record, nil
}
