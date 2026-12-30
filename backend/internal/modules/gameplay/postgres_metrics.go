package gameplay

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// As long as the browser keeps the anonymous player token.
const activityRetentionDays = 400

var ErrInvalidFunnelEvent = errors.New("evento de métrica inválido")

var allowedFunnelEvents = map[string]struct{}{
	"session_started":   {},
	"session_submitted": {},
	"session_won":       {},
	"session_lost":      {},
	"share_clicked":     {},
	"challenge_created": {},
	"league_created":    {},
	"pwa_installed":     {},
	"reminder_enabled":  {},
}

var allowedFunnelModalities = map[string]struct{}{
	"":          {},
	"daily":     {},
	"practice":  {},
	"challenge": {},
}

func normalizeFunnelEvent(req models.FunnelEventRequest) (models.FunnelEventRequest, error) {
	event := strings.TrimSpace(req.Event)
	if _, ok := allowedFunnelEvents[event]; !ok {
		return models.FunnelEventRequest{}, ErrInvalidFunnelEvent
	}
	theme := strings.TrimSpace(req.Theme)
	if theme != "" {
		parsed, err := game.ParseTheme(theme)
		if err != nil {
			return models.FunnelEventRequest{}, ErrInvalidFunnelEvent
		}
		theme = parsed
	}
	modality := strings.TrimSpace(req.Modality)
	if _, ok := allowedFunnelModalities[modality]; !ok {
		return models.FunnelEventRequest{}, ErrInvalidFunnelEvent
	}
	return models.FunnelEventRequest{Event: event, Theme: theme, Modality: modality}, nil
}

func (r *PostgresRepository) RecordFunnelEvent(ctx context.Context, req models.FunnelEventRequest, metricDate time.Time) error {
	clean, err := normalizeFunnelEvent(req)
	if err != nil {
		return err
	}
	day := time.Date(metricDate.Year(), metricDate.Month(), metricDate.Day(), 0, 0, 0, 0, time.UTC)
	_, err = r.db.Exec(ctx, `
		INSERT INTO daily_funnel_metrics (metric_date, event_name, theme, modality, count)
		VALUES ($1, $2, $3, $4, 1)
		ON CONFLICT (metric_date, event_name, theme, modality)
		DO UPDATE SET count = daily_funnel_metrics.count + 1
	`, day, clean.Event, clean.Theme, clean.Modality)
	return err
}

func (r *PostgresRepository) ListFunnelMetrics(ctx context.Context, days int) ([]models.FunnelMetricRow, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		days = 365
	}
	since := time.Now().UTC().AddDate(0, 0, -(days - 1))
	sinceDay := time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, time.UTC)
	rows, err := r.db.Query(ctx, `
		SELECT metric_date, event_name, theme, modality, count
		FROM daily_funnel_metrics
		WHERE metric_date >= $1
		ORDER BY metric_date DESC, event_name ASC, theme ASC, modality ASC
	`, sinceDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.FunnelMetricRow, 0)
	for rows.Next() {
		var row models.FunnelMetricRow
		var date time.Time
		if err := rows.Scan(&date, &row.Event, &row.Theme, &row.Modality, &row.Count); err != nil {
			return nil, err
		}
		row.Date = date.Format("2006-01-02")
		out = append(out, row)
	}
	return out, rows.Err()
}

func recordActivity(ctx context.Context, tx pgx.Tx, playerKey string, day time.Time) error {
	if playerKey == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO player_activity(player_key,activity_date) VALUES($1,$2) ON CONFLICT DO NOTHING`, playerKey, day)
	return err
}

// RetentionReport tells, for each day, how many anonymous players showed up and
// how many of the new ones came back one, seven and thirty days later.
func (r *PostgresRepository) RetentionReport(ctx context.Context, days int, today time.Time) ([]models.RetentionRow, error) {
	if days <= 0 {
		days = 30
	}
	days = min(days, activityRetentionDays)
	last := dateUTC(today)
	rows, err := r.db.Query(ctx, `
		WITH firsts AS (
			SELECT player_key, MIN(activity_date) AS first_day
			FROM player_activity
			GROUP BY player_key
		)
		SELECT
			a.activity_date,
			COUNT(*),
			COUNT(*) FILTER (WHERE f.first_day = a.activity_date),
			COUNT(d1.player_key) FILTER (WHERE f.first_day = a.activity_date),
			COUNT(d7.player_key) FILTER (WHERE f.first_day = a.activity_date),
			COUNT(d30.player_key) FILTER (WHERE f.first_day = a.activity_date)
		FROM player_activity a
		JOIN firsts f ON f.player_key = a.player_key
		LEFT JOIN player_activity d1 ON d1.player_key = a.player_key AND d1.activity_date = a.activity_date + 1
		LEFT JOIN player_activity d7 ON d7.player_key = a.player_key AND d7.activity_date = a.activity_date + 7
		LEFT JOIN player_activity d30 ON d30.player_key = a.player_key AND d30.activity_date = a.activity_date + 30
		WHERE a.activity_date BETWEEN $1 AND $2
		GROUP BY a.activity_date
		ORDER BY a.activity_date DESC
	`, last.AddDate(0, 0, -(days-1)), last)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.RetentionRow, 0)
	for rows.Next() {
		var row models.RetentionRow
		var date time.Time
		var day1, day7, day30 int64
		if err := rows.Scan(&date, &row.Active, &row.New, &day1, &day7, &day30); err != nil {
			return nil, err
		}
		row.Date = date.Format("2006-01-02")
		row.Returning = row.Active - row.New
		// A day still in progress would understate the rate.
		rate := func(back int64, offset int) *float64 {
			if row.New == 0 || !date.AddDate(0, 0, offset).Before(last) {
				return nil
			}
			percent := math.Round(float64(back)*1000/float64(row.New)) / 10
			return &percent
		}
		row.Day1, row.Day7, row.Day30 = rate(day1, 1), rate(day7, 7), rate(day30, 30)
		out = append(out, row)
	}
	return out, rows.Err()
}
