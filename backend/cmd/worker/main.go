package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"GeoBingo/internal/app"
	"GeoBingo/internal/jobs"
)

const defaultGameMode = "geography"

func main() {
	if err := run(); err != nil {
		log.Printf("%v", err)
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

	dependencies, err := app.New(ctx)
	if err != nil {
		return fmt.Errorf("falha ao inicializar dependências: %w", err)
	}
	defer dependencies.Close()

	gameMode := os.Getenv("GAME_MODE")
	if gameMode == "" {
		gameMode = defaultGameMode
	}
	schedule := os.Getenv("BOARD_GENERATION_SCHEDULE")

	dailyJob := jobs.NewDailyBoardJob(
		dependencies.BoardService,
		gameMode,
		dependencies.Location,
		jobs.DefaultRetryConfig(),
		log.Default(),
	)
	recoveryErr := dailyJob.Recover(ctx)
	if *onceFlag {
		return recoveryErr
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if recoveryErr != nil {
		log.Printf("a recuperação inicial terminou com erro; o worker continuará ativo: %v", recoveryErr)
	}

	scheduler, err := jobs.NewScheduler(dailyJob, schedule, dependencies.Location, log.Default())
	if err != nil {
		return err
	}
	log.Printf("Worker ativo para o modo %q com agendamento %q", gameMode, scheduleOrDefault(schedule))
	return scheduler.Run(ctx)
}

func scheduleOrDefault(schedule string) string {
	if schedule == "" {
		return jobs.DefaultBoardGenerationSchedule
	}
	return schedule
}
