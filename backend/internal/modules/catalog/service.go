// Package catalog owns theme adapters, entity lists and category administration.
package catalog

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"sync"
	"time"
)

type cachedCatalog struct {
	catalog   *engine.Catalog
	expiresAt time.Time
}

type Service struct {
	db       *pgxpool.Pool
	domains  *Registry
	cacheTTL time.Duration
	now      func() time.Time

	cacheMu sync.RWMutex
	cache   map[string]cachedCatalog
	loadMu  sync.Mutex
	loaders map[string]*sync.Mutex
}

func NewService(db *pgxpool.Pool) *Service {
	return NewServiceWithCache(db, 0)
}

func NewServiceWithCache(db *pgxpool.Pool, cacheTTL time.Duration) *Service {
	if cacheTTL < 0 {
		cacheTTL = 0
	}
	r := &Service{
		db:       db,
		domains:  NewRegistry(),
		cacheTTL: cacheTTL,
		now:      time.Now,
		cache:    map[string]cachedCatalog{},
		loaders:  map[string]*sync.Mutex{},
	}
	_ = r.RegisterDomain("geography", NewGeographyDomain(db))
	_ = r.RegisterDomain(ThemeBrasileirao, NewFootballDomain(db))
	_ = r.RegisterDomain(ThemeConmebol, NewConmebolDomain(db))
	return r
}

func (r *Service) ValidateTheme(theme string) error {
	_, err := r.domains.Domain(theme)
	return err
}

func (r *Service) InvalidateCache(theme string) {
	if r == nil {
		return
	}
	r.cacheMu.Lock()
	defer r.cacheMu.Unlock()
	if theme == "" {
		clear(r.cache)
		return
	}
	delete(r.cache, theme)
}

func (r *Service) themeLoaderLock(theme string) *sync.Mutex {
	r.loadMu.Lock()
	defer r.loadMu.Unlock()
	mu, ok := r.loaders[theme]
	if !ok {
		mu = &sync.Mutex{}
		r.loaders[theme] = mu
	}
	return mu
}

func (r *Service) currentTime() time.Time {
	if r != nil && r.now != nil {
		return r.now()
	}
	return time.Now()
}

func (r *Service) GetActiveCategories(ctx context.Context, gameMode string) ([]models.Category, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, slug, label, group_key, rule_type, rule_value, game_mode
		FROM categories WHERE game_mode = $1 AND is_active ORDER BY id`, gameMode)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar categorias: %w", err)
	}
	defer rows.Close()

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Category])
	if err != nil {
		return nil, fmt.Errorf("erro ao ler categorias: %w", err)
	}
	return categories, nil
}

func (r *Service) RegisterDomain(name string, d Domain) error {
	if err := r.domains.Register(name, d); err != nil {
		return err
	}
	r.InvalidateCache(name)
	return nil
}
func (r *Service) LoadCatalog(ctx context.Context, theme string) (*engine.Catalog, error) {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return nil, err
	}
	if r.cacheTTL > 0 {
		if cached, ok := r.getCachedCatalog(theme); ok {
			return cached, nil
		}
		loader := r.themeLoaderLock(theme)
		loader.Lock()
		defer loader.Unlock()
		if cached, ok := r.getCachedCatalog(theme); ok {
			return cached, nil
		}
	}
	catalog, err := d.Load(ctx)
	if err != nil {
		return nil, err
	}
	if catalog == nil || catalog.Theme != theme {
		return nil, engine.ErrUnsupportedTheme
	}
	if catalog.Version == "" {
		if err := catalog.Seal(); err != nil {
			return nil, err
		}
	}
	if r.cacheTTL > 0 {
		r.cacheMu.Lock()
		r.cache[theme] = cachedCatalog{
			catalog:   catalog,
			expiresAt: r.currentTime().Add(r.cacheTTL),
		}
		r.cacheMu.Unlock()
	}
	return catalog, nil
}

func (r *Service) getCachedCatalog(theme string) (*engine.Catalog, bool) {
	r.cacheMu.RLock()
	entry, ok := r.cache[theme]
	r.cacheMu.RUnlock()
	if !ok || entry.catalog == nil || !r.currentTime().Before(entry.expiresAt) {
		return nil, false
	}
	return entry.catalog, true
}

func (r *Service) NormalizeAnswer(theme, id string) (string, error) {
	d, err := r.domains.Domain(theme)
	if err != nil {
		return "", err
	}
	return d.Normalize(id)
}
