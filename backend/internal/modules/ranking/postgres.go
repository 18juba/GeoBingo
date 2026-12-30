package ranking

import (
	"GeoBingo/internal/models"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) Leaderboard(ctx context.Context, theme string, date time.Time) (*models.Leaderboard, error) {
	result := &models.Leaderboard{Theme: theme, Date: date.Format("2006-01-02"), Entries: []models.LeaderboardEntry{}}
	rows, err := r.db.Query(ctx, `SELECT ROW_NUMBER() OVER (ORDER BY duration_ms,attempts,completed_at,id),id,player_name,duration_ms,attempts,completed_at,COUNT(*) OVER ()
 FROM game_results WHERE theme=$1 AND play_date=$2 AND official AND won AND player_name IS NOT NULL
 ORDER BY duration_ms,attempts,completed_at,id LIMIT 100`, theme, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var entry models.LeaderboardEntry
		if err = rows.Scan(&entry.Position, &entry.ResultID, &entry.PlayerName, &entry.DurationMS, &entry.Attempts, &entry.CompletedAt, &result.Total); err != nil {
			return nil, err
		}
		result.Entries = append(result.Entries, entry)
	}
	return result, rows.Err()
}
