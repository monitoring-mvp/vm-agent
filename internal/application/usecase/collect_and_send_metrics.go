package usecase

import (
	"context"
	"errors"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type CollectAndSendMetricsUseCase struct {
	Collector appout.MetricCollector
	Sender    appout.MetricSender
	Clock     appout.Clock
	HostInfo  appout.HostInfoProvider
	Logger    appout.Logger
}

func (uc *CollectAndSendMetricsUseCase) Execute(ctx context.Context) error {
	usage, err := uc.Collector.Collect(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		uc.Logger.Error("failed to collect metrics", "error", err)
		return err
	}

	host, err := uc.HostInfo.Get(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		uc.Logger.Error("failed to get host info", "error", err)
		return err
	}

	snapshot := entity.MetricSnapshot{
		AgentID:          host.AgentID,
		Hostname:         host.Hostname,
		IPAddress:        host.IPAddress,
		OSName:           host.OSName,
		OSVersion:        host.OSVersion,
		Architecture:     host.Architecture,
		Environment:      host.Environment,
		AgentVersion:     host.AgentVersion,
		CapturedAt:       uc.Clock.NowUTC(),
		CPUPercent:       usage.CPUPercent,
		Load1:            usage.Load1,
		Load5:            usage.Load5,
		Load15:           usage.Load15,
		MemoryUsedBytes:  usage.MemoryUsedBytes,
		MemoryTotalBytes: usage.MemoryTotalBytes,
		MemoryPercent:    usage.MemoryPercent,
		DiskUsedBytes:    usage.DiskUsedBytes,
		DiskTotalBytes:   usage.DiskTotalBytes,
		DiskPercent:      usage.DiskPercent,
		NetworkRxBytes:   usage.NetworkRxBytes,
		NetworkTxBytes:   usage.NetworkTxBytes,
		UptimeSeconds:    usage.UptimeSeconds,
		Processes:        make([]entity.ProcessMetric, 0, len(usage.Processes)),
	}

	for _, currentProcess := range usage.Processes {
		snapshot.Processes = append(snapshot.Processes, entity.ProcessMetric{
			PID:        currentProcess.PID,
			Name:       currentProcess.Name,
			CPUPercent: currentProcess.CPUPercent,
			MemoryMB:   currentProcess.MemoryMB,
			Status:     currentProcess.Status,
		})
	}

	if err := snapshot.Validate(); err != nil {
		uc.Logger.Error("invalid metric snapshot", "error", err)
		return err
	}

	if err := uc.Sender.Send(ctx, snapshot); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		uc.Logger.Error("failed to send metric snapshot", "error", err)
		return err
	}

	uc.Logger.Info("metric snapshot processed", "agent_id", snapshot.AgentID, "hostname", snapshot.Hostname)
	return nil
}
