package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"GeoBingo/internal/app"
	"GeoBingo/internal/database"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/jobs"
	appserver "GeoBingo/internal/server"
)

const defaultGameMode = "geography"

func main() {
	if err := run(); err != nil {
		log.Printf("%v", err)
		os.Exit(1)
	}
}

func run() error {
	seedFlag := flag.Bool("seed", false, "Roda o script para popular o banco de dados e sai")
	generateNextFlag := flag.Bool("generate-next-board", false, "Gera o tabuleiro de amanhã e sai")
	generateDateFlag := flag.String("generate-board", "", "Gera o tabuleiro da data informada (AAAA-MM-DD) e sai")
	gameModeFlag := flag.String("game-mode", defaultGameMode, "Modo de jogo do tabuleiro")
	serveFlag := flag.Bool("serve", false, "Inicia o servidor HTTP")
	flag.Parse()

	operations := 0
	if *seedFlag {
		operations++
	}
	if *generateNextFlag {
		operations++
	}
	if *generateDateFlag != "" {
		operations++
	}
	if *serveFlag {
		operations++
	}
	if operations > 1 {
		return errors.New("apenas uma operação pode ser executada por vez")
	}

	ctx := context.Background()
	dependencies, err := app.New(ctx)
	if err != nil {
		return fmt.Errorf("falha ao inicializar dependências: %w", err)
	}
	defer dependencies.Close()

	if *seedFlag {
		if err := database.RunSeeder(ctx, dependencies.CountryRepository, os.Getenv("COUNTRIES_JSON_PATH")); err != nil {
			return fmt.Errorf("falha no Seeder: %w", err)
		}
		return nil
	}

	if *generateNextFlag {
		dailyJob := jobs.NewDailyBoardJob(
			dependencies.BoardService,
			*gameModeFlag,
			dependencies.Location,
			jobs.DefaultRetryConfig(),
			log.Default(),
		)
		board, err := dailyJob.Run(ctx)
		if err != nil {
			return fmt.Errorf("falha ao gerar próximo tabuleiro: %w", err)
		}
		fmt.Printf("Tabuleiro %s gerado (id %d)\n", board.PlayDate.Format("2006-01-02"), board.ID)
		return nil
	}

	if *generateDateFlag != "" {
		date, err := time.ParseInLocation("2006-01-02", *generateDateFlag, dependencies.Location)
		if err != nil {
			return errors.New("a data deve estar no formato AAAA-MM-DD")
		}
		boardJob := jobs.NewBoardJob(
			dependencies.BoardService,
			*gameModeFlag,
			date,
			jobs.DefaultRetryConfig(),
			log.Default(),
		)
		board, err := boardJob.RunPast(ctx)
		if err != nil {
			return fmt.Errorf("falha ao gerar tabuleiro: %w", err)
		}
		fmt.Printf("Tabuleiro %s gerado (id %d)\n", board.PlayDate.Format("2006-01-02"), board.ID)
		return nil
	}

	if *serveFlag {
		address := os.Getenv("HTTP_PORT")
		if address == "" {
			address = ":8080"
		}
		boardHandler := handler.NewBoardHandler(dependencies.BoardService)
		healthHandler := handler.NewHealthHandler(dependencies.DB, dependencies.Redis)
		httpServer := appserver.NewWithHealth(address, boardHandler, healthHandler)
		if err := runHTTPServer(httpServer); err != nil {
			return fmt.Errorf("falha no servidor HTTP: %w", err)
		}
	}

	return nil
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
