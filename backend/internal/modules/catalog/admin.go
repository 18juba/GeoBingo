package catalog

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

type CategoryDefinition struct {
	models.FrozenCategory
	IsActive bool `json:"is_active"`
}

func (r *Service) ListCategories(ctx context.Context, theme string) ([]CategoryDefinition, error) {
	rows, err := r.db.Query(ctx, `SELECT id,slug,label,group_key,rule_type,rule_value,game_mode,is_active FROM categories WHERE game_mode=$1 ORDER BY id`, theme)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]CategoryDefinition, 0)
	for rows.Next() {
		var c CategoryDefinition
		if err := rows.Scan(&c.ID, &c.Slug, &c.Label, &c.GroupKey, &c.RuleType, &c.RuleValue, &c.GameMode, &c.IsActive); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

// Imports are atomic; deactivation only affects future catalogs.
func (r *Service) ImportCategories(ctx context.Context, theme string, items []CategoryDefinition, dryRun bool) error {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for i, item := range items {
		if item.GameMode != theme {
			return fmt.Errorf("categoria %d: game_mode deve ser %s", i, theme)
		}
		if seen[item.Slug] {
			return fmt.Errorf("slug duplicado: %s", item.Slug)
		}
		seen[item.Slug] = true
		if err := d.ValidateCategory(item.Public()); err != nil {
			return fmt.Errorf("categoria %s: %w", item.Slug, err)
		}
	}
	if len(items) == 0 {
		return errors.New("nenhuma categoria fornecida")
	}
	if dryRun {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, item := range items {
		_, err = tx.Exec(ctx, `INSERT INTO categories(game_mode,slug,label,group_key,rule_type,rule_value,is_active) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(game_mode,slug) DO UPDATE SET label=EXCLUDED.label,group_key=EXCLUDED.group_key,rule_type=EXCLUDED.rule_type,rule_value=EXCLUDED.rule_value,is_active=EXCLUDED.is_active`, theme, item.Slug, item.Label, item.GroupKey, item.RuleType, item.RuleValue, item.IsActive)
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	r.InvalidateCache(theme)
	return nil
}

type CategoryAudit struct {
	Slug       string `json:"slug"`
	Group      string `json:"group"`
	Candidates int    `json:"candidates"`
}
type PairAudit struct {
	First      string `json:"first"`
	Second     string `json:"second"`
	Candidates int    `json:"candidates"`
}
type GenerationAudit struct {
	ExampleStatistics *models.BoardStatistics `json:"example_statistics,omitempty"`
	Difficulty        string                  `json:"difficulty"`
	Successes         int                     `json:"successes"`
	Samples           int                     `json:"samples"`
	LastError         string                  `json:"last_error,omitempty"`
}
type CatalogAudit struct {
	Theme             string            `json:"theme"`
	Version           string            `json:"dataset_version"`
	DistinctGroups    int               `json:"distinct_groups"`
	Categories        []CategoryAudit   `json:"categories"`
	WeakIntersections []PairAudit       `json:"weak_intersections"`
	Generation        []GenerationAudit `json:"generation"`
}

func (r *Service) AuditCatalog(ctx context.Context, theme string) (*CatalogAudit, error) {
	catalog, err := r.LoadCatalog(ctx, theme)
	if err != nil {
		return nil, err
	}
	report := &CatalogAudit{Theme: theme, Version: catalog.Version, WeakIntersections: []PairAudit{}}
	groups := map[string]bool{}
	for _, c := range catalog.Categories {
		groups[c.GroupKey] = true
		report.Categories = append(report.Categories, CategoryAudit{c.Slug, c.GroupKey, len(catalog.Candidates[c.ID])})
	}
	report.DistinctGroups = len(groups)
	for i, a := range catalog.Categories {
		for _, b := range catalog.Categories[i+1:] {
			if a.GroupKey == b.GroupKey {
				continue
			}
			ids := engine.Intersection(catalog.Candidates[a.ID], catalog.Candidates[b.ID])
			if len(ids) < catalog.Rules.MinimumCandidates {
				report.WeakIntersections = append(report.WeakIntersections, PairAudit{a.Slug, b.Slug, len(ids)})
			}
		}
	}
	for _, difficulty := range []string{"any", "easy", "medium", "hard"} {
		sample := GenerationAudit{Difficulty: difficulty, Samples: 10}
		for seed := int64(0); seed < 10; seed++ {
			snapshot, err := engine.Generate(ctx, catalog, seed, difficulty, 1000)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if err != nil {
				sample.LastError = err.Error()
			} else {
				sample.Successes++
				if sample.ExampleStatistics == nil {
					statistics := snapshot.Statistics
					sample.ExampleStatistics = &statistics
				}
			}
		}
		report.Generation = append(report.Generation, sample)
	}
	return report, nil
}
