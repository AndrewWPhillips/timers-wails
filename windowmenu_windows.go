//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

var (
	procEnableMenuItem     = user32.NewProc("EnableMenuItem")
	procSetMenuDefaultItem = user32.NewProc("SetMenuDefaultItem")
	procGetDoubleClickTime = user32.NewProc("GetDoubleClickTime")
	procGetMenuState       = user32.NewProc("GetMenuState")
	procGetMenuItemID      = user32.NewProc("GetMenuItemID")
	procInsertMenuW        = user32.NewProc("InsertMenuW")
)

// scAlwaysOnTop is the window menu's "Always on top" command. Our own
// system-command ids must be below 0xF000 (Windows' own SC_ ids) with the low
// four bits clear, which Windows uses internally in WM_SYSCOMMAND.
const scAlwaysOnTop = 0x0100

// menuStateMissing is what GetMenuState returns for an item that isn't there.
const menuStateMissing = 0xFFFFFFFF

// iconClickGrace is how long after the menu is dismissed by a click on the
// icon that a request from that same click is ignored, in case the click also
// reaches the page and asks for the menu again. A native icon click toggles
// the menu: the click that closes it does not reopen it.
const iconClickGrace = 300 * time.Millisecond

// suppressIconUntil and closing are only touched on the UI thread (inside
// InvokeAsync), so need no lock.
var (
	suppressIconUntil time.Time
	closing           bool
)

// showWindowMenu shows the system (window) menu, as a native title bar does
// when its icon is clicked or the bar is right-clicked, and carries out the
// chosen command. A second click on the icon within the double-click time
// closes the window instead, as natively.
//
// The window is frameless, so Windows never opens this menu by itself; it is
// tracked here on the UI thread, which a popup menu requires.
func showWindowMenu(win *application.WebviewWindow, req WindowMenuRequest, onTop bool) {
	application.InvokeAsync(func() {
		if closing || (req.FromIcon && time.Now().Before(suppressIconUntil)) {
			return
		}
		hwnd := w32.HWND(uintptr(win.NativeWindow()))
		if hwnd == 0 {
			return
		}
		menu := w32.GetSystemMenu(hwnd, false)
		if menu == 0 {
			return
		}
		setWindowMenuStates(menu, win.IsMaximised())
		setOwnMenuItems(menu, onTop)

		x, y := w32.ClientToScreen(hwnd, req.X, req.Y)
		opened := time.Now()
		w32.SetForegroundWindow(hwnd)
		cmd := w32.TrackPopupMenuCommand(menu, w32.TPM_LEFTALIGN|w32.TPM_TOPALIGN|w32.TPM_RIGHTBUTTON,
			int32(x), int32(y), hwnd, nil)
		// Lets the menu close properly when it was dismissed by clicking
		// elsewhere (see the TrackPopupMenu remarks).
		w32.PostMessage(hwnd, w32.WM_NULL, 0, 0)

		if cmd == 0 && req.FromIcon && clickedIcon(hwnd, req) {
			suppressIconUntil = time.Now().Add(iconClickGrace)
			if time.Since(opened) <= doubleClickTime() {
				cmd = w32.SC_CLOSE
			}
		}
		if cmd == 0 {
			return
		}
		if cmd == w32.SC_CLOSE {
			closing = true
		}
		// The same message the native menu sends, so the window reacts as it
		// would to it: Close goes through WM_CLOSE (and the bounds are saved),
		// Move and Size start the keyboard move/size modes, and our own items
		// reach interceptWindowMessage just as from the Alt+Space menu.
		w32.PostMessage(hwnd, w32.WM_SYSCOMMAND, cmd, 0)
	})
}

// setWindowMenuStates enables the items that apply, as Windows itself does
// before showing the menu (which TrackPopupMenu alone does not), and makes
// Close the bold default item.
func setWindowMenuStates(menu w32.HMENU, maximised bool) {
	enable := func(item uintptr, on bool) {
		flags := uintptr(w32.MF_BYCOMMAND | w32.MF_GRAYED)
		if on {
			flags = w32.MF_BYCOMMAND | w32.MF_ENABLED
		}
		_, _, _ = procEnableMenuItem.Call(uintptr(menu), item, flags)
	}
	enable(w32.SC_RESTORE, maximised)
	enable(w32.SC_MOVE, !maximised)
	enable(w32.SC_SIZE, !maximised)
	enable(w32.SC_MAXIMIZE, !maximised)
	enable(w32.SC_MINIMIZE, true)
	enable(w32.SC_CLOSE, true)
	_, _, _ = procSetMenuDefaultItem.Call(uintptr(menu), w32.SC_CLOSE, 0)
}

// setOwnMenuItems adds the app's own items to the window menu, if not already
// there, and ticks "Always on top" to match the window. Items added to a
// window's system menu stay in it, so the Alt+Space menu, which Windows shows
// itself, has them too.
func setOwnMenuItems(menu w32.HMENU, onTop bool) {
	state, _, _ := procGetMenuState.Call(uintptr(menu), scAlwaysOnTop, w32.MF_BYCOMMAND)
	if uint32(state) == menuStateMissing {
		insertMenuItem(menu, ownItemsPosition(menu), scAlwaysOnTop, "Always on &Top")
	}
	check := uint(w32.MF_BYCOMMAND | w32.MF_UNCHECKED)
	if onTop {
		check = w32.MF_BYCOMMAND | w32.MF_CHECKED
	}
	w32.CheckMenuItem(menu, scAlwaysOnTop, check)
}

// ownItemsPosition is where the app's items go: the end of the Restore ...
// Maximize group, i.e. before the separator above Close (or before Close
// itself if there is no separator; the end if there is no Close).
func ownItemsPosition(menu w32.HMENU) int {
	n := w32.GetMenuItemCount(menu)
	for i := 0; i < n; i++ {
		id, _, _ := procGetMenuItemID.Call(uintptr(menu), uintptr(i))
		if id != w32.SC_CLOSE {
			continue
		}
		if i > 0 {
			// A separator's id is 0.
			if prev, _, _ := procGetMenuItemID.Call(uintptr(menu), uintptr(i-1)); prev == 0 {
				return i - 1
			}
		}
		return i
	}
	return n
}

func insertMenuItem(menu w32.HMENU, pos int, id uintptr, label string) {
	text, err := syscall.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	_, _, _ = procInsertMenuW.Call(uintptr(menu), uintptr(pos), w32.MF_BYPOSITION|w32.MF_STRING,
		id, uintptr(unsafe.Pointer(text)))
}

// interceptWindowMessage sees every window message before Wails does (see
// WndProcInterceptor in main.go). It handles the app's own window menu items,
// whichever way the menu was opened.
func (s *TimerService) interceptWindowMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) (uintptr, bool) {
	// Every message for every window comes here, so check the cheap things first.
	if msg != w32.WM_INITMENUPOPUP && msg != w32.WM_SYSCOMMAND {
		return 0, false
	}
	if s.window == nil || hwnd != uintptr(s.window.NativeWindow()) {
		return 0, false
	}
	switch msg {
	case w32.WM_INITMENUPOPUP:
		// Alt+Space: Windows is about to show the menu itself. The high word
		// of lParam marks the window menu, and wParam is the menu shown. (Not
		// WM_INITMENU: its wParam is not the menu GetSystemMenu returns.)
		if lParam>>16&0xFFFF != 0 && wParam != 0 {
			setOwnMenuItems(w32.HMENU(wParam), s.isAlwaysOnTop())
		}
	case w32.WM_SYSCOMMAND:
		if wParam&0xFFF0 == scAlwaysOnTop {
			// Off the UI thread, which SetAlwaysOnTop waits on.
			go s.toggleAlwaysOnTop()
			return 0, true
		}
	}
	return 0, false
}

// clickedIcon reports whether the menu was just dismissed by pressing the
// left button over the icon.
func clickedIcon(hwnd w32.HWND, req WindowMenuRequest) bool {
	if w32.GetAsyncKeyState(w32.VK_LBUTTON)&0x8001 == 0 {
		return false
	}
	sx, sy, ok := w32.GetCursorPos()
	if !ok {
		return false
	}
	x, y, ok := w32.ScreenToClient(hwnd, sx, sy)
	return ok && x >= req.IconLeft && x < req.IconRight && y >= req.IconTop && y < req.IconBottom
}

func doubleClickTime() time.Duration {
	ms, _, _ := procGetDoubleClickTime.Call()
	return time.Duration(ms) * time.Millisecond
}
