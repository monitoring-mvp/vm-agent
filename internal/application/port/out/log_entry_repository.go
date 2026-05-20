package out

import "github.com/monitoring-mvp/vm-agent/internal/domain/entity"

type LogEntryRepository interface {
	Append(entry entity.LogEntry) error
	Recent(limit int) []entity.LogEntry
}
