package store

import (
	"context"
	"sync"
	"time"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
)

const retentionCleanupInterval = 10 * time.Minute

type postgresRetentionCleaner struct {
	logger    appout.Logger
	retention time.Duration
	cleanup   func(context.Context, time.Time) error
	now       func() time.Time

	mu      sync.Mutex
	nextRun time.Time
}

func newPostgresRetentionCleaner(
	retention time.Duration,
	logger appout.Logger,
	cleanup func(context.Context, time.Time) error,
) *postgresRetentionCleaner {
	return &postgresRetentionCleaner{
		logger:    logger,
		retention: retention,
		cleanup:   cleanup,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func (c *postgresRetentionCleaner) maybeRun() {
	if c == nil || c.cleanup == nil || c.retention <= 0 {
		return
	}

	now := c.now().UTC()

	c.mu.Lock()
	if !c.nextRun.IsZero() && now.Before(c.nextRun) {
		c.mu.Unlock()
		return
	}
	c.nextRun = now.Add(retentionCleanupInterval)
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	cutoff := now.Add(-c.retention)
	if err := c.cleanup(ctx, cutoff); err != nil && c.logger != nil {
		c.logger.Warn("postgres retention cleanup failed", "error", err)
	}
}
