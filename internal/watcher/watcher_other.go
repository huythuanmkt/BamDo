//go:build !windows

package watcher

func ForegroundProcess() string     { return "" }
func ProcessNameByPID(uint32) string { return "" }
func RunningWindowApps() []string   { return nil }
