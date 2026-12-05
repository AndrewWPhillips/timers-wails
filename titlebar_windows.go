//go:build windows

package main

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// titleBarColours reads the accent colours Windows 10/11 paint title bars
// with, but only when "Show accent colour on title bars and window borders"
// is on (ColorPrevalence); otherwise title bars follow the light/dark theme
// and the page keeps its own. This is what Chromium does for its title bar.
//
// AccentColorInactive is only present if the user has set it; without it
// Windows paints inactive title bars in the theme's plain colour.
func titleBarColours() TitleBarColours {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return TitleBarColours{}
	}
	defer key.Close()

	if on, _, err := key.GetIntegerValue("ColorPrevalence"); err != nil || on == 0 {
		return TitleBarColours{}
	}
	var c TitleBarColours
	if v, _, err := key.GetIntegerValue("AccentColor"); err == nil {
		c.Active = abgrToCSS(v)
	}
	if v, _, err := key.GetIntegerValue("AccentColorInactive"); err == nil {
		c.Inactive = abgrToCSS(v)
	}
	return c
}

// abgrToCSS converts a DWM colour (0xAABBGGRR) to "#rrggbb".
func abgrToCSS(v uint64) string {
	return fmt.Sprintf("#%02x%02x%02x", v&0xff, (v>>8)&0xff, (v>>16)&0xff)
}
