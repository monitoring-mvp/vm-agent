package out

import "github.com/monitoring-mvp/vm-agent/internal/domain/entity"

type MetricSnapshotRepository interface {
	Save(metric entity.MetricSnapshot) error
	Latest() (entity.MetricSnapshot, bool)
	History(limit int) []entity.MetricSnapshot
}
