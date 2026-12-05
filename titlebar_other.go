//go:build !windows

package main

// titleBarColours has nothing to report: only Windows colours title bars
// from a system accent setting here.
func titleBarColours() TitleBarColours { return TitleBarColours{} }
