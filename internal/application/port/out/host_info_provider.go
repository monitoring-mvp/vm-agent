package out

import (
	"context"

	"github.com/monitoring-mvp/vm-agent/internal/domain/valueobject"
)

type HostInfoProvider interface {
	Get(ctx context.Context) (valueobject.HostInfo, error)
}
