package main

import (
	"testing"

	"github.com/andrewwphillips/timers-wails/internal/settings"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestReachable(t *testing.T) {
	// A 1920x1080 primary screen with a taskbar, and a second screen to its left.
	screens := []*application.Screen{
		{WorkArea: application.Rect{X: 0, Y: 0, Width: 1920, Height: 1040}},
		{WorkArea: application.Rect{X: -1280, Y: 0, Width: 1280, Height: 984}},
	}

	tests := []struct {
		name string
		b    settings.WindowBounds
		want bool
	}{
		{"fully on primary", settings.WindowBounds{X: 100, Y: 100, Width: 500, Height: 780}, true},
		{"on the left-hand screen", settings.WindowBounds{X: -900, Y: 50, Width: 500, Height: 780}, true},
		{"mostly off the right edge but title bar still grabbable",
			settings.WindowBounds{X: 1850, Y: 100, Width: 500, Height: 780}, true},
		{"only a sliver on screen", settings.WindowBounds{X: 1900, Y: 100, Width: 500, Height: 780}, false},
		{"title bar above the top of every screen",
			settings.WindowBounds{X: 100, Y: -300, Width: 500, Height: 780}, false},
		{"on a monitor that has been unplugged",
			settings.WindowBounds{X: 3000, Y: 100, Width: 500, Height: 780}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := reachable(screens, &tc.b); got != tc.want {
				t.Errorf("reachable(%+v) = %v, want %v", tc.b, got, tc.want)
			}
		})
	}
}

func TestReachableTrustsBoundsWithNoScreenInfo(t *testing.T) {
	b := settings.WindowBounds{X: 5000, Y: 5000, Width: 500, Height: 780}
	if !reachable(nil, &b) {
		t.Error("reachable with no screens = false, want true (nothing to check against)")
	}
}

// windowOpts returns window options like main.go's: a default size and the
// limits a saved size is clamped to.
func windowOpts() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Width: 500, Height: 780,
		MinWidth: 350, MaxWidth: 700, MinHeight: 520,
	}
}

func TestApplySavedBoundsFirstRun(t *testing.T) {
	opts := windowOpts()
	applySavedBounds(&opts, nil)

	// The options struct holds a map, so compare the fields that would change.
	want := windowOpts()
	if opts.InitialPosition != want.InitialPosition || opts.X != want.X || opts.Y != want.Y ||
		opts.Width != want.Width || opts.Height != want.Height ||
		opts.StartState != want.StartState || opts.AlwaysOnTop != want.AlwaysOnTop {
		t.Errorf("with nothing saved, options changed to %+v", opts)
	}
}

func TestApplySavedBounds(t *testing.T) {
	tests := []struct {
		name string
		b    settings.WindowBounds
		// What the options should end up with.
		width, height int
		maximised     bool
		onTop         bool
	}{
		{"position and size",
			settings.WindowBounds{X: -900, Y: 50, Width: 520, Height: 800}, 520, 800, false, false},
		{"too narrow and too short is clamped up",
			settings.WindowBounds{X: 10, Y: 10, Width: 200, Height: 300}, 350, 520, false, false},
		{"too wide is clamped down; no maximum height",
			settings.WindowBounds{X: 10, Y: 10, Width: 1200, Height: 2000}, 700, 2000, false, false},
		{"maximised",
			settings.WindowBounds{X: 10, Y: 10, Width: 500, Height: 780, Maximised: true}, 500, 780, true, false},
		{"always on top",
			settings.WindowBounds{X: 10, Y: 10, Width: 500, Height: 780, AlwaysOnTop: true}, 500, 780, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := windowOpts()
			applySavedBounds(&opts, &tc.b)

			if opts.InitialPosition != application.WindowXY || opts.X != tc.b.X || opts.Y != tc.b.Y {
				t.Errorf("position = %v (%d, %d), want WindowXY (%d, %d)",
					opts.InitialPosition, opts.X, opts.Y, tc.b.X, tc.b.Y)
			}
			if opts.Width != tc.width || opts.Height != tc.height {
				t.Errorf("size = %dx%d, want %dx%d", opts.Width, opts.Height, tc.width, tc.height)
			}
			if got := opts.StartState == application.WindowStateMaximised; got != tc.maximised {
				t.Errorf("starts maximised = %v, want %v", got, tc.maximised)
			}
			if opts.AlwaysOnTop != tc.onTop {
				t.Errorf("AlwaysOnTop = %v, want %v", opts.AlwaysOnTop, tc.onTop)
			}
		})
	}
}

func TestClamp(t *testing.T) {
	if got := clamp(300, 350, 700); got != 350 {
		t.Errorf("clamp below min = %d, want 350", got)
	}
	if got := clamp(900, 350, 700); got != 700 {
		t.Errorf("clamp above max = %d, want 700", got)
	}
	if got := clamp(2000, 520, 0); got != 2000 {
		t.Errorf("clamp with no max = %d, want 2000", got)
	}
}
