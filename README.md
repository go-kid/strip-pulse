# Strip Pulse

[中文](README.zh-CN.md) | English

**A low-footprint, always-on dashboard for a wide secondary display, written in Go with MyGo native UI.**

Strip Pulse turns a 49-inch-class strip display into a calm desk cockpit: local time and progress of the day on the left, live CPU / GPU / memory and a 60-second load chart in the centre, and the next hour, upcoming weekend / new year countdowns and four world clocks on the right.

![Strip Pulse on the strip display](docs/screenshots/strip-pulse.png)

The whole interface is drawn by MyGo on Direct3D 11. There is no HTML, no JavaScript, no WebView2 and no browser process: Strip Pulse is one Go process.

## Why native UI only?

A prototype implemented the same dashboard twice with MyGo (native UI and WebView2), then measured each build for five minutes on the target strip display. The native version won clearly for an always-on display:

| Per-application metric | Native UI | WebView2 | Web / Native |
|---|---:|---:|---:|
| Mean CPU, percent of one logical core | **0.95%** | **1.79%** | **1.89×** |
| Working set, mean | **99.6 MiB** | **414.6 MiB** | **4.16×** |
| Private bytes, mean | **147.9 MiB** | **381.7 MiB** | **2.58×** |
| Processes | 1 | 7–8 | — |

Both absolute CPU figures are tiny; the real costs of the WebView2 option are 315 MiB of resident browser processes and a much heavier CPU tail (P99 16.0% vs 3.1% of one core). See [docs/performance.md](docs/performance.md) for the method, full distribution and raw data in [docs/benchmark](docs/benchmark).

## Features

- Large local clock with seconds, date and greeting; progress through the day; day of year, ISO week and days to next year.
- CPU, GPU (NVIDIA util / temperature / power / VRAM via nvidia-smi) and memory heads-up tiles with live bars.
- CPU/GPU 60-second sparkline drawn directly by MyGo.
- Next-hour countdown and hourly progress; weekend and next-year countdowns.
- London, New York, San Francisco and Tokyo world clocks.
- Automatic placement on the largest non-primary display with aspect ratio >= 2.5. Manual display selection is available.
- Optional [DSH](https://github.com/deepseek-ai/deepseek-harness) integration: when the local DSH bridge reports running or recently finished sessions, clickable task bubbles appear in the top bar between the STRIP PULSE brand and the status pills.
- Optional **DSH voice-wake visuals**: while the voice-wake listener is armed a small status bubble sits at the top right; when the wake phrase is recognised the CPU/GPU load curve cross-fades to an animated neon voiceprint driven by the live microphone level, then returns to normal. Listening alone does not light the chart.
- Fully local, read-only telemetry. No network access, accounts, telemetry upload or external resources.
- Notification-area tray icon with a right-click menu: **设置** (Settings) and **退出** (Quit).
- Independent **Settings** window with a left section menu and a right settings pane. The first section is **通用** → **开机自启** (launch at Windows login), saved immediately through MyGo's native App.SetOpenAtLogin.
- **Always-bottom layer by default**: the dashboard sits below normal windows (just above the desktop) and does not activate on click, so dragging another app onto the strip display keeps that app in front. `--bottom=false` restores normal focus and Escape-to-quit. The window is borderless, fixed-size and has no taskbar entry. In Settings, Escape closes just that window.
- No console flashes: nvidia-smi child processes are started with CREATE_NO_WINDOW + HideWindow.

## Requirements

- Windows 10 or Windows 11 x64 (telemetry is Windows-specific in 0.4).
- Go **1.27.3 or newer** to build. With the default GOTOOLCHAIN=auto, an older installed Go can download it automatically.
- An NVIDIA GPU is optional: without nvidia-smi the GPU tile shows an unavailable state and the rest still works.
- No WebView2, Bun, Node, Python or C toolchain is needed at runtime.
- DSH Desktop is optional. The task bubbles require the companion bridge bundle below (written for DSH 0.3.0-rc.4) and its local token. Without it the dashboard runs exactly as before. The voice-wake visuals additionally need bridge 0.2.0+ and the optional [@go-kid/dsh-voice-wake](https://github.com/go-kid/dsh-voice-wake) plugin.

## Build and run

~~~powershell
cd strip-pulse
.\scripts\build.ps1                    # builds bin\strip-pulse.exe and runs the tests
# or explicitly
go build -trimpath -tags mygo_noinspector -ldflags "-H=windowsgui -s -w -X main.version=0.5.0" -o bin\strip-pulse.exe ./cmd/strip-pulse

.\bin\strip-pulse.exe                  # auto-selects the strip display
~~~

Run it from a terminal or a shortcut. The built binary is a Windows GUI-subsystem executable, so no console window opens. An unversioned build reports 0.5.0-dev; pass -Version 0.5.0 to scripts\build.ps1 for a release build.

> **Do not build this as a console executable for daily use.** A console build starts a terminal alongside the dashboard. For local development, go run ./cmd/strip-pulse is fine.

## CLI

| Flag | Description |
|---|---|
| <code>--display auto|N</code> | auto (default) picks the largest non-primary display with aspect >= 2.5; N is a zero-based index from --list-displays. |
| <code>--list-displays</code> | Print connected displays with index, MyGo ID, primary flag, DIP bounds, scale and label; then exit. |
| <code>--version</code> | Print version and exit. |
| <code>--log PATH</code> | Append application diagnostics to a file. Useful for a GUI-subsystem binary. |
| <code>--screenshot PATH</code> | Ask MyGo's Window.CapturePage to save a PNG self-screenshot of the window. |
| <code>--screenshot-delay 3s</code> | Delay before the screenshot (default 3s). |
| <code>--exit-after 30s</code> | Quit after a duration; 0 (default) runs until the tray's 退出/window close, or Esc with --bottom=false. Handy for smoke checks. |
| <code>--bottom</code> | **Default true**: keep the dashboard below other windows and non-activating so clicks do not raise it; quit from the tray. Use <code>--bottom=false</code> for a normal focusable window where Esc quits. |
| <code>--open-settings</code> | Open the Settings window after startup (handy for automation and screenshots). |
| <code>--dsh-bridge-url URL</code> | DSH bridge base URL (default http://127.0.0.1:47320). An empty value disables DSH bubbles. |
| <code>--dsh-token-file PATH</code> | Bearer-token file. Default: $DSH_HOME/strip-pulse-bridge.token, else ~/.dsh/strip-pulse-bridge.token. |

Example: list displays and pin the strip display explicitly:

~~~powershell
.\bin\strip-pulse.exe --list-displays
.\bin\strip-pulse.exe --display 1
~~~

The tray menu's **设置** opens the Settings window; **退出** quits from anywhere. In the default always-bottom mode the dashboard cannot take keyboard focus, so use the tray to quit. With `--bottom=false` the window is focusable and **Esc** quits the dashboard.

## Always-bottom layer

The dashboard behaves like a desktop layer by default. It sits immediately above Program Manager in the visible top-level z-order — below ordinary windows — and a click on it still delivers pointer input (for example a DSH bubble click) without activating the window or raising it above other apps. Moving another app onto the strip display therefore leaves that app in front.

This is not a MyGo z-index property. MyGo exposes `AlwaysOnTop` / `SetAlwaysOnTop` and `DisableFocus`, but no bottom/level option. Strip Pulse uses two Win32 behaviours after `OnShow`:

- `DisableFocus: true` creates a `WS_EX_NOACTIVATE` window and MyGo returns `MA_NOACTIVATE` for pointer activation. The window never becomes active or takes keyboard focus.
- `SetWindowPos(win.NativeHandle(), HWND_BOTTOM, …, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)` puts it at the bottom of the normal z-order.

This was verified on Windows by real pointer clicks: the window kept its z-order position while the clicked DSH bubble still brought DSH forward and selected the matching conversation. Because the dashboard has no keyboard focus in this mode, quit with the tray **退出**; Settings remains a normal focusable window. Use `--bottom=false` for the previous focusable behaviour. See [docs/always-bottom.md](docs/always-bottom.md).

## Tray and settings

Strip Pulse adds a monochrome pulse-display icon to the notification area. Right-click it to open the menu:

- **设置** opens a separate, resizable window centered on the primary display. The left menu selects a section; the right pane shows the section's settings. The first section is **通用** (General) with **开机自启** (launch at login), stored for the current user by MyGo's native login-item API. Opening Settings again focuses the existing window instead of creating a duplicate.
- **退出** quits the app from the tray.

![Settings window — 通用 / 开机自启](docs/screenshots/settings.png)

Settings changes apply immediately: no Apply button or restart is needed. Esc in the settings window closes it.

## DSH integration

When the optional companion bundle is installed, Strip Pulse shows DSH sessions that are running or have just finished. Their labels appear as clickable bubbles in the empty top-bar space between the brand and the status pills:

![DSH session bubbles in the Strip Pulse top bar](docs/screenshots/dsh-bubbles.png)

- Running sessions have a lime dot and are listed first.
- Finished sessions stay visible for two minutes with a teal dot (`recentSeconds`).
- At most three task bubbles are shown; `+N` indicates more.
- Clicking a bubble asks DSH to select that conversation and brings the DSH window to the foreground. `+N` only brings DSH forward.
- With no running or recent sessions the whole group disappears. The poller never blocks the dashboard and the app remains fully usable if the bridge is unavailable.

The bridge is [integrations/dsh-strip-pulse-bridge](integrations/dsh-strip-pulse-bridge/README.md): a loopback-only DSH bundle with a Host half and a small Client half. Install it from DSH **Plugins → Add plugin** by local directory, then create the shared token file at `%USERPROFILE%\.dsh\strip-pulse-bridge.token` (or `$DSH_HOME/strip-pulse-bridge.token`). Full endpoints, data contract and installation steps are in [docs/dsh-integration.md](docs/dsh-integration.md).

The bridge uses DSH 0.3's typed Session list and `ctx.uiWorkspace.openSession`; check it after a DSH upgrade. Without the bridge or token, Strip Pulse logs that DSH bubbles are disabled and continues normally.

### Voice wake visuals (0.5)

With the optional [@go-kid/dsh-voice-wake](https://github.com/go-kid/dsh-voice-wake) plugin installed, the same bridge relays a tiny live voice-wake state (`idle`, `listening`, `awake` and a normalized microphone level). A small bubble appears beside the right-hand pills only while listening: **语音唤醒 · 监听中**; once the wake phrase is recognised it changes to **语音唤醒 · 已唤醒**. In that awake state the 60-second CPU/GPU plot cross-fades to a neon cyan/violet voiceprint and back to the normal load curve after the command is sent or the wait window closes. Merely listening never lights the chart.

![Strip Pulse with the voice-wake listening bubble](docs/screenshots/voice-wake-listening.png)
![Strip Pulse neon voiceprint after the wake word](docs/screenshots/voice-wake-awake.png)

The waveform amplitude follows the normalized microphone RMS reported by the voice plugin (up to 10 Hz); no audio is sent by this bridge, only a state string and level. The state expires after 3 seconds without an update, so closing DSH or stopping the plugin restores the ordinary load curve automatically. See [docs/dsh-integration.md](docs/dsh-integration.md).

## How it works

```
cmd/strip-pulse/         CLI flags, lifecycle, tray icon/menu, settings window, dashboard ui.View, DSH bubbles
cmd/strip-pulse/assets/  64×64 monochrome template tray icon PNG
internal/pulse/          platform telemetry -> comparable immutable Snapshot, 1 s sampler
internal/dshclient/      authenticated client for the DSH loopback bridge (/active, /open, /voice-wake)
integrations/dsh-strip-pulse-bridge/  DSH Host + Client bundle (the bridge itself)
internal/stripui/        display picker, WindowOptions, log, self-capture
docs/                    architecture, performance evidence, benchmark raw data
```

- A single sampler goroutine refreshes a Snapshot every second. A UI goroutine reads it and posts Signal.Set through win.Update (the UI-thread safe path).
- Every changing text, bar width and chart point is a bound property/signal, so only the affected elements re-layout and repaint.
- GPU data is refreshed every 2 s through nvidia-smi with a hidden child window.
- A second goroutine polls the DSH bridge once per second. The comparable bubble snapshot contains only Session id, title and state; the bridge sorts running sessions first. Bubble clicks queue an open-session request before focusing DSH.
- A lightweight 150 ms poller reads `/voice-wake`. Its state feeds the top-right bubble and the MyGo frame-driven `wakeui.go` draw loop: only `awake` starts the neon cross-fade; the regular chart is restored after the breath ends. No audio is stored.
- Keyboard/exit: the default bottom-most dashboard is non-activating, so the tray's **退出** quits (Esc in Settings closes Settings). With `--bottom=false`, Esc in the dashboard also quits. After show, a Win32 HWND_BOTTOM call places the dashboard below normal windows.

More detail: [docs/architecture.md](docs/architecture.md).

## Development

~~~powershell
go test ./... -count=1
go vet ./...
gofmt -w .
~~~

Tests do not open a window: internal/pulse covers snapshot derivation and a live sampler; internal/dshclient covers authenticated /active, /open and /voice-wake reads against httptest; cmd/strip-pulse renders the views with ui.NewTester, checks the tray menu/icon, DSH bubbles/click actions and the listening/awake/neon chart states, and exercises the autostart checkbox success/failure paths with a stubbed login-item API.

The bridge has its own Node tests (Node 20+): `cd integrations/dsh-strip-pulse-bridge; npm test` checks voice-state ingest, CORS, auth, the /active snapshot, invalid input and the 3-second TTL.

CI is a Windows GitHub Actions job: gofmt, vet, test and a GUI-subsystem build ([.github/workflows/ci.yml](.github/workflows/ci.yml)).

## Status and roadmap

0.5 adds the optional DSH voice-wake visuals: the top-right listening bubble and a wake-only neon voiceprint driven by live microphone level. It builds on 0.4's always-bottom, non-activating desktop layer, 0.3's live DSH bubbles and click-to-open, 0.2's tray/settings/launch-at-login and the 0.1 dashboard. It is still an early public release focused on the 3840×1100 (DIP 2194×629 at 175%) 49-inch strip display used for the experiment; that is the layout the screenshot shows. The view already grows with the window, but automatic DIP scaling for arbitrary strip sizes is not implemented yet.

- More settings (refresh interval, selected display, accent, clock/timezone settings, hide tiles, DSH bubble limits), installer/signing, auto-update through MyGo's desktop APIs.
- Revalidate the local DSH bridge contract after DSH upgrades (built for 0.3.0-rc.4).
- Cross-platform telemetry (macOS / Linux) and scaling for other ultrawide resolutions.
- Optional energy saving: pause or slow the chart when the display is asleep.

## License

Apache-2.0 © go-kid contributors.