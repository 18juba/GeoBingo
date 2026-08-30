package main

import (
	"GeoBingo/internal/cache"
	"GeoBingo/internal/database"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/repository"
	appserver "GeoBingo/internal/server"
	"GeoBingo/internal/service"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flag"

	"github.com/joho/godotenv"
)

func main() {
	seedFlag := flag.Bool("seed", false, "Roda o script para popular o banco de dados e sai")
	generateNextFlag := flag.Bool("generate-next-board", false, "Gera o tabuleiro de amanhã e sai")
	generateDateFlag := flag.String("generate-board", "", "Gera o tabuleiro da data informada (AAAA-MM-DD) e sai")
	serveFlag := flag.Bool("serve", false, "Inicia o servidor HTTP")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println(".env não encontrado, usando variáveis do sistema.")
	}

	ctx := context.Background()

	redisClient, err := cache.NewRedisClient(ctx)
	if err != nil {
		log.Printf("Redis indisponível; seguindo sem cache: %v", err)
		redisClient = nil
	} else {
		defer redisClient.Close()
		log.Println("Redis conectado")
	}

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
		return
	}
	if *serveFlag {
		address := os.Getenv("HTTP_PORT")
		if address == "" {
			address = ":8080"
		}
		boardHandler := handler.NewBoardHandler(boardService)
		httpServer := appserver.New(address, boardHandler)
		if err := runHTTPServer(httpServer); err != nil {
			log.Fatalf("Falha no servidor HTTP: %v", err)
		}
	}
}

func runHTTPServer(httpServer *http.Server) error {
	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverError := make(chan error, 1)
	go func() {
		log.Printf("Servidor HTTP ouvindo em %s", httpServer.Addr)
		serverError <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverError:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-shutdownSignal.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownContext)
	}
}
