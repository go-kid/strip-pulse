package main

import (
	"fmt"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                   = windows.NewLazySystemDLL("user32.dll")
	procGetWindowTextW       = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procGetClassNameW        = user32.NewProc("GetClassNameW")
	procShowWindow           = user32.NewProc("ShowWindow")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow  = user32.NewProc("GetForegroundWindow")
)

func windowText(hwnd windows.HWND) string {
	n, _, _ := procGetWindowTextLengthW.Call(uintptr(hwnd))
	if n == 0 {
		return ""
	}
	buffer := make([]uint16, n+1)
	procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return windows.UTF16ToString(buffer)
}

func windowClass(hwnd windows.HWND) string {
	buffer := make([]uint16, 128)
	n, _, _ := procGetClassNameW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buffer[:n])
}

// findDSHWindow finds the visible Electron main window. DSH uses a Chromium
// widget class and titles it "DeepSeek Harness" or "<session> — DeepSeek Harness".
func findDSHWindow() windows.HWND {
	var found windows.HWND
	callback := windows.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
		if !windows.IsWindowVisible(hwnd) || windowClass(hwnd) != "Chrome_WidgetWin_1" {
			return 1
		}
		title := windowText(hwnd)
		if title == "DeepSeek Harness" || strings.HasSuffix(title, " — DeepSeek Harness") {
			found = hwnd
			return 0
		}
		return 1
	})
	_ = windows.EnumWindows(callback, nil)
	return found
}

// focusDSHWindow brings the existing DSH window to the foreground. The
// registered dsh://open protocol alone did not restore foreground focus on
// this Windows setup, so use Win32 first and fall back to the protocol only
// when DSH is not running yet.
func focusDSHWindow() error {
	if hwnd := findDSHWindow(); hwnd != 0 {
		// SW_RESTORE, in case it was minimized. The call does nothing harmful
		// to a normal visible window.
		procShowWindow.Call(uintptr(hwnd), 9)
		procSetForegroundWindow.Call(uintptr(hwnd))
		if foreground, _, _ := procGetForegroundWindow.Call(); foreground == uintptr(hwnd) {
			return nil
		}
		// SetForegroundWindow can be refused by foreground lock rules. A
		// second attempt after the restore is enough for the normal click path;
		// return an error so it is visible in the log if it still failed.
		time.Sleep(80 * time.Millisecond)
		procSetForegroundWindow.Call(uintptr(hwnd))
		if foreground, _, _ := procGetForegroundWindow.Call(); foreground == uintptr(hwnd) {
			return nil
		}
		return fmt.Errorf("could not foreground DSH window %#x", hwnd)
	}

	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	uri, err := windows.UTF16PtrFromString("dsh://open")
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, uri, nil, nil, 1); err != nil {
		return fmt.Errorf("open dsh://open: %w", err)
	}
	return nil
}
