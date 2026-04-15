package store

import (
	"sync"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type InMemoryMetricSnapshotRepository struct {
	mu         sync.RWMutex
	maxHistory int
	latest     entity.MetricSnapshot
	hasLatest  bool
	history    []entity.MetricSnapshot
}

func NewInMemoryMetricSnapshotRepository(maxHistory int) *InMemoryMetricSnapshotRepository {
	if maxHistory <= 0 {
		maxHistory = 1
	}

	return &InMemoryMetricSnapshotRepository{
		maxHistory: maxHistory,
		history:    make([]entity.MetricSnapshot, 0, maxHistory),
	}
}

var _ appout.MetricSnapshotRepository = (*InMemoryMetricSnapshotRepository)(nil)

func (r *InMemoryMetricSnapshotRepository) Save(metric entity.MetricSnapshot) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.latest = metric
	r.hasLatest = true
	r.history = append(r.history, metric)

	if overflow := len(r.history) - r.maxHistory; overflow > 0 {
		trimmed := make([]entity.MetricSnapshot, len(r.history)-overflow)
		copy(trimmed, r.history[overflow:])
		r.history = trimmed
	}

	return nil
}

func (r *InMemoryMetricSnapshotRepository) Latest() (entity.MetricSnapshot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.hasLatest {
		return entity.MetricSnapshot{}, false
	}

	return r.latest, true
}

func (r *InMemoryMetricSnapshotRepository) History(limit int) []entity.MetricSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.history) == 0 {
		return []entity.MetricSnapshot{}
	}

	if limit <= 0 || limit > len(r.history) {
		limit = len(r.history)
	}

	start := len(r.history) - limit
	snapshots := make([]entity.MetricSnapshot, limit)
	copy(snapshots, r.history[start:])
	return snapshots
}
