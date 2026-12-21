package clock_test

import (
	"strings"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

func TestFromEnvEmptyIsSystemTime(t *testing.T) {
	c, err := clock.FromEnv("")
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	before := time.Now()
	got := c.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Fatalf("Now() = %v, want between %v and %v", got, before, after)
	}
}

func TestFromEnvStartsAtAppNowAndRuns(t *testing.T) {
	c, err := clock.FromEnv("2026-12-21T10:00:00+03:00")
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	start := time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC)

	first := c.Now()
	if first.Before(start) || first.After(start.Add(time.Second)) {
		t.Fatalf("Now() = %v, want about %v", first, start)
	}
	time.Sleep(20 * time.Millisecond)
	if elapsed := c.Now().Sub(first); elapsed < 20*time.Millisecond {
		t.Fatalf("time moved by %v after 20ms, want it to run", elapsed)
	}
}

func TestFromEnvRejectsInvalidValue(t *testing.T) {
	for _, value := range []string{"завтра", "2026-12-21", "2026-12-21T10:00:00"} {
		t.Run(value, func(t *testing.T) {
			_, err := clock.FromEnv(value)
			if err == nil {
				t.Fatalf("FromEnv(%q): want error", value)
			}
			if !strings.Contains(err.Error(), "APP_NOW") || !strings.Contains(err.Error(), "RFC 3339") {
				t.Fatalf("error %q should name APP_NOW and the RFC 3339 format", err)
			}
		})
	}
}

func TestStartingAtRunsWithBase(t *testing.T) {
	base := clock.NewFake(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))
	start := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	c := clock.StartingAt(start, base)

	if got := c.Now(); !got.Equal(start) {
		t.Fatalf("Now() = %v, want %v", got, start)
	}
	base.Advance(90 * time.Minute)
	if got, want := c.Now(), time.Date(2026, 12, 21, 11, 30, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("Now() after 90m = %v, want %v", got, want)
	}
}

func TestFakeStandsStillUntilAdvanced(t *testing.T) {
	start := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	c := clock.NewFake(start)

	time.Sleep(5 * time.Millisecond)
	if got := c.Now(); !got.Equal(start) {
		t.Fatalf("Now() = %v, want %v", got, start)
	}
	c.Advance(30 * time.Minute)
	if got, want := c.Now(), time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("Now() = %v, want %v", got, want)
	}
	c.Set(time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC))
	if got, want := c.Now(), time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("Now() after Set = %v, want %v", got, want)
	}
}
