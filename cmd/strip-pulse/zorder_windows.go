package main

import (
	"fmt"
	"syscall"

	"github.com/egoist/mygo"
)

// Win32 z-order insert-after values. HWND_BOTTOM sends a normal (non-topmost)
// window to the bottom; with DisableFocus / WS_EX_NOACTIVATE a click on the
// window does not activate it and therefore does not bring it back to the top.
const (
	hwndBottom    = uintptr(1)
	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoActivate = 0x0010
)

var procSetWindowPos = user32.NewProc("SetWindowPos")

// sendWindowToBottom places the dashboard at the bottom of the normal window
// z-order. Windows has no persistent "bottom-most" flag: call this after show,
// and rely on the window's DisableFocus/WM_MOUSEACTIVATE handling to keep a
// click from re-activating and raising it.
func sendWindowToBottom(win *mygo.Window) error {
	if win == nil || win.NativeHandle() == 0 {
		return fmt.Errorf("window handle is not available")
	}
	r, _, err := procSetWindowPos.Call(
		uintptr(win.NativeHandle()), hwndBottom,
		0, 0, 0, 0,
		uintptr(swpNoMove|swpNoSize|swpNoActivate),
	)
	if r == 0 {
		if err != syscall.Errno(0) {
			return fmt.Errorf("SetWindowPos(HWND_BOTTOM): %w", err)
		}
		return fmt.Errorf("SetWindowPos(HWND_BOTTOM) failed")
	}
	return nil
}
