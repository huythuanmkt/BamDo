//go:build windows

package main

import (
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const startupRegPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const startupRegName = "DeckHop"

func setStartWithWindows(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, startupRegPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		err := key.DeleteValue(startupRegName)
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return key.SetStringValue(startupRegName, `"`+exe+`" --background`)
}

func isStartWithWindowsEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, startupRegPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	val, _, err := key.GetStringValue(startupRegName)
	return err == nil && strings.TrimSpace(val) != ""
}
