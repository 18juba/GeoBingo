package jobs

import (
	"context"
	"testing"
	"time"

	"GeoBingo/internal/observability"
)

type jobObserverStub struct {
	attempts []string
	events   []observability.JobEvent
}

func (s *jobObserverStub) ObserveJobAttempt(job, gameMode, trigger string) {
	s.attempts = append(s.attempts, job+":"+gameMode+":"+trigger)
}

func (s *jobObserverStub) ObserveJobResult(event observability.JobEvent) {
	s.events = append(s.events, event)
}

func TestBoardJobReportsAttemptsAndResult(t *testing.T) {
	repo := &boardGeneratorStub{}
	observer := &jobObserverStub{}
	date := time.Date(2026, time.September, 19, 0, 0, 0, 0, time.UTC)
	job := NewBoardJobWithObserver(repo, "geography", date, NoRetryConfig(), nil, observer, TriggerCron)

	if _, err := job.Run(context.Background()); err != nil {
		t.Fatalf("esperava sucesso, recebeu: %v", err)
	}
	if len(observer.attempts) != 1 {
		t.Fatalf("esperava uma tentativa observada, recebeu %d", len(observer.attempts))
	}
	if len(observer.events) != 1 {
		t.Fatalf("esperava um resultado observado, recebeu %d", len(observer.events))
	}
	event := observer.events[0]
	if event.Trigger != TriggerCron || event.Result != "success" || event.Attempts != 1 || event.GameMode != "geography" {
		t.Fatalf("evento inesperado: %#v", event)
	}
}
