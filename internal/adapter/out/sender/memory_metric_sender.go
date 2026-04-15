package sender

import (
	"context"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type MemoryMetricSender struct {
	repository appout.MetricSnapshotRepository
}

func NewMemoryMetricSender(repository appout.MetricSnapshotRepository) *MemoryMetricSender {
	return &MemoryMetricSender{repository: repository}
}

func (s *MemoryMetricSender) Send(ctx context.Context, metric entity.MetricSnapshot) error {
	_ = ctx
	return s.repository.Save(metric)
}
