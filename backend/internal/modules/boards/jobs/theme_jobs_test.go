package jobs

import (
	"GeoBingo/internal/engine"
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestThemeJobsRecoverAndRunAllModesDespiteFailure(t *testing.T) {
	themes := []string{"geography", "football_brasileirao", "football_conmebol"}
	generator := &boardGeneratorStub{ensureErrs: []error{engine.ErrNoValidBoard, engine.ErrNoValidBoard, nil, nil, nil, nil}}
	group := &ThemeJobs{}
	for _, theme := range themes {
		j := NewDailyBoardJob(generator, theme, time.UTC, NoRetryConfig(), nil)
		j.now = func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }
		group.Jobs = append(group.Jobs, j)
	}
	if err := group.Recover(context.Background()); !errors.Is(err, engine.ErrNoValidBoard) {
		t.Fatal(err)
	}
	if len(generator.ensureCalls) != 6 {
		t.Fatal(generator.ensureCalls)
	}
	seenRecover := map[string]map[int]bool{}
	for _, call := range generator.ensureCalls {
		if seenRecover[call.gameMode] == nil {
			seenRecover[call.gameMode] = map[int]bool{}
		}
		seenRecover[call.gameMode][call.date.Day()] = true
	}
	for _, theme := range themes {
		if !seenRecover[theme][20] || !seenRecover[theme][21] {
			t.Fatalf("tema %s sem recuperação completa de hoje/amanhã: %#v", theme, seenRecover)
		}
	}

	generator.ensureCalls = nil
	generator.ensureErrs = []error{nil, engine.ErrNoValidBoard, nil}
	if _, err := group.Run(context.Background()); !errors.Is(err, engine.ErrNoValidBoard) {
		t.Fatal(err)
	}
	if len(generator.ensureCalls) != 3 {
		t.Fatal(generator.ensureCalls)
	}
	seenRun := map[string]int{}
	for _, call := range generator.ensureCalls {
		seenRun[call.gameMode] = call.date.Day()
	}
	for _, theme := range themes {
		if seenRun[theme] != 21 {
			t.Fatalf("esperava dia 21 para %s, recebeu %#v", theme, seenRun)
		}
	}

	generator.ensureCalls = nil
	generator.ensureErrs = nil
	if err := group.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(generator.ensureCalls) != 3 {
		t.Fatalf("esperava 3 chamadas na reconciliação, recebeu %d", len(generator.ensureCalls))
	}
	for _, call := range generator.ensureCalls {
		if call.date.Day() != 20 {
			t.Fatalf("reconciliação deveria mirar hoje (20), recebeu %#v", call)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := group.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestThemeJobsRunPinsTomorrowAcrossMidnightRollover(t *testing.T) {
	generator := &boardGeneratorStub{}
	var calls atomic.Int32
	clock := func() time.Time {
		if calls.Add(1) == 1 {
			return time.Date(2026, 10, 20, 23, 55, 0, 0, time.UTC)
		}
		// Subsequent calls cross midnight into the next day.
		return time.Date(2026, 10, 21, 0, 2, 0, 0, time.UTC)
	}
	group := &ThemeJobs{}
	for _, theme := range []string{"geography", "football_brasileirao", "football_conmebol"} {
		j := NewDailyBoardJob(generator, theme, time.UTC, NoRetryConfig(), nil)
		j.now = clock
		group.Jobs = append(group.Jobs, j)
	}
	if _, err := group.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(generator.ensureCalls) != 3 {
		t.Fatalf("esperava 3 chamadas, recebeu %d", len(generator.ensureCalls))
	}
	for _, call := range generator.ensureCalls {
		if call.date.Day() != 21 {
			t.Fatalf("virada de meia-noite pulou o dia 21 para %s: recebeu %s", call.gameMode, call.date.Format("2006-01-02"))
		}
	}
}
