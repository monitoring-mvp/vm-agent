package store

import (
	"sync"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type InMemoryLogEntryRepository struct {
	mu         sync.RWMutex
	maxEntries int
	entries    []entity.LogEntry
}

func NewInMemoryLogEntryRepository(maxEntries int) *InMemoryLogEntryRepository {
	if maxEntries <= 0 {
		maxEntries = 1
	}

	return &InMemoryLogEntryRepository{
		maxEntries: maxEntries,
		entries:    make([]entity.LogEntry, 0, maxEntries),
	}
}

var _ appout.LogEntryRepository = (*InMemoryLogEntryRepository)(nil)

func (r *InMemoryLogEntryRepository) Append(entry entity.LogEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries = append(r.entries, entry)

	if overflow := len(r.entries) - r.maxEntries; overflow > 0 {
		trimmed := make([]entity.LogEntry, len(r.entries)-overflow)
		copy(trimmed, r.entries[overflow:])
		r.entries = trimmed
	}

	return nil
}

func (r *InMemoryLogEntryRepository) Recent(limit int) []entity.LogEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.entries) == 0 {
		return []entity.LogEntry{}
	}

	if limit <= 0 || limit > len(r.entries) {
		limit = len(r.entries)
	}

	start := len(r.entries) - limit
	entries := make([]entity.LogEntry, limit)
	copy(entries, r.entries[start:])

	return entries
}
