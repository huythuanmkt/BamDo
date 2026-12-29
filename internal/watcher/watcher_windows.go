//go:build windows

package watcher

import (
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                    = windows.NewLazySystemDLL("user32.dll")
	kernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcID = user32.NewProc("GetWindowThreadProcessId")
	procEnumWindows           = user32.NewProc("EnumWindows")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procGetWindowTextLengthW  = user32.NewProc("GetWindowTextLengthW")
	procQueryFullProcessImage = kernel32.NewProc("QueryFullProcessImageNameW")
)

const processQueryLimitedInfo = 0x1000

// ForegroundProcess returns the executable base name (e.g. "Code.exe") of the active window.
func ForegroundProcess() string {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ""
	}
	var pid uint32
	procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}
	return ProcessNameByPID(pid)
}

// ProcessNameByPID resolves a PID to its executable base name.
func ProcessNameByPID(pid uint32) string {
	h, err := windows.OpenProcess(processQueryLimitedInfo, false, pid)
	if err != nil || h == 0 {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 512)
	size := uint32(len(buf))
	r, _, _ := procQueryFullProcessImage.Call(
		uintptr(h),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r == 0 || size == 0 {
		return ""
	}
	full := windows.UTF16ToString(buf[:size])
	return filepath.Base(full)
}

// RunningWindowApps returns sorted unique executable names of visible top-level desktop apps.
func RunningWindowApps() []string {
	seen := make(map[string]string)
	ignore := map[string]bool{
		"deckhop.exe":                   true,
		"deckhop.new.exe":               true,
		"bamdo.exe":                     true,
		"bamdo.new.exe":                 true,
		"applicationframehost.exe":      true,
		"textinputhost.exe":             true,
		"shellexperiencehost.exe":       true,
		"startmenuexperiencehost.exe":   true,
		"searchhost.exe":                true,
		"lockapp.exe":                   true,
		"systemsettings.exe":            true,
	}

	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		tlen, _, _ := procGetWindowTextLengthW.Call(hwnd)
		if tlen == 0 {
			return 1
		}
		var pid uint32
		procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == 0 {
			return 1
		}
		name := ProcessNameByPID(pid)
		low := strings.ToLower(name)
		if name != "" && !ignore[low] {
			seen[low] = name
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)

	out := make([]string, 0, len(seen))
	for _, v := range seen {
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return out
}
