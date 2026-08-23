package main

import (
	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"
	"GeoBingo/internal/repository"
	"context"
	"log"
	"os"

	"flag"

	"github.com/joho/godotenv"
)

func main() {
	seedFlag := flag.Bool("seed", false, "Roda o script para popular o banco de dados e sai")
	flag.Parse()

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

	countryRepository := repository.NewCountryRepository(dbPool)

	if *seedFlag {
		err := database.RunSeeder(ctx, countryRepository, os.Getenv("COUNTRIES_JSON_PATH"))
		if err != nil {
			log.Fatalf("Falha no Seeder: %v", err)
		}
		os.Exit(0)
	}
}
