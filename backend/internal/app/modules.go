package app

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/modules/boards"
	"GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/gameplay"
	"GeoBingo/internal/modules/ranking"
	"GeoBingo/internal/observability"
	"GeoBingo/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultCatalogCacheTTL = 30 * time.Second

func catalogCacheTTL() time.Duration {
	raw := strings.TrimSpace(os.Getenv("CATALOG_CACHE_TTL"))
	if raw == "" {
		return defaultCatalogCacheTTL
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed < 0 {
		return defaultCatalogCacheTTL
	}
	return parsed
}

// Modules is the composition root. All match state lives in PostgreSQL;
// constructing another instance does not create an independent set of sessions.
type Modules struct {
	Catalog  *catalog.Service
	Boards   *boards.Service
	Gameplay *gameplay.Service
	Ranking  *ranking.Service
}

func NewModules(db *pgxpool.Pool, redisClient *redis.Client, location *time.Location, metrics *observability.Metrics) *Modules {
	clock := game.NewClock(location)
	catalogService := catalog.NewServiceWithCache(db, catalogCacheTTL())
	boardService := boards.NewServiceWithMetrics(boards.NewPostgresRepository(db), catalogService, redisClient, location, metrics)
	sessionService := gameplay.NewServiceWithMetrics(gameplay.NewPostgresRepository(db, catalogService), catalogService, boardService, clock, metrics)
	sessionService.SetFactReader(catalogService)
	rankingService := ranking.NewService(ranking.NewPostgresRepository(db), catalogService, boardService, clock)
	return &Modules{Catalog: catalogService, Boards: boardService, Gameplay: sessionService, Ranking: rankingService}
}

func (m *Modules) HTTPServer(address string, health *handler.HealthHandler, metrics *observability.Metrics, logger *slog.Logger) *http.Server {
	return server.NewWithObservability(address, server.Handlers{
		Boards:   handler.NewBoardHandler(m.Boards),
		Entities: handler.NewEntityHandler(m.Catalog),
		Sessions: handler.NewSessionHandler(m.Gameplay),
		Ranking:  handler.NewRankingHandler(m.Ranking),
		Health:   health,
	}, metrics, logger)
}
