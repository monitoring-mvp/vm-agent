package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type PostgresMetricSnapshotRepository struct {
	pool    *pgxpool.Pool
	cleaner *postgresRetentionCleaner
}

func NewPostgresMetricSnapshotRepository(
	pool *pgxpool.Pool,
	cleaner *postgresRetentionCleaner,
) *PostgresMetricSnapshotRepository {
	return &PostgresMetricSnapshotRepository{
		pool:    pool,
		cleaner: cleaner,
	}
}

var _ appout.MetricSnapshotRepository = (*PostgresMetricSnapshotRepository)(nil)

func (r *PostgresMetricSnapshotRepository) Save(metric entity.MetricSnapshot) error {
	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	payload, err := json.Marshal(metric)
	if err != nil {
		return fmt.Errorf("marshal metric snapshot: %w", err)
	}

	_, err = r.pool.Exec(
		ctx,
		`INSERT INTO metric_snapshots (captured_at, snapshot_json)
		 VALUES ($1, $2)
		 ON CONFLICT (captured_at)
		 DO UPDATE SET snapshot_json = EXCLUDED.snapshot_json`,
		metric.CapturedAt,
		payload,
	)
	if err != nil {
		return fmt.Errorf("save metric snapshot: %w", err)
	}

	r.cleaner.maybeRun()
	return nil
}

func (r *PostgresMetricSnapshotRepository) Latest() (entity.MetricSnapshot, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	var payload []byte
	err := r.pool.QueryRow(
		ctx,
		`SELECT snapshot_json
		 FROM metric_snapshots
		 ORDER BY captured_at DESC
		 LIMIT 1`,
	).Scan(&payload)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.MetricSnapshot{}, false
		}
		return entity.MetricSnapshot{}, false
	}

	snapshot, err := unmarshalMetricSnapshot(payload)
	if err != nil {
		return entity.MetricSnapshot{}, false
	}

	return snapshot, true
}

func (r *PostgresMetricSnapshotRepository) History(limit int) []entity.MetricSnapshot {
	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	if limit <= 0 {
		limit = 1
	}

	rows, err := r.pool.Query(
		ctx,
		`SELECT snapshot_json
		 FROM metric_snapshots
		 ORDER BY captured_at DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return []entity.MetricSnapshot{}
	}
	defer rows.Close()

	snapshots := make([]entity.MetricSnapshot, 0, limit)

	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return []entity.MetricSnapshot{}
		}

		snapshot, err := unmarshalMetricSnapshot(payload)
		if err != nil {
			return []entity.MetricSnapshot{}
		}

		snapshots = append(snapshots, snapshot)
	}

	if rows.Err() != nil {
		return []entity.MetricSnapshot{}
	}

	slices.Reverse(snapshots)
	return snapshots
}

func unmarshalMetricSnapshot(payload []byte) (entity.MetricSnapshot, error) {
	var snapshot entity.MetricSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		return entity.MetricSnapshot{}, fmt.Errorf("unmarshal metric snapshot: %w", err)
	}

	return snapshot, nil
}
