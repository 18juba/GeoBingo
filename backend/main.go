package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"GeoBingo/internal/app"
	"GeoBingo/internal/database"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/jobs"
	"GeoBingo/internal/observability"
	appserver "GeoBingo/internal/server"
	"GeoBingo/internal/service"

	"github.com/joho/godotenv"
)

const defaultGameMode = "geography"

func main() {
	_ = godotenv.Load()
	logger := observability.NewLogger("api")
	slog.SetDefault(logger)
	if err := run(); err != nil {
		logger.Error("aplicação encerrada com erro", "error", err)
		os.Exit(1)
	}
}

func run() error {
	seedFlag := flag.Bool("seed", false, "Roda o script para popular o banco de dados e sai")
	generateNextFlag := flag.Bool("generate-next-board", false, "Gera o tabuleiro de amanhã e sai")
	generateDateFlag := flag.String("generate-board", "", "Gera o tabuleiro da data informada (AAAA-MM-DD) e sai")
	gameModeFlag := flag.String("game-mode", defaultGameMode, "Modo de jogo do tabuleiro")
	themeFlag := flag.String("theme", "", "Tema do tabuleiro; alias de game-mode")
	serveFlag := flag.Bool("serve", false, "Inicia o servidor HTTP")
	flag.Parse()
	if *themeFlag != "" {
		*gameModeFlag = *themeFlag
	}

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
	logger := slog.Default()
	metrics := observability.NewMetrics("api")
	dependencies, err := app.NewWithObservability(ctx, logger, metrics)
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
		dailyJob := jobs.NewDailyBoardJobWithObserver(
			dependencies.BoardService,
			*gameModeFlag,
			dependencies.Location,
			jobs.DefaultRetryConfig(),
			logger,
			metrics,
			jobs.TriggerManual,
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
		boardJob := jobs.NewBoardJobWithObserver(
			dependencies.BoardService,
			*gameModeFlag,
			date,
			jobs.DefaultRetryConfig(),
			logger,
			metrics,
			jobs.TriggerManual,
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
		metricsAddress := os.Getenv("METRICS_PORT")
		if metricsAddress == "" {
			metricsAddress = ":9090"
		}
		boardHandler := handler.NewBoardHandler(dependencies.BoardService)
		healthHandler := handler.NewHealthHandlerWithMetrics(dependencies.DB, dependencies.Redis, metrics)
		httpServer := appserver.NewWithObservability(address, boardHandler, healthHandler, metrics, logger, handler.NewSessionHandler(service.NewSessionService(dependencies.GameRepository, dependencies.BoardService)))
		metricsServer := appserver.NewMetricsServer(metricsAddress, metrics)
		if err := runHTTPServers([]*http.Server{httpServer, metricsServer}, logger); err != nil {
			return fmt.Errorf("falha no servidor HTTP: %w", err)
		}
	}

	return nil
}

func runHTTPServers(servers []*http.Server, logger *slog.Logger) error {
	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverError := make(chan error, len(servers))
	for _, server := range servers {
		server := server
		go func() {
			logger.Info("servidor HTTP ouvindo", "address", server.Addr)
			err := server.ListenAndServe()
			if errors.Is(err, http.ErrServerClosed) {
				serverError <- nil
				return
			}
			serverError <- err
		}()
	}

	select {
	case err := <-serverError:
		stop()
		if shutdownErr := shutdownHTTPServers(servers); err == nil {
			return shutdownErr
		}
		return err
	case <-shutdownSignal.Done():
		return shutdownHTTPServers(servers)
	}
}

func shutdownHTTPServers(servers []*http.Server) error {
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, server := range servers {
		if err := server.Shutdown(shutdownContext); err != nil {
			return err
		}
	}
	return nil
}
