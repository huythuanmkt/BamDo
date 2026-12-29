//go:build !windows

package audio

import "errors"

func ListSessions() []AppSession                        { return nil }
func SetAppAudio(string, string, int) (AppSession, error) { return AppSession{}, errors.New("unsupported platform") }
func ListOutputDevices() []OutputDevice                 { return nil }
func SetOutputDevice(string) (OutputDevice, error)      { return OutputDevice{}, errors.New("unsupported platform") }
func ReadBrightness() (int, bool)                       { return 75, false }
func SetBrightness(p int) (int, error)                  { return ClampPercent(p), errors.New("unsupported platform") }
