package app

import (
	"context"
	"log/slog"
	"os"
	"time"

	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"
	"GeoBingo/internal/observability"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

const defaultGameTimezone = "America/Sao_Paulo"

type Dependencies struct {
	DB                *pgxpool.Pool
	Redis             *redis.Client
	Logger            *slog.Logger
	Metrics           *observability.Metrics
	CountryRepository *repository.CountryRepository
	GameRepository    *repository.GameRepository
	BoardService      *service.BoardService
	Location          *time.Location
}

func New(ctx context.Context) (*Dependencies, error) {
	return NewWithObservability(ctx, slog.Default(), nil)
}

func NewWithObservability(ctx context.Context, logger *slog.Logger, metrics *observability.Metrics) (*Dependencies, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if err := godotenv.Load(); err != nil {
		logger.Warn("arquivo .env não encontrado; usando variáveis do sistema", "error", err)
	}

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

	locationName := os.Getenv("GAME_TIMEZONE")
	if locationName == "" {
		locationName = defaultGameTimezone
	}
	location, err := time.LoadLocation(locationName)
	if err != nil {
		dbPool.Close()
		if redisClient != nil {
			_ = redisClient.Close()
		}
		return nil, err
	}

	gameRepository := repository.NewGameRepository(dbPool)
	boardService := service.NewBoardServiceWithMetrics(gameRepository, redisClient, location, metrics)
	if err := boardService.SetDifficulty(os.Getenv("BOARD_DIFFICULTY")); err != nil {
		dbPool.Close()
		if redisClient != nil {
			_ = redisClient.Close()
		}
		return nil, err
	}
	return &Dependencies{
		DB:                dbPool,
		Redis:             redisClient,
		Logger:            logger,
		Metrics:           metrics,
		CountryRepository: repository.NewCountryRepository(dbPool),
		GameRepository:    gameRepository,
		BoardService:      boardService,
		Location:          location,
	}, nil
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
