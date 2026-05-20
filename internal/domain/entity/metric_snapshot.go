package entity

import (
	"time"

	domainerrors "github.com/monitoring-mvp/vm-agent/internal/domain/errors"
)

type MetricSnapshot struct {
	AgentID          string          `json:"agentId"`
	Hostname         string          `json:"hostname"`
	IPAddress        string          `json:"ipAddress,omitempty"`
	OSName           string          `json:"osName,omitempty"`
	OSVersion        string          `json:"osVersion,omitempty"`
	Architecture     string          `json:"architecture,omitempty"`
	Environment      string          `json:"environment,omitempty"`
	AgentVersion     string          `json:"agentVersion,omitempty"`
	CapturedAt       time.Time       `json:"capturedAt"`
	CPUPercent       float64         `json:"cpuUsagePercent"`
	Load1            float64         `json:"load1,omitempty"`
	Load5            float64         `json:"load5,omitempty"`
	Load15           float64         `json:"load15,omitempty"`
	MemoryUsedBytes  uint64          `json:"memoryUsedBytes"`
	MemoryTotalBytes uint64          `json:"memoryTotalBytes"`
	MemoryPercent    float64         `json:"memoryUsagePercent"`
	DiskUsedBytes    uint64          `json:"diskUsedBytes"`
	DiskTotalBytes   uint64          `json:"diskTotalBytes"`
	DiskPercent      float64         `json:"diskUsagePercent"`
	NetworkRxBytes   uint64          `json:"networkRxBytes"`
	NetworkTxBytes   uint64          `json:"networkTxBytes"`
	UptimeSeconds    uint64          `json:"uptimeSeconds"`
	Processes        []ProcessMetric `json:"processes,omitempty"`
}

func (m MetricSnapshot) Validate() error {
	if m.AgentID == "" {
		return domainerrors.ErrInvalidAgentID
	}
	if m.Hostname == "" {
		return domainerrors.ErrInvalidHostname
	}
	if m.CapturedAt.IsZero() {
		return domainerrors.ErrInvalidCapturedAt
	}
	if m.CPUPercent < 0 || m.CPUPercent > 100 {
		return domainerrors.ErrInvalidCPUPercent
	}

	return nil
}
