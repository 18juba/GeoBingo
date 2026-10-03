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
	"GeoBingo/internal/handler"
	"GeoBingo/internal/jobs"
	"GeoBingo/internal/observability"
	appserver "GeoBingo/internal/server"

	"github.com/joho/godotenv"
)

const defaultGameMode = "geography"

func main() {
	_ = godotenv.Load()
	logger := observability.NewLogger("worker")
	slog.SetDefault(logger)
	if err := run(); err != nil {
		logger.Error("worker encerrado com erro", "error", err)
		os.Exit(1)
	}
}

func run() error {
	onceFlag := new(bool)
	flagSet := flag.NewFlagSet("geobingo-worker", flag.ContinueOnError)
	flagSet.BoolVar(onceFlag, "once", false, "Executa a recuperação uma vez e encerra")
	if err := flagSet.Parse(os.Args[1:]); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.Default()
	metrics := observability.NewMetrics("worker")
	dependencies, err := app.NewWithObservability(ctx, logger, metrics)
	if err != nil {
		return fmt.Errorf("falha ao inicializar dependências: %w", err)
	}
	defer dependencies.Close()

	gameMode := os.Getenv("GAME_THEME")
	if gameMode == "" {
		gameMode = os.Getenv("GAME_MODE")
	}
	if gameMode == "" {
		gameMode = defaultGameMode
	}
	schedule := os.Getenv("BOARD_GENERATION_SCHEDULE")

	dailyJob := jobs.NewDailyBoardJobWithObserver(
		dependencies.BoardService,
		gameMode,
		dependencies.Location,
		jobs.DefaultRetryConfig(),
		logger,
		metrics,
		jobs.TriggerCron,
	)
	recoveryErr := dailyJob.Recover(ctx)
	if *onceFlag {
		return recoveryErr
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if recoveryErr != nil {
		logger.Error("a recuperação inicial terminou com erro; o worker continuará ativo", "error", recoveryErr)
	}

	scheduler, err := jobs.NewScheduler(dailyJob, schedule, dependencies.Location, logger)
	if err != nil {
		return err
	}

	workerPort := os.Getenv("WORKER_HTTP_PORT")
	if workerPort == "" {
		workerPort = ":9091"
	}
	status := observability.NewWorkerStatus()
	healthHandler := handler.NewWorkerHealthHandler(status)
	adminServer := appserver.NewWorkerAdminServer(workerPort, healthHandler, metrics)

	logger.Info("worker configurado", "game_mode", gameMode, "schedule", scheduleOrDefault(schedule), "admin_address", workerPort)
	return runWorker(ctx, scheduler, adminServer, status, logger)
}

func runWorker(ctx context.Context, scheduler *jobs.Scheduler, adminServer *http.Server, status *observability.WorkerStatus, logger *slog.Logger) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if scheduler == nil || adminServer == nil || status == nil {
		return errors.New("worker não configurado")
	}
	if logger == nil {
		logger = slog.Default()
	}

	workerContext, cancel := context.WithCancel(ctx)
	defer cancel()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("servidor administrativo do worker ouvindo", "address", adminServer.Addr)
		err := adminServer.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			serverErrors <- nil
			return
		}
		serverErrors <- err
	}()

	schedulerErrors := make(chan error, 1)
	go func() {
		schedulerErrors <- scheduler.RunWithStarted(workerContext, status.MarkReady)
	}()

	select {
	case err := <-serverErrors:
		cancel()
		shutdownErr := shutdownWorkerServer(adminServer)
		<-schedulerErrors
		if err != nil {
			return fmt.Errorf("servidor administrativo do worker: %w", err)
		}
		return shutdownErr
	case err := <-schedulerErrors:
		if ctx.Err() != nil {
			return nil
		}
		cancel()
		_ = shutdownWorkerServer(adminServer)
		return err
	case <-ctx.Done():
		cancel()
		shutdownErr := shutdownWorkerServer(adminServer)
		<-schedulerErrors
		return shutdownErr
	}
}

func shutdownWorkerServer(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}

func scheduleOrDefault(schedule string) string {
	if schedule == "" {
		return jobs.DefaultBoardGenerationSchedule
	}
	return schedule
}
