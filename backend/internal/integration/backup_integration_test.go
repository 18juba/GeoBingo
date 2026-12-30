package integration_test

import (
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/gameplay"
	"context"
	"errors"
	"testing"
)

func TestLocalBackupsMigrationRoundTripAndExpiry(t *testing.T) {
	pool := testPool(t)
	applyMigrationsFrom(t, pool, 4)
	ctx := context.Background()

	repo := gameplay.NewPostgresRepository(pool, nil)
	created, err := repo.CreateBackup(ctx, models.BackupPayload{
		Passport: map[string]models.BackupPassportEntry{
			"BRA": {FirstAt: "2026-12-10", Count: 3},
		},
		History: []models.BackupGame{
			{
				ID:        "g1",
				Date:      "2026-12-10",
				Player:    "Lucas",
				Seconds:   42,
				Won:       true,
				Countries: []string{"br", "ar", "uy", "cl", "pe", "co", "ec", "bo", "py"},
			},
		},
		Streak: &models.BackupStreak{Current: 2, Best: 4, Last: "2026-12-10", Correct: 9},
	})
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}
	if len(created.Code) != 8 {
		t.Fatalf("expected 8-char backup code, got %q", created.Code)
	}

	got, err := repo.GetBackup(ctx, created.Code)
	if err != nil {
		t.Fatalf("GetBackup failed: %v", err)
	}
	if got.Code != created.Code || got.Passport["BRA"].Count != 3 || len(got.History) != 1 || got.History[0].Player != "Lucas" {
		t.Fatalf("unexpected backup record: %+v", got)
	}
	if got.Streak == nil || *got.Streak != (models.BackupStreak{Current: 2, Best: 4, Last: "2026-12-10", Correct: 9}) {
		t.Fatalf("unexpected backup streak: %+v", got.Streak)
	}

	// Expire the backup and verify GetBackup returns ErrBackupNotFound and PruneSessions cleans it up.
	if _, err := pool.Exec(ctx, `UPDATE local_backups SET expires_at = NOW() - interval '1 minute' WHERE code = $1`, created.Code); err != nil {
		t.Fatalf("expire update failed: %v", err)
	}
	if _, err := repo.GetBackup(ctx, created.Code); !errors.Is(err, gameplay.ErrBackupNotFound) {
		t.Fatalf("expected ErrBackupNotFound for expired backup, got %v", err)
	}
	if _, err := repo.PruneSessions(ctx); err != nil {
		t.Fatalf("PruneSessions failed: %v", err)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM local_backups WHERE code = $1`, created.Code).Scan(&remaining); err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected expired backup to be pruned, remaining=%d", remaining)
	}
}
