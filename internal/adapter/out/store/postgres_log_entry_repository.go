package store

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type PostgresLogEntryRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresLogEntryRepository(pool *pgxpool.Pool) *PostgresLogEntryRepository {
	return &PostgresLogEntryRepository{pool: pool}
}

var _ appout.LogEntryRepository = (*PostgresLogEntryRepository)(nil)

func (r *PostgresLogEntryRepository) Append(entry entity.LogEntry) error {
	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO log_entries (timestamp, level, source, message)
		 VALUES ($1, $2, $3, $4)`,
		entry.Timestamp,
		entry.Level,
		entry.Source,
		entry.Message,
	)
	return err
}

func (r *PostgresLogEntryRepository) Recent(limit int) []entity.LogEntry {
	ctx, cancel := context.WithTimeout(context.Background(), postgresOperationTimeout)
	defer cancel()

	if limit <= 0 {
		limit = 1
	}

	rows, err := r.pool.Query(
		ctx,
		`SELECT timestamp, level, source, message
		 FROM log_entries
		 ORDER BY timestamp DESC, id DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return []entity.LogEntry{}
	}
	defer rows.Close()

	entries := make([]entity.LogEntry, 0, limit)

	for rows.Next() {
		var entry entity.LogEntry
		if err := rows.Scan(&entry.Timestamp, &entry.Level, &entry.Source, &entry.Message); err != nil {
			return []entity.LogEntry{}
		}

		entries = append(entries, entry)
	}

	if rows.Err() != nil {
		return []entity.LogEntry{}
	}

	slices.Reverse(entries)
	return entries
}
