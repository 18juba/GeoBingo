package game

import (
	"errors"
	"testing"
	"time"
)

func TestParseTheme(t *testing.T) {
	got, err := ParseTheme("  Football_Brasileirao ")
	if err != nil || got != "football_brasileirao" {
		t.Fatalf("esperava football_brasileirao, recebeu %q (%v)", got, err)
	}
	for _, invalid := range []string{"", "   ", "geo/1", "geo?x=1", "tema acento"} {
		if _, err := ParseTheme(invalid); !errors.Is(err, ErrInvalidTheme) {
			t.Fatalf("esperava ErrInvalidTheme para %q, recebeu %v", invalid, err)
		}
	}
}

func TestParseDateAndDateOnly(t *testing.T) {
	parsed, err := ParseDate("2026-04-15")
	if err != nil || parsed.Year() != 2026 || parsed.Month() != time.April || parsed.Day() != 15 {
		t.Fatalf("data inesperada: %v (%v)", parsed, err)
	}
	if _, err := ParseDate("2026-02-30"); !errors.Is(err, ErrInvalidDate) {
		t.Fatalf("esperava ErrInvalidDate, recebeu %v", err)
	}
	loc := time.FixedZone("BRT", -3*3600)
	sample := time.Date(2026, time.May, 2, 23, 45, 0, 0, loc)
	only := DateOnly(sample)
	if only.Location() != time.UTC || only.Hour() != 0 || only.Day() != 2 {
		t.Fatalf("DateOnly inesperado: %v", only)
	}
}

func TestNewClockHandlesNilLocation(t *testing.T) {
	clock := NewClock(nil)
	today := clock.Today()
	if today.Location() != time.UTC || today.Hour() != 0 || today.Minute() != 0 {
		t.Fatalf("Today() inesperado: %v", today)
	}
}
