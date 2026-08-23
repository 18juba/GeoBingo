package main

import (
	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/service"
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"flag"

	"github.com/joho/godotenv"
)

func main() {
	seedFlag := flag.Bool("seed", false, "Roda o script para popular o banco de dados e sai")
	generateNextFlag := flag.Bool("generate-next-board", false, "Gera o tabuleiro de amanhã e sai")
	generateDateFlag := flag.String("generate-board", "", "Gera o tabuleiro da data informada (AAAA-MM-DD) e sai")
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

	gameRepository := repository.NewGameRepository(dbPool)
	locationName := os.Getenv("GAME_TIMEZONE")
	if locationName == "" {
		locationName = "America/Sao_Paulo"
	}
	location, err := time.LoadLocation(locationName)
	if err != nil {
		log.Fatalf("GAME_TIMEZONE inválido: %v", err)
	}
	boardService := service.NewBoardService(gameRepository, redisClient, location)

	if *generateNextFlag {
		board, err := boardService.GenerateNextDailyBoard(ctx)
		if err != nil {
			log.Fatalf("Falha ao gerar próximo tabuleiro: %v", err)
		}
		fmt.Printf("Tabuleiro %s gerado (id %d)\n", board.PlayDate.Format("2006-01-02"), board.ID)
		return
	}
	if *generateDateFlag != "" {
		date, err := time.Parse("2006-01-02", *generateDateFlag)
		if err != nil {
			log.Fatal("A data deve estar no formato AAAA-MM-DD")
		}
		board, err := boardService.GenerateDailyBoard(ctx, date)
		if err != nil {
			log.Fatalf("Falha ao gerar tabuleiro: %v", err)
		}
		fmt.Printf("Tabuleiro %s gerado (id %d)\n", board.PlayDate.Format("2006-01-02"), board.ID)
	}
}
