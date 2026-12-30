package app

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/modules/boards"
	"GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/gameplay"
	"GeoBingo/internal/modules/ranking"
	"GeoBingo/internal/modules/reminders"
	"GeoBingo/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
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
	Catalog   *catalog.Service
	Boards    *boards.Service
	Gameplay  *gameplay.Service
	Ranking   *ranking.Service
	Reminders *reminders.Service
}

func NewModules(db *pgxpool.Pool, redisClient *redis.Client, location *time.Location) *Modules {
	clock := game.NewClock(location)
	catalogService := catalog.NewServiceWithCache(db, catalogCacheTTL())
	boardService := boards.NewService(boards.NewPostgresRepository(db), catalogService, redisClient, location)
	sessionService := gameplay.NewService(gameplay.NewPostgresRepository(db, catalogService), catalogService, boardService, clock)
	sessionService.SetFactReader(catalogService)
	rankingService := ranking.NewService(ranking.NewPostgresRepository(db), catalogService, boardService, clock)
	return &Modules{
		Catalog: catalogService, Boards: boardService, Gameplay: sessionService, Ranking: rankingService,
		Reminders: reminders.NewService(reminders.NewPostgresRepository(db), nil, clock),
	}
}

// EnableReminders reads the push credentials. Without them the feature stays off.
func (m *Modules) EnableReminders(db *pgxpool.Pool, location *time.Location) error {
	push, err := reminders.NewWebPush(os.Getenv("VAPID_PRIVATE_KEY"), os.Getenv("VAPID_SUBJECT"))
	if err != nil {
		return err
	}
	m.Reminders = reminders.NewService(reminders.NewPostgresRepository(db), push, game.NewClock(location))
	return nil
}

func (m *Modules) HTTPServer(address string, health *handler.HealthHandler) *http.Server {
	return server.New(address, server.Handlers{
		Boards:   handler.NewBoardHandler(m.Boards),
		Entities: handler.NewEntityHandler(m.Catalog),
		Sessions: handler.NewSessionHandler(m.Gameplay),
		Ranking:  handler.NewRankingHandler(m.Ranking),
		Reminder: handler.NewReminderHandler(m.Reminders),
		Health:   health,
	})
}
