# Always-bottom desktop layer (0.4)

The default Strip Pulse dashboard is meant to stay behind other apps on the strip display, like a live wallpaper. This document records what MyGo can and cannot express and the Windows implementation that makes it work.

## What MyGo exposes

Checked against MyGo v1.0.0-beta.14 in `projects/github/egoist/mygo`:

- `WindowOptions.AlwaysOnTop` and `Window.SetAlwaysOnTop(bool)` / `Window.IsAlwaysOnTop()` only express the **topmost band**. There is no `ZIndex`, `Level`, `Bottom` or `AlwaysOnBottom` option. The generic Windows backend never calls `SetWindowPos` with `HWND_BOTTOM`.
- `WindowOptions.DisableFocus` is available. On Windows MyGo sets `WS_EX_NOACTIVATE` and returns `MA_NOACTIVATE` for `WM_MOUSEACTIVATE`. Pointer input still reaches the window, but it never activates or takes keyboard focus. The related Windows backend is in the same open-source MyGo repository.
- `Window.NativeHandle()` returns the top-level HWND on Windows (`window.go`), so an app can make its own Win32 z-order call.

## Why no pure "z-index" style setting exists

The Windows desktop has a topmost band, a normal top-level z-order and the desktop; it has no persistent "bottom" window style. `SetWindowPos(HWND_BOTTOM)` is an ordering operation, not a latched state. Ordinarily, activating a window (for example clicking it) moves it above other normal windows, so `HWND_BOTTOM` alone would be undone by the very click the user makes on the dashboard.

The combination used by Strip Pulse removes that activation path:

1. The main window is created with `WindowOptions.DisableFocus = true` (default via `--bottom=true`). This sets `WS_EX_NOACTIVATE` and MyGo answers pointer activation with `MA_NOACTIVATE`. Mouse clicks still reach the native UI buttons and handlers.
2. In `OnShow`, `sendWindowToBottom` calls `SetWindowPos(win.NativeHandle(), HWND_BOTTOM, x=0, y=0, cx=0, cy=0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)`.

The two parts are both needed. Without the bottom insertion the window is a normal window; without non-activation a click would raise it again. There is no new public MyGo API and no z-index value in the dashboard model.

## Verified on this Windows 11 machine

The implementation in [cmd/strip-pulse](../cmd/strip-pulse) was built and exercised with real pointer input:

- After show, `GetWindowLongPtr(GWL_EXSTYLE)` was `0x08000000` (`WS_EX_NOACTIVATE` set).
- In the visible top-level z-order the Strip Pulse window was index 19 of 21: below Chrome and File Explorer, directly above Program Manager. After a real mouse click on the `探索小显示器新功能子目录` bubble, its index and extended style were unchanged. The click still reached the button: DSH's window title changed from `go-kid — DeepSeek Harness` to `探索小显示器新功能子目录 — DeepSeek Harness` and DSH came to the foreground.
- DSH was then minimized (File Explorer became foreground). A real pointer click on the bottom-most window's `go-kid` bubble brought DSH back to the foreground, selected `go-kid`, and left Strip Pulse at the same bottom z-order.
- The settings window is a separate normal window and still takes focus normally. Tray menu callbacks (设置 / 退出) are unaffected.

The live window capture still works: `Window.CapturePage()` captured the same dashboard while the window was non-activating.

## Behaviour and caveats

- `--bottom` defaults to **true**. A normal window can be restored with `--bottom=false`; then the old focusable behaviour applies, Esc quits the dashboard, and clicking it raises it normally.
- In bottom mode keyboard input cannot reach the dashboard, so Esc does not quit it. Use the tray menu's **退出**. The bubble click still works because pointer input is delivered without activation.
- `+N` still only foregrounds DSH. A bubble click sends `/open` to the bridge and then focuses DSH as before. Because the clicked process received the last input, `SetForegroundWindow` for DSH succeeded even though Strip Pulse did not become active.
- This is Windows-specific together with the rest of this application. It keeps the dashboard below **normal** application windows. Topmost windows/overlays (for example always-on-top tools or an app's own topmost overlay) remain above it, which is expected. If another app is dragged onto the strip display and it is a normal window, it covers Strip Pulse.
- The z-order call happens after the dashboard is shown. Code that later calls `SetForegroundWindow` on the Strip Pulse dashboard itself or changes its style can of course change its position; normal pointer clicks do not.

## Reproduce

Build and start the default bottom mode:

```powershell
.\scripts\build.ps1 -Version 0.4.0
.\bin\strip-pulse.exe
# or, explicitly
.\bin\strip-pulse.exe --bottom=true
# old focusable mode
.\bin\strip-pulse.exe --bottom=false
```

To inspect the live window without changing focus (PowerShell + Add-Type/user32): read `GetWindowLongPtr(hwnd, GWL_EXSTYLE) & 0x08000000`, enumerate visible top-level windows with `EnumWindows` / `IsWindowVisible` and locate the `Strip Pulse` title in the top-to-bottom list. Real pointer tests used `SetCursorPos` + `mouse_event` on a UIAutomation-located bubble's center. The temporary probe logs and scripts are under the ignored `.runtime` directory; they are not part of the release.
