//go:build !windows

package actions

import "context"

type stubPlatform struct{}

func NewPlatform() Platform { return stubPlatform{} }

func (stubPlatform) SendHotkey([]uint16) error { return ErrUnsupportedPlatform }
func (stubPlatform) TypeText(string, bool) error { return ErrUnsupportedPlatform }
func (stubPlatform) ReadClipboard() (string, error) { return "", ErrUnsupportedPlatform }
func (stubPlatform) LaunchApp(string, string, string) error { return ErrUnsupportedPlatform }
func (stubPlatform) OpenURL(string) error { return ErrUnsupportedPlatform }
func (stubPlatform) RunScript(context.Context, string, string, string, bool) (string, error) {
	return "", ErrUnsupportedPlatform
}
func (stubPlatform) MediaAction(string, int) (MediaStatus, error) {
	return MediaStatus{}, ErrUnsupportedPlatform
}
func (stubPlatform) MicAction(string) (bool, bool) { return false, false }
func (stubPlatform) SystemAction(string) error { return ErrUnsupportedPlatform }
func (stubPlatform) WindowAction(string, string, string) (string, error) {
	return "", ErrUnsupportedPlatform
}
func (stubPlatform) ReadAudio() (MediaStatus, bool) { return MediaStatus{}, false }
func (stubPlatform) ReadMic() (bool, bool) { return false, false }
func (stubPlatform) ReadNowPlaying() NowPlaying { return NowPlaying{} }
