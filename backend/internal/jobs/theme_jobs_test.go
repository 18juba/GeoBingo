package jobs

import (
	"GeoBingo/internal/engine"
	"context"
	"errors"
	"testing"
	"time"
)

func TestThemeJobsRecoverAndRunBothModesDespiteFailure(t *testing.T) {
	generator := &boardGeneratorStub{ensureErrs: []error{engine.ErrNoValidBoard, engine.ErrNoValidBoard, nil, nil}}
	group := &ThemeJobs{}
	for _, theme := range []string{"geography", "football"} {
		j := NewDailyBoardJob(generator, theme, time.UTC, NoRetryConfig(), nil)
		j.now = func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) }
		group.Jobs = append(group.Jobs, j)
	}
	if err := group.Recover(context.Background()); !errors.Is(err, engine.ErrNoValidBoard) {
		t.Fatal(err)
	}
	if len(generator.ensureCalls) != 4 {
		t.Fatal(generator.ensureCalls)
	}
	for i, call := range generator.ensureCalls {
		theme := "geography"
		if i >= 2 {
			theme = "football"
		}
		if call.gameMode != theme || call.date.Day() != 20+i%2 {
			t.Fatal(call)
		}
	}
	generator.ensureCalls = nil
	generator.ensureErrs = []error{engine.ErrNoValidBoard, nil}
	if _, err := group.Run(context.Background()); !errors.Is(err, engine.ErrNoValidBoard) {
		t.Fatal(err)
	}
	if len(generator.ensureCalls) != 2 || generator.ensureCalls[1].gameMode != "football" || generator.ensureCalls[1].date.Day() != 21 {
		t.Fatal(generator.ensureCalls)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := group.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
