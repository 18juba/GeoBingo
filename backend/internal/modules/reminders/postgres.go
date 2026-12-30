package reminders

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) Save(ctx context.Context, playerKey, endpoint string, hourUTC int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO push_subscriptions (endpoint, player_key, hour_utc)
		VALUES ($1, $2, $3)
		ON CONFLICT (endpoint) DO UPDATE SET player_key = EXCLUDED.player_key, hour_utc = EXCLUDED.hour_utc
	`, endpoint, playerKey, hourUTC)
	return err
}

func (r *PostgresRepository) DeletePlayer(ctx context.Context, playerKey string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE player_key = $1`, playerKey)
	return err
}

func (r *PostgresRepository) DeleteEndpoint(ctx context.Context, endpoint string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE endpoint = $1`, endpoint)
	return err
}

// Claim marks as reminded, in one step, whoever is due at this hour and has not
// played today's board. Two workers can never remind the same player twice.
func (r *PostgresRepository) Claim(ctx context.Context, theme string, day time.Time, hourUTC int) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		UPDATE push_subscriptions p
		SET last_sent = $1
		WHERE p.hour_utc = $2
			AND p.last_sent IS DISTINCT FROM $1
			AND NOT EXISTS (
				SELECT 1 FROM game_results r
				WHERE r.player_key = p.player_key AND r.official AND r.theme = $3 AND r.play_date = $1
			)
		RETURNING p.endpoint
	`, day, hourUTC, theme)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
