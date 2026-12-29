//go:build windows

package actions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	kernel32            = windows.NewLazySystemDLL("kernel32.dll")
	powrprof            = windows.NewLazySystemDLL("powrprof.dll")
	combase             = windows.NewLazySystemDLL("combase.dll")
	procSendInput             = user32.NewProc("SendInput")
	procGetAsyncKey           = user32.NewProc("GetAsyncKeyState")
	procLockWorkStation       = user32.NewProc("LockWorkStation")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcID = user32.NewProc("GetWindowThreadProcessId")
	procEnumWindows           = user32.NewProc("EnumWindows")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procIsZoomed              = user32.NewProc("IsZoomed")
	procIsIconic              = user32.NewProc("IsIconic")
	procShowWindowAsync       = user32.NewProc("ShowWindowAsync")
	procPostMessageW          = user32.NewProc("PostMessageW")
	procGetClassNameW         = user32.NewProc("GetClassNameW")
	procGetWindowTextLengthW  = user32.NewProc("GetWindowTextLengthW")
	procGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop      = user32.NewProc("BringWindowToTop")
	procAttachThreadInput     = user32.NewProc("AttachThreadInput")
	procOpenClipboard         = user32.NewProc("OpenClipboard")
	procCloseClipboard        = user32.NewProc("CloseClipboard")
	procEmptyClipboard        = user32.NewProc("EmptyClipboard")
	procSetClipboard          = user32.NewProc("SetClipboardData")
	procGetClipboard          = user32.NewProc("GetClipboardData")
	procGlobalAlloc           = kernel32.NewProc("GlobalAlloc")
	procGlobalLock            = kernel32.NewProc("GlobalLock")
	procGlobalUnlock          = kernel32.NewProc("GlobalUnlock")
	procGlobalFree            = kernel32.NewProc("GlobalFree")
	procQueryFullProcessImage = kernel32.NewProc("QueryFullProcessImageNameW")
	procGetCurrentThreadId    = kernel32.NewProc("GetCurrentThreadId")
	procSetSuspendState = powrprof.NewProc("SetSuspendState")
	procRoInitialize    = combase.NewProc("RoInitialize")
	procRoUninitialize  = combase.NewProc("RoUninitialize")
	procRoGetFactory    = combase.NewProc("RoGetActivationFactory")
	procCreateString    = combase.NewProc("WindowsCreateString")
	procDeleteString    = combase.NewProc("WindowsDeleteString")
	procRawString       = combase.NewProc("WindowsGetStringRawBuffer")
)

const (
	inputKeyboard   = 1
	keyEventExt     = 0x0001
	keyEventUp      = 0x0002
	keyEventUnicode = 0x0004
	cfUnicodeText   = 13
	gmemMoveable    = 0x0002

	eRender  = 0
	eCapture = 1
	eConsole = 0

	swMaximize              = 3
	swMinimize              = 6
	swRestore               = 9
	wmClose                 = 0x0010
	processQueryLimitedInfo = 0x1000
	wsExTopmost             = 0x00000008
	swpNoSize               = 0x0001
	swpNoMove               = 0x0002
	swpNoActivate           = 0x0010
)

var (
	clsidMMDeviceEnumerator = win.CLSID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iidMMDeviceEnumerator   = win.IID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	iidAudioEndpointVolume  = win.IID{Data1: 0x5cdf2c82, Data2: 0x841e, Data3: 0x4546, Data4: [8]byte{0x97, 0x22, 0x0c, 0xf7, 0x40, 0x78, 0x22, 0x9a}}
	mediaManagerStatics     = windows.GUID{Data1: 0x2050c4ee, Data2: 0x11a0, Data3: 0x57de, Data4: [8]byte{0xae, 0xd7, 0xc9, 0x7c, 0x70, 0x33, 0x82, 0x45}}
	mediaAsyncInfo          = windows.GUID{Data1: 0x36, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

type keyboardInput struct {
	virtualKey uint16
	scan       uint16
	flags      uint32
	time       uint32
	extraInfo  uintptr
}

type winInput struct {
	kind     uint32
	_        uint32
	keyboard keyboardInput
	_        uint64
}

// WindowsPlatform implements DeckHop actions using native Win32/COM/WinRT APIs.
type WindowsPlatform struct {
	micMu       sync.Mutex
	silenced    []string
	mediaMu     sync.Mutex
	mediaUntil  time.Time
	mediaCached NowPlaying
}

func NewPlatform() Platform {
	return &WindowsPlatform{}
}

func (w *WindowsPlatform) SendHotkey(vks []uint16) error {
	if len(vks) == 0 {
		return errors.New("no keys provided")
	}
	if modifierHeld() {
		// Brief wait in case a previous macro step is still releasing.
		time.Sleep(40 * time.Millisecond)
	}
	events := make([]winInput, 0, len(vks)*2)
	for _, vk := range vks {
		var flags uint32
		if KeyIsExtended(vk) {
			flags |= keyEventExt
		}
		events = append(events, winInput{kind: inputKeyboard, keyboard: keyboardInput{virtualKey: vk, flags: flags}})
	}
	for i := len(vks) - 1; i >= 0; i-- {
		flags := uint32(keyEventUp)
		if KeyIsExtended(vks[i]) {
			flags |= keyEventExt
		}
		events = append(events, winInput{kind: inputKeyboard, keyboard: keyboardInput{virtualKey: vks[i], flags: flags}})
	}
	sent := sendInputs(events)
	if sent != len(events) {
		// Release all pressed keys to prevent stuck modifiers.
		releases := make([]winInput, 0, len(vks))
		for i := len(vks) - 1; i >= 0; i-- {
			flags := uint32(keyEventUp)
			if KeyIsExtended(vks[i]) {
				flags |= keyEventExt
			}
			releases = append(releases, winInput{kind: inputKeyboard, keyboard: keyboardInput{virtualKey: vks[i], flags: flags}})
		}
		sendInputs(releases)
		return errors.New("Windows blocked keyboard input (target may be elevated)")
	}
	return nil
}

func (w *WindowsPlatform) TypeText(text string, paste bool) error {
	if text == "" {
		return nil
	}
	if paste {
		if err := setClipboardText(text); err != nil {
			return err
		}
		time.Sleep(25 * time.Millisecond)
		return w.SendHotkey([]uint16{vkControl, 'V'})
	}
	units := utf16.Encode([]rune(text))
	events := make([]winInput, 0, len(units)*2)
	for _, u := range units {
		if u == '\n' {
			events = append(events,
				winInput{kind: inputKeyboard, keyboard: keyboardInput{virtualKey: vkReturn}},
				winInput{kind: inputKeyboard, keyboard: keyboardInput{virtualKey: vkReturn, flags: keyEventUp}},
			)
			continue
		}
		if u == '\r' {
			continue
		}
		events = append(events,
			winInput{kind: inputKeyboard, keyboard: keyboardInput{scan: u, flags: keyEventUnicode}},
			winInput{kind: inputKeyboard, keyboard: keyboardInput{scan: u, flags: keyEventUnicode | keyEventUp}},
		)
	}
	if len(events) == 0 {
		return nil
	}
	if sendInputs(events) != len(events) {
		return errors.New("Windows blocked typing input")
	}
	return nil
}

func (w *WindowsPlatform) LaunchApp(target, args, workDir string) error {
	tPtr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	var aPtr, dPtr *uint16
	if strings.TrimSpace(args) != "" {
		aPtr, err = windows.UTF16PtrFromString(args)
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(workDir) != "" {
		dPtr, err = windows.UTF16PtrFromString(workDir)
		if err != nil {
			return err
		}
	}
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), tPtr, aPtr, dPtr, win.SW_SHOWNORMAL)
}

func (w *WindowsPlatform) OpenURL(rawURL string) error {
	tPtr, err := windows.UTF16PtrFromString(rawURL)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), tPtr, nil, nil, win.SW_SHOWNORMAL)
}

func (w *WindowsPlatform) RunScript(ctx context.Context, shell, script, workDir string, hidden bool) (string, error) {
	var cmd *exec.Cmd
	switch strings.ToLower(shell) {
	case "cmd":
		cmd = exec.CommandContext(ctx, "cmd.exe", "/C", script)
	case "python":
		cmd = exec.CommandContext(ctx, "python", "-c", script)
	default:
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	}
	if workDir != "" {
		cmd.Dir = workDir
	}
	if hidden {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	output := out.String()
	if len(output) > 1024 {
		output = output[:1024]
	}
	if err != nil {
		if strings.TrimSpace(output) != "" {
			return output, fmt.Errorf("%v: %s", err, strings.TrimSpace(output))
		}
		return "", err
	}
	return output, nil
}

func (w *WindowsPlatform) MediaAction(target string, volume int) (MediaStatus, error) {
	switch target {
	case "play_pause":
		if err := w.SendHotkey([]uint16{vkMediaPlay}); err != nil {
			return MediaStatus{}, err
		}
	case "next":
		if err := w.SendHotkey([]uint16{vkMediaNext}); err != nil {
			return MediaStatus{}, err
		}
	case "previous":
		if err := w.SendHotkey([]uint16{vkMediaPrev}); err != nil {
			return MediaStatus{}, err
		}
	case "volume_up", "volume_down", "mute", "set_volume":
		st, ok := applyMasterAudio(target, volume)
		if !ok {
			return MediaStatus{}, errors.New("audio endpoint unavailable")
		}
		return st, nil
	default:
		return MediaStatus{}, fmt.Errorf("unknown media target %q", target)
	}
	st, _ := w.ReadAudio()
	return st, nil
}

func (w *WindowsPlatform) ReadAudio() (MediaStatus, bool) {
	return applyMasterAudio("", 0)
}

func (w *WindowsPlatform) MicAction(mode string) (bool, bool) {
	return w.applyMics(mode)
}

func (w *WindowsPlatform) ReadMic() (bool, bool) {
	return w.applyMics("")
}

func (w *WindowsPlatform) SystemAction(target string) error {
	switch target {
	case "lock":
		r, _, _ := procLockWorkStation.Call()
		if r == 0 {
			return errors.New("LockWorkStation failed")
		}
		return nil
	case "desktop":
		return w.SendHotkey([]uint16{vkLWin, 'D'})
	case "screenshot":
		return w.SendHotkey([]uint16{vkLWin, vkShift, 'S'})
	case "sleep":
		r, _, _ := procSetSuspendState.Call(0, 0, 0)
		if r == 0 {
			return errors.New("SetSuspendState failed")
		}
		return nil
	case "shutdown":
		cmd := exec.Command("shutdown.exe", "/s", "/t", "0")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd.Run()
	default:
		return fmt.Errorf("unknown system action %q", target)
	}
}

func (w *WindowsPlatform) WindowAction(op, appName, mode string) (string, error) {
	appName = strings.TrimSpace(appName)

	// Smart Focus / Launch: bring running app window to front, or launch it if not open.
	if op == "focus" {
		if appName == "" {
			return "", errors.New("chưa nhập tên ứng dụng cần chuyển tới")
		}
		if hwnd := findAppWindow(appName); hwnd != 0 {
			bringWindowToFront(hwnd)
			return "Đã chuyển sang " + appName, nil
		}
		launchTarget := strings.TrimSpace(mode)
		if launchTarget == "" {
			launchTarget = appName
		}
		if err := w.LaunchApp(launchTarget, "", ""); err != nil {
			return "", fmt.Errorf("chưa mở %q và không khởi chạy được: %v", appName, err)
		}
		return "Đã mở " + appName, nil
	}

	var hwnd uintptr
	if appName != "" {
		hwnd = findAppWindow(appName)
		if hwnd == 0 {
			return "", fmt.Errorf("không tìm thấy cửa sổ ứng dụng %q đang mở", appName)
		}
	} else {
		hwnd, _, _ = procGetForegroundWindow.Call()
		if hwnd == 0 || isProtectedShellWindow(hwnd) {
			return "", errors.New("không có cửa sổ ứng dụng nào đang được chọn")
		}
		if op == "close" {
			var pid uint32
			procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
			if pid == uint32(os.Getpid()) {
				return "", errors.New("đang mở cửa sổ Bấm Đỡ — hãy bấm nút này khi đang dùng ứng dụng khác hoặc nhập tên App cụ thể")
			}
		}
	}

	switch op {
	case "minimize":
		procShowWindowAsync.Call(hwnd, swMinimize)
		return "", nil
	case "maximize":
		if mode == "maximize" {
			procShowWindowAsync.Call(hwnd, swMaximize)
			return "", nil
		}
		iconic, _, _ := procIsIconic.Call(hwnd)
		if iconic != 0 {
			procShowWindowAsync.Call(hwnd, swMaximize)
			return "", nil
		}
		zoomed, _, _ := procIsZoomed.Call(hwnd)
		if zoomed != 0 {
			procShowWindowAsync.Call(hwnd, swRestore)
		} else {
			procShowWindowAsync.Call(hwnd, swMaximize)
		}
		return "", nil
	case "close":
		r, _, _ := procPostMessageW.Call(hwnd, wmClose, 0, 0)
		if r == 0 {
			return "", errors.New("không thể gửi lệnh đóng cửa sổ")
		}
		return "", nil
	case "pin":
		gwlExStyle := ^uintptr(19) // -20
		exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
		if exStyle&wsExTopmost != 0 {
			hwndNoTopMost := ^uintptr(1) // -2
			procSetWindowPos.Call(hwnd, hwndNoTopMost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
			return "Đã bỏ ghim cửa sổ", nil
		}
		hwndTopMost := ^uintptr(0) // -1
		procSetWindowPos.Call(hwnd, hwndTopMost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
		return "Đã ghim cửa sổ luôn nổi", nil
	default:
		return "", fmt.Errorf("unknown window action %q", op)
	}
}

func bringWindowToFront(hwnd uintptr) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindowAsync.Call(hwnd, swRestore)
	}
	fg, _, _ := procGetForegroundWindow.Call()
	var fgThread uintptr
	if fg != 0 {
		fgThread, _, _ = procGetWindowThreadProcID.Call(fg, 0)
	}
	curThread, _, _ := procGetCurrentThreadId.Call()
	targetThread, _, _ := procGetWindowThreadProcID.Call(hwnd, 0)

	attachedFg := false
	attachedTarget := false
	if fgThread != 0 && fgThread != curThread {
		if r, _, _ := procAttachThreadInput.Call(curThread, fgThread, 1); r != 0 {
			attachedFg = true
		}
	}
	if targetThread != 0 && targetThread != curThread && targetThread != fgThread {
		if r, _, _ := procAttachThreadInput.Call(curThread, targetThread, 1); r != 0 {
			attachedTarget = true
		}
	}
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
	if attachedTarget {
		procAttachThreadInput.Call(curThread, targetThread, 0)
	}
	if attachedFg {
		procAttachThreadInput.Call(curThread, fgThread, 0)
	}
}

func windowClassName(hwnd uintptr) string {
	buf := make([]uint16, 128)
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func isProtectedShellWindow(hwnd uintptr) bool {
	switch windowClassName(hwnd) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "DV2ControlHost":
		return true
	}
	return false
}

func processBaseName(pid uint32) string {
	h, err := windows.OpenProcess(processQueryLimitedInfo, false, pid)
	if err != nil || h == 0 {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 512)
	size := uint32(len(buf))
	r, _, _ := procQueryFullProcessImage.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 || size == 0 {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(buf[:size]))
}

func matchesProcessName(procName, target string) bool {
	a := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(procName)), ".exe")
	b := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(target)), ".exe")
	return a != "" && b != "" && a == b
}

func findAppWindow(appName string) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 || isProtectedShellWindow(hwnd) {
			return 1
		}
		tlen, _, _ := procGetWindowTextLengthW.Call(hwnd)
		iconic, _, _ := procIsIconic.Call(hwnd)
		if tlen == 0 && iconic == 0 {
			return 1
		}
		var pid uint32
		procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == 0 {
			return 1
		}
		if matchesProcessName(processBaseName(pid), appName) {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

func (w *WindowsPlatform) ReadNowPlaying() NowPlaying {
	w.mediaMu.Lock()
	defer w.mediaMu.Unlock()
	if time.Now().Before(w.mediaUntil) {
		return w.mediaCached
	}
	w.mediaCached = readWindowsNowPlaying()
	w.mediaUntil = time.Now().Add(1500 * time.Millisecond)
	return w.mediaCached
}

func sendInputs(events []winInput) int {
	if len(events) == 0 {
		return 0
	}
	r, _, _ := procSendInput.Call(
		uintptr(len(events)),
		uintptr(unsafe.Pointer(&events[0])),
		unsafe.Sizeof(events[0]),
	)
	return int(r)
}

func modifierHeld() bool {
	for _, vk := range []uint16{vkControl, vkMenu, vkShift, vkLWin} {
		state, _, _ := procGetAsyncKey.Call(uintptr(vk))
		if state&0x8000 != 0 {
			return true
		}
	}
	return false
}

func setClipboardText(text string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	units := utf16.Encode([]rune(text))
	units = append(units, 0)
	byteLen := uintptr(len(units) * 2)

	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return errors.New("clipboard memory allocation failed")
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("clipboard lock failed")
	}
	dst := unsafe.Slice(*(**uint16)(unsafe.Pointer(&ptr)), len(units))
	copy(dst, units)
	procGlobalUnlock.Call(hMem)

	opened := false
	for range 5 {
		if r, _, _ := procOpenClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !opened {
		procGlobalFree.Call(hMem)
		return errors.New("could not open Windows clipboard")
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	if r, _, _ := procSetClipboard.Call(cfUnicodeText, hMem); r == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("SetClipboardData failed")
	}
	return nil
}

func (w *WindowsPlatform) ReadClipboard() (string, error) {
	opened := false
	for range 6 {
		if r, _, _ := procOpenClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !opened {
		return "", errors.New("could not open Windows clipboard")
	}
	defer procCloseClipboard.Call()
	hMem, _, _ := procGetClipboard.Call(cfUnicodeText)
	if hMem == 0 {
		return "", nil
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return "", errors.New("GlobalLock clipboard failed")
	}
	defer procGlobalUnlock.Call(hMem)
	p := *(**uint16)(unsafe.Pointer(&ptr))
	return windows.UTF16PtrToString(p), nil
}

// --- Core Audio COM helpers (Master Audio + Global Microphone Switch) ---

func comMethod(obj unsafe.Pointer, slot uintptr) uintptr {
	table := *(*unsafe.Pointer)(obj)
	return *(*uintptr)(unsafe.Add(table, slot*unsafe.Sizeof(uintptr(0))))
}

func releaseCOM(obj unsafe.Pointer) {
	if obj != nil {
		syscall.SyscallN(comMethod(obj, 2), uintptr(obj))
	}
}

func openEndpointVolume(flow uintptr) (unsafe.Pointer, func()) {
	runtime.LockOSThread()
	if win.FAILED(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) {
		runtime.UnlockOSThread()
		return nil, func() {}
	}
	cleanup := func() {
		win.CoUninitialize()
		runtime.UnlockOSThread()
	}
	var enumerator unsafe.Pointer
	if win.FAILED(win.CoCreateInstance(&clsidMMDeviceEnumerator, nil, win.CLSCTX_ALL, &iidMMDeviceEnumerator, &enumerator)) || enumerator == nil {
		cleanup()
		return nil, func() {}
	}
	var device unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(enumerator, 4), uintptr(enumerator), flow, eConsole, uintptr(unsafe.Pointer(&device)))
	releaseCOM(enumerator)
	if int32(hr) < 0 || device == nil {
		cleanup()
		return nil, func() {}
	}
	var endpoint unsafe.Pointer
	hr, _, _ = syscall.SyscallN(comMethod(device, 3), uintptr(device), uintptr(unsafe.Pointer(&iidAudioEndpointVolume)), win.CLSCTX_ALL, 0, uintptr(unsafe.Pointer(&endpoint)))
	releaseCOM(device)
	if int32(hr) < 0 || endpoint == nil {
		cleanup()
		return nil, func() {}
	}
	return endpoint, func() {
		releaseCOM(endpoint)
		cleanup()
	}
}

func applyMasterAudio(action string, targetVol int) (MediaStatus, bool) {
	endpoint, done := openEndpointVolume(eRender)
	if endpoint == nil {
		return MediaStatus{}, false
	}
	defer done()

	read := func() (MediaStatus, bool) {
		var level float32
		hr1, _, _ := syscall.SyscallN(comMethod(endpoint, 9), uintptr(endpoint), uintptr(unsafe.Pointer(&level)))
		var muted int32
		hr2, _, _ := syscall.SyscallN(comMethod(endpoint, 15), uintptr(endpoint), uintptr(unsafe.Pointer(&muted)))
		if int32(hr1) < 0 || int32(hr2) < 0 {
			return MediaStatus{}, false
		}
		return MediaStatus{
			Volume: int(math.Round(float64(level) * 100)),
			Muted:  muted != 0,
		}, true
	}

	switch action {
	case "volume_up":
		syscall.SyscallN(comMethod(endpoint, 17), uintptr(endpoint), 0)
	case "volume_down":
		syscall.SyscallN(comMethod(endpoint, 18), uintptr(endpoint), 0)
	case "mute":
		cur, ok := read()
		if !ok {
			return MediaStatus{}, false
		}
		next := uintptr(1)
		if cur.Muted {
			next = 0
		}
		syscall.SyscallN(comMethod(endpoint, 14), uintptr(endpoint), next, 0)
	case "set_volume":
		if targetVol < 0 {
			targetVol = 0
		}
		if targetVol > 100 {
			targetVol = 100
		}
		scalar := float32(targetVol) / 100.0
		syscall.SyscallN(comMethod(endpoint, 7), uintptr(endpoint), uintptr(math.Float32bits(scalar)), 0)
	}
	return read()
}

// applyMics enumerates all active capture devices and mutes/unmutes them cleanly.
func (w *WindowsPlatform) applyMics(mode string) (bool, bool) {
	w.micMu.Lock()
	defer w.micMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if win.FAILED(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) {
		return false, false
	}
	defer win.CoUninitialize()

	var enumerator unsafe.Pointer
	if win.FAILED(win.CoCreateInstance(&clsidMMDeviceEnumerator, nil, win.CLSCTX_ALL, &iidMMDeviceEnumerator, &enumerator)) || enumerator == nil {
		return false, false
	}
	defer releaseCOM(enumerator)

	// EnumAudioEndpoints(eCapture, DEVICE_STATE_ACTIVE=1) -> slot 3
	var collection unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(enumerator, 3), uintptr(enumerator), eCapture, 1, uintptr(unsafe.Pointer(&collection)))
	if int32(hr) < 0 || collection == nil {
		return false, false
	}
	defer releaseCOM(collection)

	var count uint32
	hr, _, _ = syscall.SyscallN(comMethod(collection, 3), uintptr(collection), uintptr(unsafe.Pointer(&count)))
	if int32(hr) < 0 || count == 0 {
		return false, false
	}

	type micDev struct {
		id       string
		endpoint unsafe.Pointer
		muted    bool
	}
	var devs []micDev
	defer func() {
		for _, d := range devs {
			releaseCOM(d.endpoint)
		}
	}()

	for i := uint32(0); i < count; i++ {
		var dev unsafe.Pointer
		hr, _, _ = syscall.SyscallN(comMethod(collection, 4), uintptr(collection), uintptr(i), uintptr(unsafe.Pointer(&dev)))
		if int32(hr) < 0 || dev == nil {
			continue
		}
		var idPtr *uint16
		hr, _, _ = syscall.SyscallN(comMethod(dev, 5), uintptr(dev), uintptr(unsafe.Pointer(&idPtr)))
		id := ""
		if int32(hr) >= 0 && idPtr != nil {
			id = windows.UTF16PtrToString(idPtr)
			win.CoTaskMemFree(uintptr(unsafe.Pointer(idPtr)))
		}
		var ep unsafe.Pointer
		hr, _, _ = syscall.SyscallN(comMethod(dev, 3), uintptr(dev), uintptr(unsafe.Pointer(&iidAudioEndpointVolume)), win.CLSCTX_ALL, 0, uintptr(unsafe.Pointer(&ep)))
		releaseCOM(dev)
		if int32(hr) < 0 || ep == nil || id == "" {
			continue
		}
		var m int32
		hr, _, _ = syscall.SyscallN(comMethod(ep, 15), uintptr(ep), uintptr(unsafe.Pointer(&m)))
		if int32(hr) < 0 {
			releaseCOM(ep)
			continue
		}
		devs = append(devs, micDev{id: id, endpoint: ep, muted: m != 0})
	}
	if len(devs) == 0 {
		return false, false
	}

	allMuted := func() bool {
		for _, d := range devs {
			if !d.muted {
				return false
			}
		}
		return true
	}

	if mode == "toggle" {
		if allMuted() {
			mode = "unmute"
		} else {
			mode = "mute"
		}
	}

	switch mode {
	case "mute":
		for i := range devs {
			if !devs[i].muted {
				hr, _, _ := syscall.SyscallN(comMethod(devs[i].endpoint, 14), uintptr(devs[i].endpoint), 1, 0)
				if int32(hr) >= 0 {
					devs[i].muted = true
					if !slices.Contains(w.silenced, devs[i].id) {
						w.silenced = append(w.silenced, devs[i].id)
					}
				}
			}
		}
	case "unmute":
		if allMuted() {
			// Unmute only devices silenced by DeckHop, or all if muted externally.
			unmutedAny := false
			for i := range devs {
				if slices.Contains(w.silenced, devs[i].id) {
					hr, _, _ := syscall.SyscallN(comMethod(devs[i].endpoint, 14), uintptr(devs[i].endpoint), 0, 0)
					if int32(hr) >= 0 {
						devs[i].muted = false
						unmutedAny = true
					}
				}
			}
			if !unmutedAny {
				for i := range devs {
					hr, _, _ := syscall.SyscallN(comMethod(devs[i].endpoint, 14), uintptr(devs[i].endpoint), 0, 0)
					if int32(hr) >= 0 {
						devs[i].muted = false
					}
				}
			}
			w.silenced = nil
		}
	}
	return allMuted(), true
}

// --- WinRT GlobalSystemMediaTransportControls (Now Playing) ---

func mediaGetObject(object unsafe.Pointer, slot uintptr) unsafe.Pointer {
	var result unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(object, slot), uintptr(object), uintptr(unsafe.Pointer(&result)))
	if int32(hr) < 0 {
		return nil
	}
	return result
}

func waitMediaObject(operation unsafe.Pointer, deadline time.Time) unsafe.Pointer {
	if operation == nil {
		return nil
	}
	defer releaseCOM(operation)
	var info unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(operation, 0), uintptr(operation), uintptr(unsafe.Pointer(&mediaAsyncInfo)), uintptr(unsafe.Pointer(&info)))
	if int32(hr) < 0 || info == nil {
		return nil
	}
	defer releaseCOM(info)
	for {
		var status int32
		hr, _, _ = syscall.SyscallN(comMethod(info, 7), uintptr(info), uintptr(unsafe.Pointer(&status)))
		if int32(hr) < 0 {
			return nil
		}
		switch status {
		case 1:
			return mediaGetObject(operation, 8)
		case 0:
		default:
			return nil
		}
		if !time.Now().Before(deadline) {
			syscall.SyscallN(comMethod(info, 9), uintptr(info))
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func mediaString(obj unsafe.Pointer, slot uintptr) string {
	var hstr uintptr
	hr, _, _ := syscall.SyscallN(comMethod(obj, slot), uintptr(obj), uintptr(unsafe.Pointer(&hstr)))
	if int32(hr) < 0 || hstr == 0 {
		return ""
	}
	defer procDeleteString.Call(hstr)
	var length uint32
	buf, _, _ := procRawString.Call(hstr, uintptr(unsafe.Pointer(&length)))
	if buf == 0 || length == 0 {
		return ""
	}
	if length > 4096 {
		length = 4096
	}
	text := *(**uint16)(unsafe.Pointer(&buf))
	return windows.UTF16ToString(unsafe.Slice(text, int(length)))
}

func readWindowsNowPlaying() NowPlaying {
	var track NowPlaying
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := procRoInitialize.Call(1)
	if int32(hr) < 0 {
		return track
	}
	defer procRoUninitialize.Call()

	name, err := windows.UTF16FromString("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	if err != nil {
		return track
	}
	var class uintptr
	hr, _, _ = procCreateString.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)-1), uintptr(unsafe.Pointer(&class)))
	runtime.KeepAlive(name)
	if int32(hr) < 0 {
		return track
	}
	defer procDeleteString.Call(class)

	var factory unsafe.Pointer
	hr, _, _ = procRoGetFactory.Call(class, uintptr(unsafe.Pointer(&mediaManagerStatics)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 || factory == nil {
		return track
	}
	defer releaseCOM(factory)

	deadline := time.Now().Add(350 * time.Millisecond)
	manager := waitMediaObject(mediaGetObject(factory, 6), deadline)
	if manager == nil {
		return track
	}
	defer releaseCOM(manager)

	session := mediaGetObject(manager, 6)
	if session == nil {
		return track
	}
	defer releaseCOM(session)

	if props := waitMediaObject(mediaGetObject(session, 7), deadline); props != nil {
		track.Title = strings.TrimSpace(mediaString(props, 6))
		track.Artist = strings.TrimSpace(mediaString(props, 9))
		releaseCOM(props)
	}
	if playback := mediaGetObject(session, 9); playback != nil {
		var status int32
		hr, _, _ := syscall.SyscallN(comMethod(playback, 7), uintptr(playback), uintptr(unsafe.Pointer(&status)))
		if int32(hr) >= 0 {
			switch status {
			case 4:
				track.Playback = "playing"
			case 5:
				track.Playback = "paused"
			default:
				track.Playback = "stopped"
			}
		}
		releaseCOM(playback)
	}
	return track
}
