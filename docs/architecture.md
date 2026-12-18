# Architecture

Strip Pulse is deliberately small: one executable, a few internal seams, no runtime services, and an optional DSH bridge bundle.

~~~text
Win32 CPU / memory APIs ─┐
nvidia-smi (hidden child) ├─> internal/pulse Sampler ──> immutable Snapshot (1 s)
world clocks / calendar  ┘                               │
                                                          ▼
                         cmd/strip-pulse ui.Signal[Snapshot] ──> MyGo native ui.View
                                                          │
                                                          ├── text/bindings (progress, clock, cards)
                                                          └── Draw + Repaint (60 s CPU/GPU sparkline)

mygo.Screen.Displays() ──> internal/stripui.PickDisplay ──> WindowOptions (borderless kiosk)

DSH Host bridge /active ──> internal/dshclient poller ──> header bubble signal
header bubble click ──> POST /open ──> DSH Client polls ──> ctx.uiWorkspace.openSession
~~~

## Packages

| Package | Responsibility |
|---|---|
| cmd/strip-pulse | CLI flags, lifecycle, the dashboard `ui.View`, tray icon/menu, and the independent Settings window. |
| internal/pulse | A 1 s telemetry sampler and one comparable Snapshot value. Contains Windows CPU/memory reads, nvidia-smi polling, calendar/world-clock derivation and 60-sample CPU/GPU history. No MyGo import, easy to test. |
| internal/stripui | Display listing/picking, borderless WindowOptions, log file setup, `Window.CapturePage` self-screenshot helper. |
| internal/dshclient | Authenticated client for the DSH loopback bridge: `GET /active` and `POST /open`; standard library only. |
| integrations/dsh-strip-pulse-bridge | Optional DSH Host + Client bundle: lists running/recent Sessions, keeps the token-protected loopback endpoint, passes a pending open request to `ctx.uiWorkspace.openSession`. |

## Data flow and thread model

1. `pulse.NewSampler()` reads a CPU baseline. `Sampler.Run(ctx)` is started once from main.
2. Every second it reads `GetSystemTimes` idle/kernel/user deltas (total = kernel+user; idle is included in kernel), `GlobalMemoryStatusEx`, and builds a new Snapshot. Every second tick it refreshes GPU readings with nvidia-smi; that child is started with `CREATE_NO_WINDOW` and `HideWindow` so no console flashes.
3. For the native view, another ticker runs in a goroutine and calls `win.Update(func(){ snap.Set(sampler.Snapshot()) })`. **Signals are owned by the UI thread**: `win.Update` posts the write to the UI thread and batches rebinding/painting. Never call `Signal.Set` directly from the sampler goroutine.
4. The view is built **once**. Texts, bar widths and the chart are bound to the Snapshot signal, so only changed properties cause work. The chart is drawn with `ui.Painter.StrokePolyline`; a `ui.Effect` reads the signal and calls `element.Repaint()`.

## Why the Snapshot is comparable

`ui.NewSignal[T]` requires a comparable T. The Snapshot intentionally contains only strings, numbers, booleans and fixed arrays (`World [4]string`, `CPUHistory [60]float32`, `GPUHistory [60]float32`). It has no slices. That keeps the whole state in one signal and makes equality cheap.

## Window placement

`mygo.Screen.Displays()` returns DIP rectangles and is available once `App.WhenReady` runs. Auto-selection chooses the largest non-primary display with width >= 1200 DIP, height >= 300 DIP and aspect >= 2.5. On the reference machine:

| index | id | primary | bounds (DIP) | scale | label |
|---:|---:|:---:|---|---:|---|
| 0 | 65649 | true | 0,0 2194×1234 | 1.75 | \\.\DISPLAY2 |
| 1 | 131073 | false | 0,1234 2194×629 | 1.75 | \\.\DISPLAY1 |

`WindowOptions` uses an explicit `Position` pointer (0,0 is then literal), `Frameless: true`, `DisableResize/Move/Minimize/Maximize/FullScreen`, `DisableShadow`, `SkipTaskbar`, and the background colour. DIP 2194×629 at 175% yields about 3840×1101 physical pixels.

## Lifecycle and safety

- Esc in the dashboard is registered with `ui.Shortcut` and calls `mygo.App.Quit`; closing the window cancels the context and stops the sampler, UI timer and DSH poller. Esc in Settings closes only the settings window.
- `--exit-after` schedules `mygo.App.Quit` for smoke tests and screenshots.
- The default dashboard uses `DisableFocus` (WS_EX_NOACTIVATE, MA_NOACTIVATE on mouse activation) and calls `SetWindowPos(win.NativeHandle(), HWND_BOTTOM, ...)` after show via `cmd/strip-pulse/zorder_windows.go`. This makes it a non-activating bottom layer below other normal windows; `--bottom=false` restores the old focusable/Esc behaviour. Tray 退出 quits in bottom mode. See [docs/always-bottom.md](always-bottom.md).
- `--log PATH` redirects the standard logger to an append-mode file because the Windows GUI-subsystem build has no console.
- `--screenshot PATH` uses MyGo's own `Window.CapturePage()` after a delay. It is a self-screenshot, not a desktop screen grab.
- The full-screen window has no title bar; Esc is the normal interactive exit. A shortcut can also call `Stop-Process -Name strip-pulse`.

## Tray and settings (0.2)

- During `WhenReady`, after the dashboard window exists, `setupTray` creates one `mygo.Tray` (ID `strip-pulse`) with the embedded 64×64 black-on-transparent template icon and tooltip. `IconIsTemplate` lets Windows/macOS tint it for a dark or light shell.
- The tray menu has exactly two items: **设置** → `openSettings`, and **退出** → `mygo.App.Quit`. The tray pointer is kept in package-level state. MyGo manages the native right-click context menu.
- `openSettings` is single-instance. `settingsWindow` tracks the window; closing it clears the pointer. If it already exists, a second click calls `Show()` and `Focus()` instead of creating another window. The window is 820×520 DIP initially (minimum 680×420), resizable, centred on the primary display WorkArea, and intentionally is not always-on-top or parented to the strip window.
- `settingsView` has a left section menu (currently **通用**) and a right pane. The pane contains the **开机自启** `ui.Checkbox` bound to one shared boolean signal. Opening Settings reads the real state with `mygo.App.OpenAtLogin()`. A `ui.Watch` calls `mygo.App.SetOpenAtLogin(enabled)` after a checkbox change; the first run does not write. Success shows a short inline confirmation. Failure logs the error, shows **修改失败：…**, and reverts the checkbox to the last applied value.
- On Windows the MyGo login-item API manages the current user Run entry. The app is intentionally not self-elevating, so this works with a normal token. The checkbox change applies immediately; there is no Save button.
- `--open-settings` calls the same `openSettings` function after setup for automation/testing. `Strip Pulse — 设置` is the window title.

## DSH bubbles (0.3)

- `dshclient.New` reads `%DSH_HOME%/strip-pulse-bridge.token` (or `~/.dsh/strip-pulse-bridge.token`). `--dsh-bridge-url` defaults to `http://127.0.0.1:47320`; an empty URL disables the feature. A missing token or bridge is logged and the dashboard runs normally.
- `dshUI.poll` calls `/active` every second with a Bearer token. `dshData` intentionally drops bridge timestamps and contains only display fields: Session id, title, state, plus an overflow count. `newDSHUI` uses `ui.NewSignalFunc` with `slices.Equal`, so equal snapshots do not trigger UI work. Three consecutive failures clear the bubbles; the next success restores them.
- The bridge returns the authoritative `SessionSummary.running` flag plus a two-minute recent window tracked from `api-session/status` transitions. It mirrors DSH sessions, not inbox/background jobs or schedule tasks. Empty titles display as `未命名会话`.
- `dshHeader` uses `ui.Show` and `ui.For` inside a pair of spacers between the brand and the status pills. Running bubbles have a lime dot, recent ones a teal dot. There are at most three bubbles plus a `+N` button. Clicking a bubble calls `POST /open`; clicking `+N` only focuses DSH.
- `focusDSHWindow` enumerates visible Chromium top-level windows for DSH titles (`DeepSeek Harness` or `… — DeepSeek Harness`), calls `ShowWindow(SW_RESTORE)` and `SetForegroundWindow`. The `dsh://open` protocol is a fallback only when no window exists: it did not focus an existing window on this setup. The bridge Host queues a 30-second single-use open request; the DSH Client half polls it every 700 ms and calls `ctx.uiWorkspace.openSession(sessionId)`, then acknowledges it. The `/client/*` endpoints carry no titles or prompts and use local CORS.
- Tested end-to-end: the installed DSH 0.3.0-rc.4 bridge returned real `/active` rows; clicking the live `探索语音唤起助手功能` bubble changed the DSH window title from `go-kid — DeepSeek Harness` to `探索语音唤起助手功能 — DeepSeek Harness` and foregrounded it. Headless tests cover bubble rendering, both click actions, hidden-when-empty, and `internal/dshclient` with `httptest`.
