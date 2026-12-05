//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// showWindowMenu does nothing: only Windows has a window menu to show.
func showWindowMenu(*application.WebviewWindow, WindowMenuRequest, bool) {}

// interceptWindowMessage does nothing; Wails only calls it on Windows.
func (s *TimerService) interceptWindowMessage(uintptr, uint32, uintptr, uintptr) (uintptr, bool) {
	return 0, false
}
