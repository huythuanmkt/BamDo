//go:build !windows

package soundboard

func playAudioFile(string, int) error { return nil }
func StopAll()                        {}
