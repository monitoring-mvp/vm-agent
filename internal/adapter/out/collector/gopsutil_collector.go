package collector

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	gohost "github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	gonet "github.com/shirou/gopsutil/v3/net"
	goprocess "github.com/shirou/gopsutil/v3/process"

	"github.com/monitoring-mvp/vm-agent/internal/domain/valueobject"
)

type GopsutilCollector struct {
	rootPath string
}

const maxTopProcesses = 6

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

	topProcesses, err := collectTopProcesses(ctx)
	if err == nil {
		usage.Processes = topProcesses
	}

	return usage, nil
}

type processCandidate struct {
	process  *goprocess.Process
	name     string
	memoryMB float64
	status   string
}

func collectTopProcesses(ctx context.Context) ([]valueobject.ProcessUsage, error) {
	processes, err := goprocess.ProcessesWithContext(ctx)
	if err != nil {
		return nil, err
	}

	candidates := make([]processCandidate, 0, len(processes))

	for _, current := range processes {
		memoryInfo, err := current.MemoryInfoWithContext(ctx)
		if err != nil {
			continue
		}

		name, err := current.NameWithContext(ctx)
		if err != nil || name == "" {
			name = fmt.Sprintf("pid-%d", current.Pid)
		}

		status := "running"
		statuses, err := current.StatusWithContext(ctx)
		if err == nil && len(statuses) > 0 && statuses[0] != "" {
			status = statuses[0]
		}

		candidates = append(candidates, processCandidate{
			process:  current,
			name:     name,
			memoryMB: float64(memoryInfo.RSS) / 1024 / 1024,
			status:   status,
		})
	}

	sort.Slice(candidates, func(left, right int) bool {
		return candidates[left].memoryMB > candidates[right].memoryMB
	})

	if len(candidates) > maxTopProcesses {
		candidates = candidates[:maxTopProcesses]
	}

	topProcesses := make([]valueobject.ProcessUsage, 0, len(candidates))

	for _, candidate := range candidates {
		cpuPercent, err := candidate.process.CPUPercentWithContext(ctx)
		if err != nil || cpuPercent < 0 {
			cpuPercent = 0
		}

		topProcesses = append(topProcesses, valueobject.ProcessUsage{
			PID:        int(candidate.process.Pid),
			Name:       candidate.name,
			CPUPercent: cpuPercent,
			MemoryMB:   candidate.memoryMB,
			Status:     candidate.status,
		})
	}

	sort.Slice(topProcesses, func(left, right int) bool {
		return topProcesses[left].CPUPercent > topProcesses[right].CPUPercent
	})

	return topProcesses, nil
}
