package integration_test

import (
	"GeoBingo/internal/game"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/modules/boards"
	"GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/gameplay"
	"GeoBingo/internal/modules/ranking"
	"GeoBingo/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"net/http"
	"time"
)

// Test fixtures expose each module separately to exercise historic migrations.
// The runtime composition root exposes services only (internal/app).
type testModules struct {
	Catalog  *catalog.Service
	Boards   *boards.PostgresRepository
	Gameplay *gameplay.PostgresRepository
	Ranking  *ranking.Service
}

func newTestModules(pool *pgxpool.Pool) *testModules {
	c := catalog.NewService(pool)
	b := boards.NewPostgresRepository(pool)
	return &testModules{Catalog: c, Boards: b, Gameplay: gameplay.NewPostgresRepository(pool, c), Ranking: ranking.NewService(ranking.NewPostgresRepository(pool), c, b, game.NewClock(time.UTC))}
}
func newTestBoardService(m *testModules, client *redis.Client, location *time.Location) *boards.Service {
	return boards.NewService(m.Boards, m.Catalog, client, location)
}
func newTestSessionService(m *testModules, b *boards.Service) *gameplay.Service {
	return gameplay.NewService(m.Gameplay, m.Catalog, b, game.NewClock(time.UTC))
}
func testHTTPServer(m *testModules, b *boards.Service, g *gameplay.Service) *http.Server {
	handlers := server.Handlers{Boards: handler.NewBoardHandler(b), Entities: handler.NewEntityHandler(m.Catalog), Ranking: handler.NewRankingHandler(m.Ranking)}
	if g != nil {
		handlers.Sessions = handler.NewSessionHandler(g)
	}
	return server.New(":0", handlers)
}
