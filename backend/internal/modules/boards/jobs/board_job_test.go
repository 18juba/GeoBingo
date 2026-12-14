package jobs

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/boards"
)

type boardGeneratorStub struct {
	mu          sync.Mutex
	ensureCalls []boardGenerationCall
	pastCalls   []boardGenerationCall
	ensureErrs  []error
	pastErrs    []error
}

type blockingBoardGenerator struct {
	started chan struct{}
}

type boardGenerationCall struct {
	gameMode string
	date     time.Time
}

func (s *boardGeneratorStub) GeneratePastBoard(_ context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pastCalls = append(s.pastCalls, boardGenerationCall{gameMode: gameMode, date: date})
	return s.result(date, &s.pastErrs)
}

func (s *boardGeneratorStub) EnsureBoardForDate(_ context.Context, gameMode string, date time.Time) (*models.DailyBoard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureCalls = append(s.ensureCalls, boardGenerationCall{gameMode: gameMode, date: date})
	return s.result(date, &s.ensureErrs)
}

func (s *boardGeneratorStub) result(date time.Time, errorsQueue *[]error) (*models.DailyBoard, error) {
	if len(*errorsQueue) > 0 {
		err := (*errorsQueue)[0]
		*errorsQueue = (*errorsQueue)[1:]
		if err != nil {
			return nil, err
		}
	}
	return &models.DailyBoard{PlayDate: date}, nil
}

func (s *blockingBoardGenerator) GeneratePastBoard(ctx context.Context, _ string, _ time.Time) (*models.DailyBoard, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (s *blockingBoardGenerator) EnsureBoardForDate(ctx context.Context, _ string, _ time.Time) (*models.DailyBoard, error) {
	close(s.started)
	<-ctx.Done()
	return nil, ctx.Err()
}

func testRetryConfig() RetryConfig {
	config := NoRetryConfig()
	config.Attempts = 3
	config.Delays = []time.Duration{0, 0, 0}
	config.AttemptTimeout = time.Second
	config.Sleep = func(context.Context, time.Duration) error { return nil }
	config.Retryable = func(error) bool { return true }
	return config
}

func TestBoardJobPropagatesModeAndDate(t *testing.T) {
	repo := &boardGeneratorStub{}
	date := time.Date(2026, time.September, 10, 0, 0, 0, 0, time.UTC)
	job := NewBoardJob(repo, "geography", date, NoRetryConfig(), nil)

	if _, err := job.Run(context.Background()); err != nil {
		t.Fatalf("esperava geração do tabuleiro, recebeu erro: %v", err)
	}
	if len(repo.ensureCalls) != 1 {
		t.Fatalf("esperava uma chamada, recebeu %d", len(repo.ensureCalls))
	}
	if got := repo.ensureCalls[0]; got.gameMode != "geography" || !got.date.Equal(date) {
		t.Fatalf("parâmetros inesperados: %#v", got)
	}
}

func TestBoardJobPastUsesPastOperation(t *testing.T) {
	repo := &boardGeneratorStub{}
	date := time.Date(2026, time.September, 10, 0, 0, 0, 0, time.UTC)
	job := NewBoardJob(repo, "geography", date, NoRetryConfig(), nil)

	if _, err := job.RunPast(context.Background()); err != nil {
		t.Fatalf("esperava geração do tabuleiro passado, recebeu erro: %v", err)
	}
	if len(repo.pastCalls) != 1 || len(repo.ensureCalls) != 0 {
		t.Fatalf("esperava apenas a operação de data passada: passado=%d ensure=%d", len(repo.pastCalls), len(repo.ensureCalls))
	}
}

func TestDailyBoardJobCalculatesTomorrowInConfiguredTimezone(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar fuso: %v", err)
	}
	now := time.Date(2026, time.September, 14, 23, 30, 0, 0, location)
	repo := &boardGeneratorStub{}
	job := NewDailyBoardJob(repo, "geography", location, NoRetryConfig(), nil)
	job.now = func() time.Time { return now }

	if _, err := job.Run(context.Background()); err != nil {
		t.Fatalf("esperava geração do próximo tabuleiro, recebeu erro: %v", err)
	}
	if len(repo.ensureCalls) != 1 {
		t.Fatalf("esperava uma chamada, recebeu %d", len(repo.ensureCalls))
	}
	expected := time.Date(2026, time.September, 15, 0, 0, 0, 0, time.UTC)
	if got := repo.ensureCalls[0].date; !got.Equal(expected) {
		t.Fatalf("esperava amanhã em %s, recebeu %s", expected, got)
	}
}

func TestDailyBoardJobRecoversTodayAndTomorrow(t *testing.T) {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar fuso: %v", err)
	}
	now := time.Date(2026, time.September, 14, 1, 0, 0, 0, time.UTC)
	repo := &boardGeneratorStub{}
	job := NewDailyBoardJob(repo, "geography", location, NoRetryConfig(), nil)
	job.now = func() time.Time { return now }

	if err := job.Recover(context.Background()); err != nil {
		t.Fatalf("esperava recuperação sem erro, recebeu: %v", err)
	}
	if len(repo.ensureCalls) != 2 {
		t.Fatalf("esperava duas chamadas, recebeu %d", len(repo.ensureCalls))
	}
	expectedToday := time.Date(2026, time.September, 13, 0, 0, 0, 0, time.UTC)
	expectedTomorrow := time.Date(2026, time.September, 14, 0, 0, 0, 0, time.UTC)
	if !repo.ensureCalls[0].date.Equal(expectedToday) || !repo.ensureCalls[1].date.Equal(expectedTomorrow) {
		t.Fatalf("datas inesperadas na recuperação: %#v", repo.ensureCalls)
	}
}

func TestBoardJobRetriesAndSucceedsOnEachAttempt(t *testing.T) {
	tests := []struct {
		name      string
		errs      []error
		wantCalls int
	}{
		{name: "primeira", errs: []error{nil}, wantCalls: 1},
		{name: "segunda", errs: []error{errors.New("falha transitória"), nil}, wantCalls: 2},
		{name: "terceira", errs: []error{errors.New("falha 1"), errors.New("falha 2"), nil}, wantCalls: 3},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &boardGeneratorStub{ensureErrs: test.errs}
			job := NewBoardJob(repo, "geography", time.Now(), testRetryConfig(), nil)

			if _, err := job.Run(context.Background()); err != nil {
				t.Fatalf("esperava sucesso, recebeu: %v", err)
			}
			if len(repo.ensureCalls) != test.wantCalls {
				t.Fatalf("esperava %d tentativas, recebeu %d", test.wantCalls, len(repo.ensureCalls))
			}
		})
	}
}

func TestBoardJobFailsAfterThreeAttempts(t *testing.T) {
	repo := &boardGeneratorStub{
		ensureErrs: []error{
			errors.New("falha 1"),
			errors.New("falha 2"),
			errors.New("falha 3"),
		},
	}
	job := NewBoardJob(repo, "geography", time.Now(), testRetryConfig(), nil)

	_, err := job.Run(context.Background())
	if err == nil {
		t.Fatal("esperava erro após três tentativas")
	}
	if !strings.Contains(err.Error(), "após 3 tentativas") {
		t.Fatalf("mensagem inesperada: %v", err)
	}
	if len(repo.ensureCalls) != 3 {
		t.Fatalf("esperava três tentativas, recebeu %d", len(repo.ensureCalls))
	}
}

func TestBoardJobStopsWhenContextIsCanceled(t *testing.T) {
	repo := &boardGeneratorStub{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	job := NewBoardJob(repo, "geography", time.Now(), testRetryConfig(), nil)

	_, err := job.Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("esperava context.Canceled, recebeu: %v", err)
	}
	if len(repo.ensureCalls) != 0 {
		t.Fatalf("não esperava chamadas com contexto cancelado, recebeu %d", len(repo.ensureCalls))
	}
}

func TestBoardJobCancelsRunningAttemptWithContext(t *testing.T) {
	repo := &blockingBoardGenerator{started: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	job := NewBoardJob(repo, "geography", time.Now(), testRetryConfig(), nil)

	go func() {
		_, err := job.Run(ctx)
		result <- err
	}()

	select {
	case <-repo.started:
	case <-time.After(time.Second):
		t.Fatal("a tentativa não iniciou no tempo esperado")
	}
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("esperava context.Canceled, recebeu: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("o job não foi cancelado")
	}
}

func TestBoardJobDoesNotRetryInvalidPastDate(t *testing.T) {
	repo := &boardGeneratorStub{pastErrs: []error{boards.ErrBoardDateMustBeInThePast}}
	config := testRetryConfig()
	config.Retryable = defaultRetryable
	job := NewBoardJob(repo, "geography", time.Now(), config, nil)

	_, err := job.RunPast(context.Background())
	if !errors.Is(err, boards.ErrBoardDateMustBeInThePast) {
		t.Fatalf("esperava erro de data no passado, recebeu: %v", err)
	}
	if len(repo.pastCalls) != 1 {
		t.Fatalf("não deveria repetir erro de validação, recebeu %d chamadas", len(repo.pastCalls))
	}
}
