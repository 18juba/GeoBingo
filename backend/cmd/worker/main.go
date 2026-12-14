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
	"strings"
	"syscall"
	"time"

	"GeoBingo/internal/app"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/modules/boards/jobs"
	"GeoBingo/internal/observability"
	appserver "GeoBingo/internal/server"

	"github.com/joho/godotenv"
)

const defaultGameThemes = "geography,football_brasileirao,football_conmebol"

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

	themes, err := parseGameThemes(os.Getenv("GAME_THEMES"))
	if err != nil {
		return err
	}
	schedule := os.Getenv("BOARD_GENERATION_SCHEDULE")
	dailyJob := &jobs.ThemeJobs{}
	for _, theme := range themes {
		dailyJob.Jobs = append(dailyJob.Jobs, jobs.NewDailyBoardJobWithObserver(dependencies.Modules.Boards, theme, dependencies.Location, jobs.DefaultRetryConfig(), logger, metrics, jobs.TriggerCron))
	}
	if *onceFlag {
		return dailyJob.Recover(ctx)
	}

	metrics.SetDependency("postgres", true)
	status := observability.NewWorkerStatus()

	scheduler, err := jobs.NewScheduler(dailyJob, schedule, dependencies.Location, logger)
	if err != nil {
		return err
	}
	reconcileSchedule := strings.TrimSpace(os.Getenv("BOARD_RECONCILE_SCHEDULE"))
	if reconcileSchedule == "" {
		reconcileSchedule = jobs.DefaultBoardReconcileSchedule
	}
	if err := scheduler.AddPeriodicTask("board_reconciliation", reconcileSchedule, func(runCtx context.Context) error {
		if err := dailyJob.Reconcile(runCtx); err != nil {
			return err
		}
		status.MarkReady()
		return nil
	}); err != nil {
		return err
	}
	pruneSchedule := strings.TrimSpace(os.Getenv("SESSION_PRUNE_SCHEDULE"))
	if pruneSchedule == "" {
		pruneSchedule = jobs.DefaultSessionPruneSchedule
	}
	if err := scheduler.AddPeriodicTask("session_pruning", pruneSchedule, func(runCtx context.Context) error {
		pruneCtx, cancel := context.WithTimeout(runCtx, 2*time.Minute)
		defer cancel()
		removed, err := dependencies.Modules.Gameplay.PruneSessions(pruneCtx)
		if err != nil {
			return err
		}
		if removed > 0 {
			logger.Info("sessões expiradas removidas", "removed", removed)
		}
		return nil
	}); err != nil {
		return err
	}

	workerPort := os.Getenv("WORKER_HTTP_PORT")
	if workerPort == "" {
		workerPort = ":9091"
	}
	healthHandler := handler.NewWorkerHealthHandlerWithDeps(status, dependencies.DB, metrics)
	adminServer := appserver.NewWorkerAdminServer(workerPort, healthHandler, metrics)

	logger.Info("worker configurado", "themes", themes, "schedule", scheduleOrDefault(schedule), "admin_address", workerPort)
	return runWorker(ctx, dailyJob.Recover, scheduler, adminServer, status, logger)
}

func runWorker(ctx context.Context, recoverFn func(context.Context) error, scheduler *jobs.Scheduler, adminServer *http.Server, status *observability.WorkerStatus, logger *slog.Logger) error {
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

	// Start health/metrics listener immediately so /health/live and /metrics are reachable during startup recovery.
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
		recoveredOK := true
		if recoverFn != nil {
			if err := recoverFn(workerContext); err != nil {
				recoveredOK = false
				if workerContext.Err() != nil {
					schedulerErrors <- workerContext.Err()
					return
				}
				logger.Error("a recuperação inicial terminou com erro; aguardando reconciliação para marcar ready", "error", err)
			}
		}
		schedulerErrors <- scheduler.RunWithStarted(workerContext, func() {
			if recoveredOK {
				status.MarkReady()
			}
		})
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
		cancel()
		shutdownErr := shutdownWorkerServer(adminServer)
		if ctx.Err() != nil {
			return shutdownErr
		}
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

// Empty configuration enables both modes. Reject typos before starting jobs.
func parseGameThemes(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		value = defaultGameThemes
	}
	themes := []string{}
	seen := map[string]bool{}
	for _, part := range strings.Split(value, ",") {
		theme := strings.ToLower(strings.TrimSpace(part))
		if theme != "geography" && theme != "football_brasileirao" && theme != "football_conmebol" {
			return nil, fmt.Errorf("GAME_THEMES: tema inválido %q", part)
		}
		if !seen[theme] {
			themes = append(themes, theme)
			seen[theme] = true
		}
	}
	return themes, nil
}
