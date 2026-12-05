// Timers allows you to quickly start any number of countdown timers,
// at once, each set by hand or from a configurable preset, and each flashes and
// sounds an alarm when it reaches zero.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/andrewwphillips/timers-wails/internal/settings"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	path, err := settings.DefaultPath()
	if err != nil {
		log.Fatalf("timers settings error: %v", err)
	}

	// Keep WebView2's data (cache, cookies...) alongside timers.json rather than in
	// %APPDATA%\timers.exe (see WebviewUserDataPath), so the app has a single folder.
	// WebView2 adds its own EBWebView subfolder here (only on Windows).
	dataDir := filepath.Dir(path)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("timers settings error: %v", err)
	}

	store := settings.NewStore(path)
	timers := NewTimerService(store)

	// The window's saved position is needed before the window exists, which is
	// before the service loads everything else at startup. A read error is
	// ignored here; the service reports it when it loads the file again.
	saved, _ := store.Load()

	app := application.New(application.Options{
		Name:        "Go Timers",
		Description: "Countdown timers",
		Services: []application.Service{
			application.NewService(timers),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: alarmMiddleware(timers),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: dataDir,
			// Handles the app's own items in the window menu ("Always on top").
			WndProcInterceptor: timers.interceptWindowMessage,
		},
	})

	opts := application.WebviewWindowOptions{
		Title:              "Go Timers",
		Width:              500,
		Height:             780,
		MinWidth:           350,
		MaxWidth:           700,
		MinHeight:          520,
		BackgroundColour:   application.NewRGB(17, 18, 23),
		URL:                "/",
		ZoomControlEnabled: true,
		// The page draws its own title bar (frontend TitleBar.vue) so it can
		// hold extra buttons. macOS keeps its native traffic lights over a
		// transparent title bar instead: a frameless Mac window loses them.
		Frameless: runtime.GOOS != "darwin",
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHidden,
		},
	}
	applySavedBounds(&opts, saved.Window)

	// Assigned before Run so that the service's tick loop, which starts during
	// Run, never sees a nil window value.
	timers.window = app.Window.NewWithOptions(opts)
	timers.rememberWindowOnClose()

	if err := app.Run(); err != nil {
		log.Fatalf("timers app error: %v", err)
	}
}
