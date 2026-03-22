package out

import (
	"context"

	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type MetricSender interface {
	Send(ctx context.Context, metric entity.MetricSnapshot) error
}
