package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"GeoBingo/internal/models"
	"github.com/robfig/cron/v3"
)

const (
	DefaultBoardGenerationSchedule = "55 23 * * *"
	DefaultBoardReconcileSchedule  = "*/15 * * * *"
	DefaultSessionPruneSchedule    = "0 * * * *"
	DefaultReminderSchedule        = "5 * * * *"
)

type ScheduledBoardJob interface {
	Run(context.Context) (*models.DailyBoard, error)
}

type periodicTask struct {
	name     string
	schedule string
	run      func(context.Context) error
}

type Scheduler struct {
	dailyJob ScheduledBoardJob
	schedule string
	location *time.Location
	logger   *slog.Logger
	tasks    []periodicTask
}

func NewScheduler(dailyJob ScheduledBoardJob, schedule string, location *time.Location, logger *slog.Logger) (*Scheduler, error) {
	if dailyJob == nil {
		return nil, fmt.Errorf("job diário não configurado")
	}
	if strings.TrimSpace(schedule) == "" {
		schedule = DefaultBoardGenerationSchedule
	}
	if location == nil {
		location = time.UTC
	}
	if logger == nil {
		logger = slog.Default()
	}

	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	if _, err := parser.Parse(schedule); err != nil {
		return nil, fmt.Errorf("BOARD_GENERATION_SCHEDULE inválido: %w", err)
	}

	return &Scheduler{
		dailyJob: dailyJob,
		schedule: schedule,
		location: location,
		logger:   logger,
	}, nil
}

func (s *Scheduler) AddPeriodicTask(name, schedule string, fn func(context.Context) error) error {
	if s == nil {
		return fmt.Errorf("scheduler não configurado")
	}
	if strings.TrimSpace(name) == "" || fn == nil {
		return fmt.Errorf("tarefa periódica inválida")
	}
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	if _, err := parser.Parse(schedule); err != nil {
		return fmt.Errorf("agendamento inválido para %s: %w", name, err)
	}
	s.tasks = append(s.tasks, periodicTask{name: name, schedule: schedule, run: fn})
	return nil
}

func (s *Scheduler) Run(ctx context.Context) error {
	return s.RunWithStarted(ctx, nil)
}

func (s *Scheduler) RunWithStarted(ctx context.Context, onStarted func()) error {
	if s == nil || s.dailyJob == nil {
		return fmt.Errorf("scheduler não configurado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	scheduler := newCronWithLogger(s.location, s.logger)
	_, err := scheduler.AddFunc(s.schedule, func() {
		if _, err := s.dailyJob.Run(ctx); err != nil {
			s.logger.Error("falha no job diário de geração", "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("falha ao registrar o job diário: %w", err)
	}
	for _, task := range s.tasks {
		task := task
		_, err := scheduler.AddFunc(task.schedule, func() {
			if err := task.run(ctx); err != nil {
				s.logger.Error("falha na tarefa periódica", "task", task.name, "error", err)
			}
		})
		if err != nil {
			return fmt.Errorf("falha ao registrar tarefa %s: %w", task.name, err)
		}
	}

	scheduler.Start()
	if onStarted != nil {
		onStarted()
	}
	<-ctx.Done()
	<-scheduler.Stop().Done()
	return nil
}

func newCron(location *time.Location) *cron.Cron {
	return newCronWithLogger(location, slog.Default())
}

func newCronWithLogger(location *time.Location, logger *slog.Logger) *cron.Cron {
	if location == nil {
		location = time.UTC
	}
	if logger == nil {
		logger = slog.Default()
	}
	return cron.New(
		cron.WithLocation(location),
		cron.WithChain(
			cron.Recover(slogCronLogger{logger: logger}),
			cron.SkipIfStillRunning(slogCronLogger{logger: logger}),
		),
	)
}

type slogCronLogger struct {
	logger *slog.Logger
}

func (l slogCronLogger) Info(message string, keyValues ...interface{}) {
	l.logger.Info(message, keyValues...)
}

func (l slogCronLogger) Error(err error, message string, keyValues ...interface{}) {
	keyValues = append(keyValues, "error", err)
	l.logger.Error(message, keyValues...)
}
