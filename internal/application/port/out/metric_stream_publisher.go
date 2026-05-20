package out

import (
	"context"

	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type MetricStreamPublisher interface {
	Publish(ctx context.Context, metric entity.MetricSnapshot) error
}
