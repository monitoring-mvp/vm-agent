package sender

import (
	"context"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type RealtimeMetricSender struct {
	publisher appout.MetricStreamPublisher
}

func NewRealtimeMetricSender(publisher appout.MetricStreamPublisher) *RealtimeMetricSender {
	return &RealtimeMetricSender{publisher: publisher}
}

func (s *RealtimeMetricSender) Send(ctx context.Context, metric entity.MetricSnapshot) error {
	if s.publisher == nil {
		return nil
	}

	return s.publisher.Publish(ctx, metric)
}
