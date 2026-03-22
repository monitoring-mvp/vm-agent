package collector

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	gohost "github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	gonet "github.com/shirou/gopsutil/v3/net"

	"github.com/monitoring-mvp/vm-agent/internal/domain/valueobject"
)

type GopsutilCollector struct {
	rootPath string
}

func NewGopsutilCollector(rootPath string) *GopsutilCollector {
	if rootPath == "" {
		rootPath = "/"
	}

	return &GopsutilCollector{rootPath: rootPath}
}

func (c *GopsutilCollector) Collect(ctx context.Context) (valueobject.ResourceUsage, error) {
	var usage valueobject.ResourceUsage

	cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil {
		return usage, err
	}
	if len(cpuPercent) > 0 {
		usage.CPUPercent = cpuPercent[0]
		if usage.CPUPercent < 0 {
			usage.CPUPercent = 0
		}
		if usage.CPUPercent > 100 {
			usage.CPUPercent = 100
		}
	}

	loadAvg, err := load.AvgWithContext(ctx)
	if err == nil {
		usage.Load1 = loadAvg.Load1
		usage.Load5 = loadAvg.Load5
		usage.Load15 = loadAvg.Load15
	}

	memInfo, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return usage, err
	}
	usage.MemoryUsedBytes = memInfo.Used
	usage.MemoryTotalBytes = memInfo.Total
	usage.MemoryPercent = memInfo.UsedPercent
	if usage.MemoryPercent < 0 {
		usage.MemoryPercent = 0
	}
	if usage.MemoryPercent > 100 {
		usage.MemoryPercent = 100
	}

	diskInfo, err := disk.UsageWithContext(ctx, c.rootPath)
	if err == nil {
		usage.DiskUsedBytes = diskInfo.Used
		usage.DiskTotalBytes = diskInfo.Total
		usage.DiskPercent = diskInfo.UsedPercent
		if usage.DiskPercent < 0 {
			usage.DiskPercent = 0
		}
		if usage.DiskPercent > 100 {
			usage.DiskPercent = 100
		}
	}

	ioStats, err := gonet.IOCountersWithContext(ctx, false)
	if err == nil && len(ioStats) > 0 {
		usage.NetworkRxBytes = ioStats[0].BytesRecv
		usage.NetworkTxBytes = ioStats[0].BytesSent
	}

	hInfo, err := gohost.InfoWithContext(ctx)
	if err == nil {
		usage.UptimeSeconds = hInfo.Uptime
	}

	return usage, nil
}
