package repository

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var footballID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// FootballDomain implements Algozes: a club must have beaten both axis clubs
// at least once in the history selected by the registered football theme.
type FootballDomain struct {
	db               *pgxpool.Pool
	theme            string
	clubsTable       string
	winsSQL          string
	eligibleEntities string
}

const ThemeBrasileirao = "football_brasileirao"
const ThemeConmebol = "football_conmebol"

// Table names and predicates are fixed by constructors, never supplied by API input.
func NewFootballDomain(db *pgxpool.Pool) *FootballDomain {
	return &FootballDomain{db: db, theme: ThemeBrasileirao, clubsTable: "brasileirao_clubs", eligibleEntities: "brazilian_football_clubs",
		winsSQL: `SELECT DISTINCT CASE WHEN winner_club_id=home_club_id THEN away_club_id ELSE home_club_id END AS opponent,winner_club_id
 FROM brasileirao_matches WHERE status='finished' AND winner_club_id IS NOT NULL
 AND season BETWEEN 2018 AND 2026 AND division IN ('A','B') ORDER BY opponent,winner_club_id`}
}
func NewConmebolDomain(db *pgxpool.Pool) *FootballDomain {
	return &FootballDomain{db: db, theme: ThemeConmebol, clubsTable: "conmebol_clubs", eligibleEntities: "conmebol_football_clubs",
		winsSQL: `SELECT DISTINCT CASE WHEN winner_club_id=home_club_id THEN away_club_id ELSE home_club_id END AS opponent,winner_club_id
 FROM conmebol_matches WHERE status='finished' AND counts_as_win AND winner_club_id IS NOT NULL
 AND season BETWEEN 2012 AND 2026 AND competition IN ('libertadores','sudamericana') ORDER BY opponent,winner_club_id`}
}
func (*FootballDomain) Normalize(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) > 60 || !footballID.MatchString(value) {
		return "", engine.ErrInvalidAnswer
	}
	return value, nil
}
func (d *FootballDomain) ValidateCategory(c models.Category) error {
	if c.GameMode != d.theme {
		return engine.ErrUnsupportedTheme
	}
	id, err := d.Normalize(c.RuleValue)
	if err != nil || id != c.RuleValue || c.RuleType != "defeated_club" ||
		c.Slug != "defeated-"+id || c.GroupKey != "opponent:"+id ||
		len(c.GroupKey) > 100 || strings.TrimSpace(c.Label) == "" || len([]rune(c.Label)) > 120 {
		return errors.New("categoria de futebol deve identificar um adversário: defeated-<id>, opponent:<id>, defeated_club")
	}
	return nil
}
func (d *FootballDomain) Load(ctx context.Context) (*engine.Catalog, error) {
	// Category definitions, club IDs and results must belong to one MVCC snapshot.
	tx, err := d.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id,slug,label,group_key,rule_type,rule_value,game_mode FROM categories WHERE game_mode=$1 AND is_active ORDER BY id`, d.theme)
	if err != nil {
		return nil, err
	}
	cats, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Category])
	if err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT id FROM `+d.clubsTable+` ORDER BY id`)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	known := make(map[string]bool, len(ids))
	for _, id := range ids {
		known[id] = true
	}
	catalog := &engine.Catalog{Theme: d.theme, Categories: cats, EntityIDs: ids, Candidates: map[int64][]string{}, Rules: models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: d.eligibleEntities}}
	// Deduplicate victories across years, divisions and home/away legs. Draws,
	// unfinished fixtures and administrative awards do not establish a victory.
	rows, err = tx.Query(ctx, d.winsSQL)
	if err != nil {
		return nil, err
	}
	winners := map[string][]string{}
	for rows.Next() {
		var opponent, winner string
		if err := rows.Scan(&opponent, &winner); err != nil {
			rows.Close()
			return nil, err
		}
		winners[opponent] = append(winners[opponent], winner)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for _, c := range cats {
		if err := d.ValidateCategory(c); err != nil {
			return nil, fmt.Errorf("categoria %s: %w", c.Slug, err)
		}
		if !known[c.RuleValue] {
			return nil, fmt.Errorf("categoria %s: clube inexistente", c.Slug)
		}
		catalog.Candidates[c.ID] = winners[c.RuleValue]
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if err := catalog.Seal(); err != nil {
		return nil, err
	}
	return catalog, nil
}
