//go:build !windows

package telemetry

type hostMetrics struct {
	CPU, RAMPercent, DiskPercent  float64
	CPUOK, DiskOK, NetOK          bool
	RAMUsed, RAMTotal             uint64
	DiskUsed, DiskTotal, DiskFree uint64
	NetDownBps, NetUpBps          float64
	UptimeSec                     uint64
	GPU                           GPUState
}

type hostSampler struct{}

func (h *hostSampler) sample() hostMetrics { return hostMetrics{} }
