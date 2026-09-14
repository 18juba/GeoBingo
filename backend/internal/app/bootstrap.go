package app

import (
	"context"
	"log"
	"os"
	"time"

	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"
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
	CountryRepository *repository.CountryRepository
	GameRepository    *repository.GameRepository
	BoardService      *service.BoardService
	Location          *time.Location
}

func New(ctx context.Context) (*Dependencies, error) {
	if err := godotenv.Load(); err != nil {
		log.Println(".env não encontrado, usando variáveis do sistema.")
	}

	redisClient, err := cache.NewRedisClient(ctx)
	if err != nil {
		log.Printf("Redis indisponível; seguindo sem cache: %v", err)
		redisClient = nil
	} else {
		log.Println("Redis conectado")
	}

	dbPool, err := database.NewPostgresPool(ctx)
	if err != nil {
		if redisClient != nil {
			_ = redisClient.Close()
		}
		return nil, err
	}
	log.Println("PostgreSQL conectado")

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
	return &Dependencies{
		DB:                dbPool,
		Redis:             redisClient,
		CountryRepository: repository.NewCountryRepository(dbPool),
		GameRepository:    gameRepository,
		BoardService:      service.NewBoardService(gameRepository, redisClient, location),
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
