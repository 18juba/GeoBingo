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
	"sync"
	"syscall"
	"time"

	"GeoBingo/internal/app"
	"GeoBingo/internal/database"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/modules/boards/jobs"
	"GeoBingo/internal/modules/catalog"
	"GeoBingo/internal/modules/catalog/importer"
	"GeoBingo/internal/observability"
	appserver "GeoBingo/internal/server"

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
	seedFlag := flag.Bool("seed", false, "Importa países, Brasileirão e CONMEBOL para o banco de dados e sai")
	generateNextFlag := flag.Bool("generate-next-board", false, "Gera o tabuleiro de amanhã e sai")
	generateDateFlag := flag.String("generate-board", "", "Gera o tabuleiro da data informada (AAAA-MM-DD) e sai")
	themeFlag := flag.String("theme", defaultGameMode, "Tema do tabuleiro")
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
	if operations == 0 {
		return errors.New("informe uma operação: -serve, -seed, -generate-next-board ou -generate-board")
	}
	if operations > 1 {
		return errors.New("apenas uma operação pode ser executada por vez")
	}

	ctx := context.Background()
	if *seedFlag {
		seedContext, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		pool, err := database.NewPostgresPool(seedContext)
		if err != nil {
			return err
		}
		defer pool.Close()
		countriesPath := os.Getenv("COUNTRIES_JSON_PATH")
		if countriesPath == "" {
			countriesPath = "countries.json"
		}
		if err := importer.RunSeeder(seedContext, pool, countriesPath); err != nil {
			return fmt.Errorf("falha no seed de países: %w", err)
		}
		derivedFacts, err := importer.RunCountryFactsSeeder(seedContext, pool, countriesPath)
		if err != nil {
			return fmt.Errorf("falha no seed de curiosidades derivadas: %w", err)
		}
		fmt.Printf("Seed de curiosidades derivadas concluído: %d registros.\n", derivedFacts)
		curatedPath := os.Getenv("CURATED_FACTS_JSON_PATH")
		if curatedPath == "" {
			const defaultCuratedFactsPath = "data/facts/geography.curated.json"
			if _, statErr := os.Stat(defaultCuratedFactsPath); statErr == nil {
				curatedPath = defaultCuratedFactsPath
			}
		}
		if curatedPath != "" {
			curatedCount, err := catalog.NewService(pool).ImportCuratedFactsFile(seedContext, defaultGameMode, curatedPath, false)
			if err != nil {
				return fmt.Errorf("falha no seed de curiosidades curadas: %w", err)
			}
			fmt.Printf("Seed de curiosidades curadas concluído: %d registros.\n", curatedCount)
		}
		result, err := importer.RunBrasileiraoSeeder(seedContext, pool, os.Getenv("BRASILEIRAO_JSON_PATH"))
		if err != nil {
			return fmt.Errorf("falha no seed do Brasileirão: %w", err)
		}
		fmt.Printf("Seed do Brasileirão concluído: %d clubes, %d temporadas, %d partidas.\n", result.Clubs, result.Seasons, result.Matches)
		continental, err := importer.RunConmebolSeeder(seedContext, pool, os.Getenv("CONMEBOL_JSON_PATH"))
		if err != nil {
			return fmt.Errorf("falha no seed da CONMEBOL: %w", err)
		}
		fmt.Printf("Seed da CONMEBOL concluído: %d clubes, %d temporadas, %d partidas.\n", continental.Clubs, continental.Seasons, continental.Matches)
		return nil
	}
	logger := slog.Default()
	metrics := observability.NewMetrics("api")
	dependencies, err := app.NewWithObservability(ctx, logger, metrics)
	if err != nil {
		return fmt.Errorf("falha ao inicializar dependências: %w", err)
	}
	defer dependencies.Close()

	if *generateNextFlag {
		dailyJob := jobs.NewDailyBoardJobWithObserver(
			dependencies.Modules.Boards,
			*themeFlag,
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
			dependencies.Modules.Boards,
			*themeFlag,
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
		metrics.SetDependency("postgres", true)
		metrics.SetDependency("redis", dependencies.Redis != nil)
		healthHandler := handler.NewHealthHandlerWithMetrics(dependencies.DB, dependencies.Redis, metrics)
		httpServer := dependencies.Modules.HTTPServer(address, healthHandler, metrics, logger)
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
		shutdownErr := shutdownHTTPServers(servers)
		return errors.Join(err, shutdownErr)
	case <-shutdownSignal.Done():
		return shutdownHTTPServers(servers)
	}
}

func shutdownHTTPServers(servers []*http.Server) error {
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	errs := make([]error, len(servers))
	var wg sync.WaitGroup
	for i, srv := range servers {
		if srv == nil {
			continue
		}
		wg.Add(1)
		go func(idx int, server *http.Server) {
			defer wg.Done()
			errs[idx] = server.Shutdown(shutdownContext)
		}(i, srv)
	}
	wg.Wait()
	return errors.Join(errs...)
}
