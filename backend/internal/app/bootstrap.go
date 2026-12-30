package app

import (
	"context"
	"log/slog"
	"os"
	"time"

	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const defaultGameTimezone = "America/Sao_Paulo"

type Dependencies struct {
	DB       *pgxpool.Pool
	Redis    *redis.Client
	Modules  *Modules
	Location *time.Location
}

// GameLocation is where the daily board changes at midnight.
func GameLocation() (*time.Location, error) {
	name := os.Getenv("GAME_TIMEZONE")
	if name == "" {
		name = defaultGameTimezone
	}
	return time.LoadLocation(name)
}

func New(ctx context.Context) (*Dependencies, error) {
	logger := slog.Default()

	redisClient, err := cache.NewRedisClient(ctx)
	if err != nil {
		logger.Warn("redis indisponível na inicialização; seguindo em modo degradado", "error", err)
	} else {
		logger.Info("redis conectado")
	}

	dbPool, err := database.NewPostgresPool(ctx)
	if err != nil {
		if redisClient != nil {
			_ = redisClient.Close()
		}
		return nil, err
	}
	logger.Info("postgresql conectado")

	dependencies := &Dependencies{DB: dbPool, Redis: redisClient}
	if err := dependencies.configure(); err != nil {
		dependencies.Close()
		return nil, err
	}
	return dependencies, nil
}

func (d *Dependencies) configure() error {
	location, err := GameLocation()
	if err != nil {
		return err
	}
	d.Location = location
	d.Modules = NewModules(d.DB, d.Redis, location)
	if err := d.Modules.Boards.SetDifficulty(os.Getenv("BOARD_DIFFICULTY")); err != nil {
		return err
	}
	return d.Modules.EnableReminders(d.DB, location)
}

func (d *Dependencies) Close() {
	if d == nil {
		return
	}
	if d.Redis != nil {
		_ = d.Redis.Close()
	}
	if d.DB != nil {
		d.DB.Close()
	}
}
