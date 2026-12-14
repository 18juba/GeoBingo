package catalog

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
)

type countingDomain struct {
	loads atomic.Int32
}

func (d *countingDomain) Load(context.Context) (*engine.Catalog, error) {
	d.loads.Add(1)
	c := &engine.Catalog{
		Theme:      "cached-theme",
		EntityIDs:  []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"},
		Candidates: map[int64][]string{},
		Rules:      models.BoardRules{Size: 3, UniqueAnswers: true, MinimumCandidates: 2, EligibleEntities: "test"},
	}
	for i := int64(1); i <= 6; i++ {
		c.Categories = append(c.Categories, models.Category{ID: i, GroupKey: string(rune('a' + i)), GameMode: "cached-theme"})
		c.Candidates[i] = append([]string{}, c.EntityIDs...)
	}
	if err := c.Seal(); err != nil {
		return nil, err
	}
	return c, nil
}

func (d *countingDomain) Normalize(v string) (string, error)     { return v, nil }
func (d *countingDomain) ValidateCategory(models.Category) error { return nil }

func TestCatalogServiceCachesSealedCatalogUntilTTLOrInvalidation(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	svc := NewServiceWithCache(nil, time.Minute)
	svc.now = func() time.Time { return now }
	domain := &countingDomain{}
	if err := svc.RegisterDomain("cached-theme", domain); err != nil {
		t.Fatal(err)
	}

	first, err := svc.LoadCatalog(context.Background(), "cached-theme")
	if err != nil || first.Version == "" {
		t.Fatal(first, err)
	}
	second, err := svc.LoadCatalog(context.Background(), "cached-theme")
	if err != nil || second != first || domain.loads.Load() != 1 {
		t.Fatalf("esperava cache hit (loads=%d)", domain.loads.Load())
	}

	now = now.Add(61 * time.Second)
	if _, err := svc.LoadCatalog(context.Background(), "cached-theme"); err != nil || domain.loads.Load() != 2 {
		t.Fatalf("esperava reload após expiração do TTL (loads=%d, err=%v)", domain.loads.Load(), err)
	}

	svc.InvalidateCache("cached-theme")
	if _, err := svc.LoadCatalog(context.Background(), "cached-theme"); err != nil || domain.loads.Load() != 3 {
		t.Fatalf("esperava reload após InvalidateCache (loads=%d, err=%v)", domain.loads.Load(), err)
	}
}
