package valueobject

type ProcessUsage struct {
	PID        int
	Name       string
	CPUPercent float64
	MemoryMB   float64
	Status     string
}
