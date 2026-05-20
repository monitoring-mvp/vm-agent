package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
)

const postgresOperationTimeout = 5 * time.Second

type PostgresPersistence struct {
	Snapshots appout.MetricSnapshotRepository
	Logs      appout.LogEntryRepository

	pool *pgxpool.Pool
}

func NewPostgresPersistence(
	postgresURL string,
	retentionDays int,
	logger appout.Logger,
) (*PostgresPersistence, error) {
	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, postgresURL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := ensurePostgresSchema(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	cleaner := newPostgresRetentionCleaner(time.Duration(retentionDays)*24*time.Hour, logger, func(ctx context.Context, cutoff time.Time) error {
		if _, err := pool.Exec(ctx, `DELETE FROM metric_snapshots WHERE captured_at < $1`, cutoff); err != nil {
			return fmt.Errorf("delete expired metric snapshots: %w", err)
		}

		if _, err := pool.Exec(ctx, `DELETE FROM log_entries WHERE timestamp < $1`, cutoff); err != nil {
			return fmt.Errorf("delete expired log entries: %w", err)
		}

		return nil
	})

	return &PostgresPersistence{
		Snapshots: NewPostgresMetricSnapshotRepository(pool, cleaner),
		Logs:      NewPostgresLogEntryRepository(pool),
		pool:      pool,
	}, nil
}

func (p *PostgresPersistence) Close() {
	if p == nil || p.pool == nil {
		return
	}

	p.pool.Close()
}

func ensurePostgresSchema(ctx context.Context, pool *pgxpool.Pool) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS metric_snapshots (
			id BIGSERIAL PRIMARY KEY,
			captured_at TIMESTAMPTZ NOT NULL UNIQUE,
			snapshot_json JSONB NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS metric_snapshots_captured_at_desc_idx ON metric_snapshots (captured_at DESC)`,
		`CREATE TABLE IF NOT EXISTS log_entries (
			id BIGSERIAL PRIMARY KEY,
			timestamp TIMESTAMPTZ NOT NULL,
			level TEXT NOT NULL,
			source TEXT NOT NULL,
			message TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS log_entries_timestamp_id_desc_idx ON log_entries (timestamp DESC, id DESC)`,
	}

	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("ensure postgres schema: %w", err)
		}
	}

	return nil
}
