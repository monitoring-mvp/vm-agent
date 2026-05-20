package store

import (
	"context"
	"testing"
	"time"
)

func TestPostgresRetentionCleanerRunsAtMostEveryTenMinutes(t *testing.T) {
	now := time.Date(2026, time.April, 22, 12, 0, 0, 0, time.UTC)
	cutoffs := make([]time.Time, 0, 2)

	cleaner := newPostgresRetentionCleaner(14*24*time.Hour, testLogger{}, func(_ context.Context, cutoff time.Time) error {
		cutoffs = append(cutoffs, cutoff)
		return nil
	})
	cleaner.now = func() time.Time { return now }

	cleaner.maybeRun()
	cleaner.maybeRun()

	if len(cutoffs) != 1 {
		t.Fatalf("expected cleanup to run once before interval expiry, got %d", len(cutoffs))
	}

	expectedFirstCutoff := now.Add(-14 * 24 * time.Hour)
	if !cutoffs[0].Equal(expectedFirstCutoff) {
		t.Fatalf("expected first cutoff %s, got %s", expectedFirstCutoff, cutoffs[0])
	}

	now = now.Add(retentionCleanupInterval + time.Minute)
	cleaner.maybeRun()

	if len(cutoffs) != 2 {
		t.Fatalf("expected cleanup to run again after interval expiry, got %d runs", len(cutoffs))
	}

	expectedSecondCutoff := now.Add(-14 * 24 * time.Hour)
	if !cutoffs[1].Equal(expectedSecondCutoff) {
		t.Fatalf("expected second cutoff %s, got %s", expectedSecondCutoff, cutoffs[1])
	}
}

type testLogger struct{}

func (testLogger) Info(string, ...any)  {}
func (testLogger) Error(string, ...any) {}
func (testLogger) Warn(string, ...any)  {}
