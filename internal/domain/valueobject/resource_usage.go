package valueobject

type ResourceUsage struct {
	CPUPercent       float64
	Load1            float64
	Load5            float64
	Load15           float64
	MemoryUsedBytes  uint64
	MemoryTotalBytes uint64
	MemoryPercent    float64
	DiskUsedBytes    uint64
	DiskTotalBytes   uint64
	DiskPercent      float64
	NetworkRxBytes   uint64
	NetworkTxBytes   uint64
	UptimeSeconds    uint64
	Processes        []ProcessUsage
}
