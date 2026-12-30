package gameplay

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"strings"
	"time"
)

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
