package out

import (
	"context"

	"github.com/monitoring-mvp/vm-agent/internal/domain/valueobject"
)

type MetricCollector interface {
	Collect(ctx context.Context) (valueobject.ResourceUsage, error)
}
