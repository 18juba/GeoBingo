package jobs

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestSchedulerSkipsOverlappingRuns(t *testing.T) {
	scheduler := newCron(time.UTC)
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32

	_, err := scheduler.AddFunc("@every 10ms", func() {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
	})
	if err != nil {
		t.Fatalf("falha ao registrar job de teste: %v", err)
	}

	scheduler.Start()
	defer func() {
		close(release)
		<-scheduler.Stop().Done()
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("o job não iniciou no tempo esperado")
	}

	time.Sleep(50 * time.Millisecond)
	if got := calls.Load(); got != 1 {
		t.Fatalf("esperava uma execução concorrente, recebeu %d", got)
	}
}
