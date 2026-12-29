//go:build windows

package telemetry

import (
	"bytes"
	"context"
	"math"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	hostKernel   = windows.NewLazySystemDLL("kernel32.dll")
	hostTimes    = hostKernel.NewProc("GetSystemTimes")
	hostMemory   = hostKernel.NewProc("GlobalMemoryStatusEx")
	hostDiskFree = hostKernel.NewProc("GetDiskFreeSpaceExW")
	hostUptime   = hostKernel.NewProc("GetTickCount64")

	hostIPHlp      = windows.NewLazySystemDLL("iphlpapi.dll")
	hostGetIfEntry = hostIPHlp.NewProc("GetIfEntry2")

	hostPDH          = windows.NewLazySystemDLL("pdh.dll")
	pdhOpenQuery     = hostPDH.NewProc("PdhOpenQueryW")
	pdhAddCounter    = hostPDH.NewProc("PdhAddEnglishCounterW")
	pdhCollect       = hostPDH.NewProc("PdhCollectQueryData")
	pdhGetFmtArray   = hostPDH.NewProc("PdhGetFormattedCounterArrayW")
	pdhCloseQuery    = hostPDH.NewProc("PdhCloseQuery")
)

type memoryEx struct {
	Length, Load                                                                                 uint32
	TotalPhys, AvailPhys, TotalPage, AvailPage, TotalVirtual, AvailVirtual, AvailExtendedVirtual uint64
}

// mibIfRow2 matches Windows MIB_IF_ROW2 layout (1352 bytes on amd64).
type mibIfRow2 struct {
	InterfaceLuid               uint64
	InterfaceIndex              uint32
	InterfaceGuid               [16]byte
	Alias                       [257]uint16
	Description                 [257]uint16
	PhysicalAddressLength       uint32
	PhysicalAddress             [32]byte
	PermanentPhysicalAddress    [32]byte
	Mtu                         uint32
	Type                        uint32
	TunnelType                  uint32
	MediaType                   uint32
	PhysicalMediumType          uint32
	AccessType                  uint32
	DirectionType               uint32
	InterfaceAndOperStatusFlags byte
	OperStatus                  uint32
	AdminStatus                 uint32
	MediaConnectState           uint32
	NetworkGuid                 [16]byte
	ConnectionType              uint32
	TransmitLinkSpeed           uint64
	ReceiveLinkSpeed            uint64
	InOctets                    uint64
	InUcastPkts                 uint64
	InNUcastPkts                uint64
	InDiscards                  uint64
	InErrors                    uint64
	InUnknownProtos             uint64
	InUcastOctets               uint64
	InMulticastOctets           uint64
	InBroadcastOctets           uint64
	OutOctets                   uint64
	OutUcastPkts                uint64
	OutNUcastPkts               uint64
	OutDiscards                 uint64
	OutErrors                   uint64
	OutUcastOctets              uint64
	OutMulticastOctets          uint64
	OutBroadcastOctets          uint64
	OutQLen                     uint64
}

type pdhFmtCounterItem struct {
	Name   uintptr
	Status uint32
	_      uint32
	Value  float64
}

type hostMetrics struct {
	CPU, RAMPercent, DiskPercent  float64
	CPUOK, DiskOK, NetOK          bool
	RAMUsed, RAMTotal             uint64
	DiskUsed, DiskTotal, DiskFree uint64
	NetDownBps, NetUpBps          float64
	UptimeSec                     uint64
	GPU                           GPUState
}

type hostSampler struct {
	lastIdle, lastKernel, lastUser uint64
	hasCPU                         bool

	lastNetAt      time.Time
	lastIn, lastOut uint64
	hasNet         bool

	gpuMu       sync.Mutex
	gpuCached   GPUState
	gpuLastAt   time.Time
	gpuSampling bool
	hasNvidia   *bool
	pdhQuery    uintptr
	pdhCounter  uintptr
	pdhReady    bool
	pdhFailed   bool
}

func filetimeTicks(f windows.Filetime) uint64 {
	return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime)
}

func (h *hostSampler) sample() hostMetrics {
	var m hostMetrics

	// 1. CPU
	var idle, kernel, user windows.Filetime
	if r, _, _ := hostTimes.Call(
		uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	); r != 0 {
		curIdle := filetimeTicks(idle)
		curKernel := filetimeTicks(kernel)
		curUser := filetimeTicks(user)
		if h.hasCPU {
			dIdle := curIdle - h.lastIdle
			dTotal := (curKernel - h.lastKernel) + (curUser - h.lastUser)
			if dTotal > 0 && dTotal >= dIdle {
				m.CPU = math.Round((float64(dTotal-dIdle)/float64(dTotal))*1000) / 10
				m.CPUOK = true
			}
		}
		h.lastIdle, h.lastKernel, h.lastUser = curIdle, curKernel, curUser
		h.hasCPU = true
	}

	// 2. RAM
	var mem memoryEx
	mem.Length = uint32(unsafe.Sizeof(mem))
	if r, _, _ := hostMemory.Call(uintptr(unsafe.Pointer(&mem))); r != 0 && mem.TotalPhys > 0 {
		m.RAMTotal = mem.TotalPhys
		if mem.TotalPhys >= mem.AvailPhys {
			m.RAMUsed = mem.TotalPhys - mem.AvailPhys
		}
		m.RAMPercent = math.Round((float64(m.RAMUsed)/float64(m.RAMTotal))*1000) / 10
	}

	// 3. System Drive (C:\) Disk space
	rootPath, _ := windows.UTF16PtrFromString(`C:\`)
	var freeAvail, totalBytes, totalFree uint64
	if r, _, _ := hostDiskFree.Call(
		uintptr(unsafe.Pointer(rootPath)),
		uintptr(unsafe.Pointer(&freeAvail)),
		uintptr(unsafe.Pointer(&totalBytes)),
		uintptr(unsafe.Pointer(&totalFree)),
	); r != 0 && totalBytes > 0 {
		m.DiskOK = true
		m.DiskTotal = totalBytes
		m.DiskFree = freeAvail
		if totalBytes >= freeAvail {
			m.DiskUsed = totalBytes - freeAvail
		}
		m.DiskPercent = math.Round((float64(m.DiskUsed)/float64(totalBytes))*1000) / 10
	}

	// 4. Network throughput (active physical adapters via GetIfEntry2)
	inBytes, outBytes, ok := readNetTotals()
	now := time.Now()
	if ok {
		if h.hasNet {
			dt := now.Sub(h.lastNetAt).Seconds()
			if dt > 0.1 && inBytes >= h.lastIn && outBytes >= h.lastOut {
				m.NetDownBps = float64(inBytes-h.lastIn) / dt
				m.NetUpBps = float64(outBytes-h.lastOut) / dt
				m.NetOK = true
			}
		}
		h.lastIn, h.lastOut, h.lastNetAt, h.hasNet = inBytes, outBytes, now, true
	}

	// 5. System Uptime
	if ticks, _, _ := hostUptime.Call(); ticks > 0 {
		m.UptimeSec = uint64(ticks) / 1000
	}

	// 6. GPU (non-blocking periodic refresh every 2.5s)
	m.GPU = h.sampleGPU()
	return m
}

func readNetTotals() (inTotal, outTotal uint64, ok bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return 0, 0, false
	}
	for _, nic := range ifaces {
		if nic.Flags&net.FlagUp == 0 || nic.Flags&net.FlagLoopback != 0 {
			continue
		}
		var row mibIfRow2
		row.InterfaceIndex = uint32(nic.Index)
		r, _, _ := hostGetIfEntry.Call(uintptr(unsafe.Pointer(&row)))
		if r != 0 {
			continue
		}
		// Ethernet (6) or IEEE 802.11 Wi-Fi (71), OperStatusUp (1)
		if (row.Type == 6 || row.Type == 71) && row.OperStatus == 1 {
			inTotal += row.InOctets
			outTotal += row.OutOctets
			ok = true
		}
	}
	return inTotal, outTotal, ok
}

func (h *hostSampler) sampleGPU() GPUState {
	h.gpuMu.Lock()
	cached := h.gpuCached
	due := !h.gpuSampling && (h.gpuLastAt.IsZero() || time.Since(h.gpuLastAt) >= 2500*time.Millisecond)
	if due {
		h.gpuSampling = true
		h.gpuLastAt = time.Now()
	}
	h.gpuMu.Unlock()

	if due {
		go func() {
			next := h.collectGPU()
			h.gpuMu.Lock()
			h.gpuCached = next
			h.gpuSampling = false
			h.gpuMu.Unlock()
		}()
	}
	return cached
}

func (h *hostSampler) collectGPU() GPUState {
	// Prefer nvidia-smi when available (provides exact %, temp °C, VRAM, and name).
	if st, ok := h.queryNvidiaSMI(); ok {
		return st
	}
	// Universal Windows 10/11 fallback via PDH GPU Engine 3D counter (AMD / Intel / NVIDIA).
	if pct, ok := h.queryPDHGPU(); ok {
		return GPUState{OK: true, Usage: pct}
	}
	return GPUState{}
}

func (h *hostSampler) queryNvidiaSMI() (GPUState, bool) {
	h.gpuMu.Lock()
	has := h.hasNvidia
	h.gpuMu.Unlock()

	if has != nil && !*has {
		return GPUState{}, false
	}
	path, err := exec.LookPath("nvidia-smi.exe")
	if err != nil {
		f := false
		h.gpuMu.Lock()
		h.hasNvidia = &f
		h.gpuMu.Unlock()
		return GPUState{}, false
	}
	t := true
	h.gpuMu.Lock()
	h.hasNvidia = &t
	h.gpuMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--query-gpu=name,utilization.gpu,temperature.gpu,memory.used,memory.total", "--format=csv,noheader,nounits")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return GPUState{}, false
	}
	line := strings.TrimSpace(strings.Split(out.String(), "\n")[0])
	parts := strings.Split(line, ",")
	if len(parts) < 5 {
		return GPUState{}, false
	}
	usage, err1 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	temp, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	memUsedMB, _ := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
	memTotalMB, _ := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64)
	if err1 != nil {
		return GPUState{}, false
	}
	return GPUState{
		OK:          true,
		Name:        strings.TrimSpace(parts[0]),
		Usage:       math.Round(usage*10) / 10,
		TempC:       int(math.Round(temp)),
		TempOK:      temp > 0,
		VRAMUsedGB:  math.Round(memUsedMB/1024*10) / 10,
		VRAMTotalGB: math.Round(memTotalMB/1024*10) / 10,
	}, true
}

func (h *hostSampler) queryPDHGPU() (float64, bool) {
	if h.pdhFailed {
		return 0, false
	}
	if !h.pdhReady {
		var q uintptr
		if r, _, _ := pdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&q))); r != 0 {
			h.pdhFailed = true
			return 0, false
		}
		path, _ := windows.UTF16PtrFromString(`\GPU Engine(*engtype_3D)\Utilization Percentage`)
		var c uintptr
		if r, _, _ := pdhAddCounter.Call(q, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&c))); r != 0 {
			pdhCloseQuery.Call(q)
			h.pdhFailed = true
			return 0, false
		}
		pdhCollect.Call(q)
		h.pdhQuery = q
		h.pdhCounter = c
		h.pdhReady = true
		return 0, false // first collection establishes baseline
	}
	if r, _, _ := pdhCollect.Call(h.pdhQuery); r != 0 {
		return 0, false
	}
	const pdhFmtDouble = 0x00000200
	var bufSize, itemCount uint32
	pdhGetFmtArray.Call(h.pdhCounter, pdhFmtDouble, uintptr(unsafe.Pointer(&bufSize)), uintptr(unsafe.Pointer(&itemCount)), 0)
	if bufSize == 0 || itemCount == 0 || bufSize > 2<<20 {
		return 0, true
	}
	buf := make([]byte, bufSize)
	r, _, _ := pdhGetFmtArray.Call(h.pdhCounter, pdhFmtDouble, uintptr(unsafe.Pointer(&bufSize)), uintptr(unsafe.Pointer(&itemCount)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return 0, false
	}
	items := unsafe.Slice((*pdhFmtCounterItem)(unsafe.Pointer(&buf[0])), itemCount)
	total := 0.0
	for _, it := range items {
		if it.Status == 0 && it.Value > 0 {
			total += it.Value
		}
	}
	if total > 100 {
		total = 100
	}
	return math.Round(total*10) / 10, true
}
