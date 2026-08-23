package main

import (
	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"
	"context"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env não encontrado, usando variáveis do sistema.")
	}

	ctx := context.Background()

	redisClient, err := cache.NewRedisClient(ctx)
	if err != nil {
		log.Fatalf("Falha crítica no Redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("Redis conectado")

	dbPool, err := database.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("Falha crítica no pool do Postgre: %v", err)
	}

	defer dbPool.Close()
	log.Println("PostgreSQL conectado")
}
