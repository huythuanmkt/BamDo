//go:build windows

package audio

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"

	"deckhop/internal/watcher"
)

const (
	eRender       = 0
	eConsole      = 0
	eMultimedia   = 1
	eComm         = 2
	deviceActive  = 1
	stgmRead      = 0
	vtLPWSTR      = 31
)

var (
	clsidMMDeviceEnumerator = win.CLSID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iidMMDeviceEnumerator   = win.IID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	iidAudioSessionManager2 = win.IID{Data1: 0x77aa99a0, Data2: 0x1bd6, Data3: 0x484f, Data4: [8]byte{0x8b, 0xc7, 0x2c, 0x65, 0x4c, 0x9a, 0x9b, 0x6f}}
	iidAudioSessionControl2 = win.IID{Data1: 0xbfb7ff88, Data2: 0x7239, Data3: 0x4fc9, Data4: [8]byte{0x8f, 0xa2, 0x07, 0xc9, 0x50, 0xbe, 0x9c, 0x6d}}
	iidSimpleAudioVolume    = win.IID{Data1: 0x87ce5498, Data2: 0x68d6, Data3: 0x44e5, Data4: [8]byte{0x92, 0x15, 0x6d, 0xa4, 0x7e, 0xf8, 0x83, 0xd8}}

	clsidPolicyConfig = win.CLSID{Data1: 0x870af99c, Data2: 0x171d, Data3: 0x4f9e, Data4: [8]byte{0xaf, 0x0d, 0xe6, 0x3d, 0xf4, 0x0c, 0x2b, 0xc9}}
	iidPolicyConfig   = win.IID{Data1: 0xf8679f50, Data2: 0x850a, Data3: 0x41cf, Data4: [8]byte{0x9c, 0x72, 0x43, 0x0f, 0x29, 0x02, 0x90, 0xc8}}

	ole32                 = windows.NewLazySystemDLL("ole32.dll")
	procPropVariantClear  = ole32.NewProc("PropVariantClear")
	dxva2                 = windows.NewLazySystemDLL("dxva2.dll")
	user32                = windows.NewLazySystemDLL("user32.dll")
	procMonitorFromPoint  = user32.NewProc("MonitorFromPoint")
	procGetNumPhysMon     = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procGetPhysMons       = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procDestroyPhysMons   = dxva2.NewProc("DestroyPhysicalMonitors")
	procGetMonBrightness  = dxva2.NewProc("GetMonitorBrightness")
	procSetMonBrightness  = dxva2.NewProc("SetMonitorBrightness")
)

type propertyKey struct {
	fmtid windows.GUID
	pid   uint32
}

var pkeyDeviceFriendlyName = propertyKey{
	fmtid: windows.GUID{Data1: 0xa45c254e, Data2: 0xdf1c, Data3: 0x4efd, Data4: [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}},
	pid:   14,
}

type propVariant struct {
	vt   uint16
	res1 uint16
	res2 uint16
	res3 uint16
	val  uintptr
	val2 uintptr
}

func comMethod(obj unsafe.Pointer, slot uintptr) uintptr {
	table := *(*unsafe.Pointer)(obj)
	return *(*uintptr)(unsafe.Add(table, slot*unsafe.Sizeof(uintptr(0))))
}

func releaseCOM(obj unsafe.Pointer) {
	if obj != nil {
		syscall.SyscallN(comMethod(obj, 2), uintptr(obj))
	}
}

func withCOM(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if win.FAILED(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) {
		return
	}
	defer win.CoUninitialize()
	fn()
}

// ListSessions enumerates active Windows per-application audio mixer channels.
func ListSessions() []AppSession {
	var sessions []AppSession
	withCOM(func() {
		byName := make(map[string]AppSession)
		walkSessions(func(name string, pid uint32, volObj unsafe.Pointer) bool {
			var level float32
			var muted int32
			hr1, _, _ := syscall.SyscallN(comMethod(volObj, 4), uintptr(volObj), uintptr(unsafe.Pointer(&level)))
			hr2, _, _ := syscall.SyscallN(comMethod(volObj, 6), uintptr(volObj), uintptr(unsafe.Pointer(&muted)))
			if int32(hr1) < 0 || int32(hr2) < 0 {
				return true
			}
			low := strings.ToLower(name)
			if _, exists := byName[low]; !exists {
				byName[low] = AppSession{
					Name:   name,
					PID:    pid,
					Volume: ClampPercent(int(math.Round(float64(level) * 100))),
					Muted:  muted != 0,
				}
			}
			return true
		})
		for _, s := range byName {
			sessions = append(sessions, s)
		}
		slices.SortFunc(sessions, func(a, b AppSession) int {
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
	})
	return sessions
}

// SetAppAudio adjusts or mutes a specific Windows application's audio session(s).
func SetAppAudio(appName, mode string, targetVol int) (AppSession, error) {
	want := strings.ToLower(strings.TrimSpace(appName))
	if want == "" {
		return AppSession{}, errors.New("application name is required")
	}
	wantNoExt := strings.TrimSuffix(want, ".exe")

	var updated AppSession
	var found bool
	withCOM(func() {
		walkSessions(func(name string, pid uint32, volObj unsafe.Pointer) bool {
			low := strings.ToLower(name)
			lowNoExt := strings.TrimSuffix(low, ".exe")
			if low != want && lowNoExt != wantNoExt && !strings.Contains(lowNoExt, wantNoExt) {
				return true
			}
			var level float32
			var muted int32
			hr1, _, _ := syscall.SyscallN(comMethod(volObj, 4), uintptr(volObj), uintptr(unsafe.Pointer(&level)))
			hr2, _, _ := syscall.SyscallN(comMethod(volObj, 6), uintptr(volObj), uintptr(unsafe.Pointer(&muted)))
			if int32(hr1) < 0 || int32(hr2) < 0 {
				return true
			}
			curPct := ClampPercent(int(math.Round(float64(level) * 100)))
			nextPct := curPct
			nextMuted := muted != 0

			switch mode {
			case "volume_up":
				nextPct = ClampPercent(curPct + 8)
				scalar := float32(nextPct) / 100.0
				syscall.SyscallN(comMethod(volObj, 3), uintptr(volObj), uintptr(math.Float32bits(scalar)), 0)
			case "volume_down":
				nextPct = ClampPercent(curPct - 8)
				scalar := float32(nextPct) / 100.0
				syscall.SyscallN(comMethod(volObj, 3), uintptr(volObj), uintptr(math.Float32bits(scalar)), 0)
			case "set_volume":
				nextPct = ClampPercent(targetVol)
				scalar := float32(nextPct) / 100.0
				syscall.SyscallN(comMethod(volObj, 3), uintptr(volObj), uintptr(math.Float32bits(scalar)), 0)
			case "mute":
				nextMuted = !nextMuted
				mVal := uintptr(0)
				if nextMuted {
					mVal = 1
				}
				syscall.SyscallN(comMethod(volObj, 5), uintptr(volObj), mVal, 0)
			}
			updated = AppSession{Name: name, PID: pid, Volume: nextPct, Muted: nextMuted}
			found = true
			return true
		})
	})
	if !found {
		return AppSession{}, fmt.Errorf("không tìm thấy phiên âm thanh của %s", appName)
	}
	return updated, nil
}

func walkSessions(fn func(name string, pid uint32, volObj unsafe.Pointer) bool) {
	var enumerator unsafe.Pointer
	if win.FAILED(win.CoCreateInstance(&clsidMMDeviceEnumerator, nil, win.CLSCTX_ALL, &iidMMDeviceEnumerator, &enumerator)) || enumerator == nil {
		return
	}
	defer releaseCOM(enumerator)

	var device unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(enumerator, 4), uintptr(enumerator), eRender, eConsole, uintptr(unsafe.Pointer(&device)))
	if int32(hr) < 0 || device == nil {
		return
	}
	defer releaseCOM(device)

	var mgr unsafe.Pointer
	hr, _, _ = syscall.SyscallN(comMethod(device, 3), uintptr(device), uintptr(unsafe.Pointer(&iidAudioSessionManager2)), win.CLSCTX_ALL, 0, uintptr(unsafe.Pointer(&mgr)))
	if int32(hr) < 0 || mgr == nil {
		return
	}
	defer releaseCOM(mgr)

	var sessionEnum unsafe.Pointer
	hr, _, _ = syscall.SyscallN(comMethod(mgr, 5), uintptr(mgr), uintptr(unsafe.Pointer(&sessionEnum)))
	if int32(hr) < 0 || sessionEnum == nil {
		return
	}
	defer releaseCOM(sessionEnum)

	var count int32
	hr, _, _ = syscall.SyscallN(comMethod(sessionEnum, 3), uintptr(sessionEnum), uintptr(unsafe.Pointer(&count)))
	if int32(hr) < 0 || count <= 0 {
		return
	}

	for i := int32(0); i < count; i++ {
		var ctrl unsafe.Pointer
		hr, _, _ = syscall.SyscallN(comMethod(sessionEnum, 4), uintptr(sessionEnum), uintptr(i), uintptr(unsafe.Pointer(&ctrl)))
		if int32(hr) < 0 || ctrl == nil {
			continue
		}
		var ctrl2 unsafe.Pointer
		hrQ1, _, _ := syscall.SyscallN(comMethod(ctrl, 0), uintptr(ctrl), uintptr(unsafe.Pointer(&iidAudioSessionControl2)), uintptr(unsafe.Pointer(&ctrl2)))
		var volObj unsafe.Pointer
		hrQ2, _, _ := syscall.SyscallN(comMethod(ctrl, 0), uintptr(ctrl), uintptr(unsafe.Pointer(&iidSimpleAudioVolume)), uintptr(unsafe.Pointer(&volObj)))
		releaseCOM(ctrl)

		if int32(hrQ1) >= 0 && ctrl2 != nil && int32(hrQ2) >= 0 && volObj != nil {
			var pid uint32
			hrPID, _, _ := syscall.SyscallN(comMethod(ctrl2, 14), uintptr(ctrl2), uintptr(unsafe.Pointer(&pid)))
			if int32(hrPID) >= 0 && pid != 0 {
				name := watcher.ProcessNameByPID(pid)
				if name != "" {
					keep := fn(name, pid, volObj)
					releaseCOM(ctrl2)
					releaseCOM(volObj)
					if !keep {
						return
					}
					continue
				}
			}
		}
		releaseCOM(ctrl2)
		releaseCOM(volObj)
	}
}

// ListOutputDevices returns all active Windows audio playback endpoints (Speakers, Headphones, etc.).
func ListOutputDevices() []OutputDevice {
	var devices []OutputDevice
	withCOM(func() {
		var enumerator unsafe.Pointer
		if win.FAILED(win.CoCreateInstance(&clsidMMDeviceEnumerator, nil, win.CLSCTX_ALL, &iidMMDeviceEnumerator, &enumerator)) || enumerator == nil {
			return
		}
		defer releaseCOM(enumerator)

		defaultID := ""
		var defDev unsafe.Pointer
		if hr, _, _ := syscall.SyscallN(comMethod(enumerator, 4), uintptr(enumerator), eRender, eConsole, uintptr(unsafe.Pointer(&defDev))); int32(hr) >= 0 && defDev != nil {
			defaultID = readDeviceID(defDev)
			releaseCOM(defDev)
		}

		var coll unsafe.Pointer
		hr, _, _ := syscall.SyscallN(comMethod(enumerator, 3), uintptr(enumerator), eRender, deviceActive, uintptr(unsafe.Pointer(&coll)))
		if int32(hr) < 0 || coll == nil {
			return
		}
		defer releaseCOM(coll)

		var count uint32
		hr, _, _ = syscall.SyscallN(comMethod(coll, 3), uintptr(coll), uintptr(unsafe.Pointer(&count)))
		if int32(hr) < 0 {
			return
		}
		for i := uint32(0); i < count; i++ {
			var dev unsafe.Pointer
			hr, _, _ = syscall.SyscallN(comMethod(coll, 4), uintptr(coll), uintptr(i), uintptr(unsafe.Pointer(&dev)))
			if int32(hr) < 0 || dev == nil {
				continue
			}
			id := readDeviceID(dev)
			name := readDeviceFriendlyName(dev)
			releaseCOM(dev)
			if id != "" {
				if name == "" {
					name = id
				}
				devices = append(devices, OutputDevice{
					ID:      id,
					Name:    name,
					Default: id == defaultID,
				})
			}
		}
	})
	return devices
}

// SetOutputDevice switches the default Windows audio output device by ID, partial name, or "cycle".
func SetOutputDevice(target string) (OutputDevice, error) {
	devs := ListOutputDevices()
	if len(devs) == 0 {
		return OutputDevice{}, errors.New("không tìm thấy thiết bị phát âm thanh")
	}
	var chosen *OutputDevice
	want := strings.TrimSpace(target)
	if want == "" || strings.EqualFold(want, "cycle") {
		defIdx := -1
		for i := range devs {
			if devs[i].Default {
				defIdx = i
				break
			}
		}
		nextIdx := (defIdx + 1) % len(devs)
		chosen = &devs[nextIdx]
	} else {
		low := strings.ToLower(want)
		for i := range devs {
			if devs[i].ID == want || strings.Contains(strings.ToLower(devs[i].Name), low) {
				chosen = &devs[i]
				break
			}
		}
	}
	if chosen == nil {
		return OutputDevice{}, fmt.Errorf("không tìm thấy thiết bị %q", target)
	}

	var switchErr error
	withCOM(func() {
		var policy unsafe.Pointer
		if win.FAILED(win.CoCreateInstance(&clsidPolicyConfig, nil, win.CLSCTX_ALL, &iidPolicyConfig, &policy)) || policy == nil {
			switchErr = errors.New("không thể khởi tạo Windows PolicyConfig")
			return
		}
		defer releaseCOM(policy)
		idUTF16, err := windows.UTF16PtrFromString(chosen.ID)
		if err != nil {
			switchErr = err
			return
		}
		for _, role := range []uintptr{eConsole, eMultimedia, eComm} {
			hr, _, _ := syscall.SyscallN(comMethod(policy, 13), uintptr(policy), uintptr(unsafe.Pointer(idUTF16)), role)
			if int32(hr) < 0 && role == eConsole {
				switchErr = fmt.Errorf("SetDefaultEndpoint failed (0x%x)", uint32(hr))
			}
		}
	})
	if switchErr != nil {
		return OutputDevice{}, switchErr
	}
	chosen.Default = true
	return *chosen, nil
}

func readDeviceID(dev unsafe.Pointer) string {
	var ptr uintptr
	hr, _, _ := syscall.SyscallN(comMethod(dev, 5), uintptr(dev), uintptr(unsafe.Pointer(&ptr)))
	if int32(hr) < 0 || ptr == 0 {
		return ""
	}
	p := *(**uint16)(unsafe.Pointer(&ptr))
	defer win.CoTaskMemFree(ptr)
	return windows.UTF16PtrToString(p)
}

func readDeviceFriendlyName(dev unsafe.Pointer) string {
	var store unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(dev, 4), uintptr(dev), stgmRead, uintptr(unsafe.Pointer(&store)))
	if int32(hr) < 0 || store == nil {
		return ""
	}
	defer releaseCOM(store)
	var pv propVariant
	hr, _, _ = syscall.SyscallN(comMethod(store, 5), uintptr(store), uintptr(unsafe.Pointer(&pkeyDeviceFriendlyName)), uintptr(unsafe.Pointer(&pv)))
	if int32(hr) < 0 {
		return ""
	}
	defer procPropVariantClear.Call(uintptr(unsafe.Pointer(&pv)))
	if pv.vt != vtLPWSTR || pv.val == 0 {
		return ""
	}
	p := *(**uint16)(unsafe.Pointer(&pv.val))
	return windows.UTF16PtrToString(p)
}

// --- Monitor Brightness (DDC/CI primary monitor + WMI laptop fallback) ---

type physicalMonitor struct {
	handle      uintptr
	description [128]uint16
}

var (
	brightMu    sync.Mutex
	brightCache = 75
	brightKnown bool
)

func ReadBrightness() (int, bool) {
	if pct, ok := readDDCBrightness(); ok {
		brightMu.Lock()
		brightCache, brightKnown = pct, true
		brightMu.Unlock()
		return pct, true
	}
	brightMu.Lock()
	defer brightMu.Unlock()
	return brightCache, brightKnown
}

func SetBrightness(percent int) (int, error) {
	pct := ClampPercent(percent)
	if setDDCBrightness(pct) {
		brightMu.Lock()
		brightCache, brightKnown = pct, true
		brightMu.Unlock()
		return pct, nil
	}
	// Laptop WMI fallback (works on built-in notebook displays)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command",
		fmt.Sprintf("(Get-WmiObject -Namespace root/WMI -Class WmiMonitorBrightnessMethods).WmiSetBrightness(1,%d)", pct))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Run(); err != nil {
		return pct, errors.New("màn hình không hỗ trợ DDC/CI hoặc WMI Brightness")
	}
	brightMu.Lock()
	brightCache, brightKnown = pct, true
	brightMu.Unlock()
	return pct, nil
}

func readDDCBrightness() (int, bool) {
	hmon, _, _ := procMonitorFromPoint.Call(0, 1) // MONITOR_DEFAULTTOPRIMARY = 1
	if hmon == 0 {
		return 0, false
	}
	var count uint32
	if r, _, _ := procGetNumPhysMon.Call(hmon, uintptr(unsafe.Pointer(&count))); r == 0 || count == 0 {
		return 0, false
	}
	mons := make([]physicalMonitor, count)
	if r, _, _ := procGetPhysMons.Call(hmon, uintptr(count), uintptr(unsafe.Pointer(&mons[0]))); r == 0 {
		return 0, false
	}
	defer procDestroyPhysMons.Call(uintptr(count), uintptr(unsafe.Pointer(&mons[0])))
	var minV, curV, maxV uint32
	if r, _, _ := procGetMonBrightness.Call(mons[0].handle, uintptr(unsafe.Pointer(&minV)), uintptr(unsafe.Pointer(&curV)), uintptr(unsafe.Pointer(&maxV))); r == 0 || maxV <= minV {
		return 0, false
	}
	return ClampPercent(int(math.Round(float64(curV-minV) / float64(maxV-minV) * 100))), true
}

func setDDCBrightness(pct int) bool {
	hmon, _, _ := procMonitorFromPoint.Call(0, 1)
	if hmon == 0 {
		return false
	}
	var count uint32
	if r, _, _ := procGetNumPhysMon.Call(hmon, uintptr(unsafe.Pointer(&count))); r == 0 || count == 0 {
		return false
	}
	mons := make([]physicalMonitor, count)
	if r, _, _ := procGetPhysMons.Call(hmon, uintptr(count), uintptr(unsafe.Pointer(&mons[0]))); r == 0 {
		return false
	}
	defer procDestroyPhysMons.Call(uintptr(count), uintptr(unsafe.Pointer(&mons[0])))
	var minV, curV, maxV uint32
	if r, _, _ := procGetMonBrightness.Call(mons[0].handle, uintptr(unsafe.Pointer(&minV)), uintptr(unsafe.Pointer(&curV)), uintptr(unsafe.Pointer(&maxV))); r == 0 || maxV <= minV {
		return false
	}
	target := minV + uint32(math.Round(float64(maxV-minV)*float64(pct)/100.0))
	r, _, _ := procSetMonBrightness.Call(mons[0].handle, uintptr(target))
	_ = strconv.Itoa(pct)
	return r != 0
}
