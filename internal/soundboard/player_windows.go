//go:build windows

package soundboard

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winmm             = windows.NewLazySystemDLL("winmm.dll")
	procMciSendString = winmm.NewProc("mciSendStringW")
	aliasCounter      atomic.Uint64
	activeMu          sync.Mutex
	activeAliases     []string
)

func mci(cmd string) error {
	p, err := windows.UTF16PtrFromString(cmd)
	if err != nil {
		return err
	}
	r, _, _ := procMciSendString.Call(uintptr(unsafe.Pointer(p)), 0, 0, 0)
	if r != 0 {
		return fmt.Errorf("mci error %d", r)
	}
	return nil
}

func playAudioFile(path string, volume int) error {
	alias := fmt.Sprintf("dh_snd_%d", aliasCounter.Add(1))
	openCmd := fmt.Sprintf(`open "%s" type mpegvideo alias %s`, path, alias)
	if err := mci(openCmd); err != nil {
		// Fallback for strict WAV devices
		if err2 := mci(fmt.Sprintf(`open "%s" type waveaudio alias %s`, path, alias)); err2 != nil {
			return err
		}
	}
	_ = mci(fmt.Sprintf("setaudio %s volume to %d", alias, volume*10))
	if err := mci(fmt.Sprintf("play %s from 0", alias)); err != nil {
		_ = mci("close " + alias)
		return err
	}

	activeMu.Lock()
	activeAliases = append(activeAliases, alias)
	// Keep list tidy by closing old finished handles after 30s
	activeMu.Unlock()

	go func(a string) {
		time.Sleep(30 * time.Second)
		_ = mci("close " + a)
	}(alias)
	return nil
}

// StopAll halts all currently playing soundboard clips.
func StopAll() {
	activeMu.Lock()
	list := activeAliases
	activeAliases = nil
	activeMu.Unlock()
	for _, a := range list {
		_ = mci("stop " + a)
		_ = mci("close " + a)
	}
}
