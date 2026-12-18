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
- Fully local, read-only telemetry. No network access, accounts, telemetry upload or external resources.
- Escape quits. The window is borderless, fixed-size and has no taskbar entry.
- No console flashes: nvidia-smi child processes are started with CREATE_NO_WINDOW + HideWindow.

## Requirements

- Windows 10 or Windows 11 x64 (telemetry is Windows-specific in 0.1).
- Go **1.27.3 or newer** to build. With the default GOTOOLCHAIN=auto, an older installed Go can download it automatically.
- An NVIDIA GPU is optional: without nvidia-smi the GPU tile shows an unavailable state and the rest still works.
- No WebView2, Bun, Node, Python or C toolchain is needed at runtime.

## Build and run

~~~powershell
cd strip-pulse
.\scripts\build.ps1                    # builds bin\strip-pulse.exe and runs the tests
# or explicitly
go build -trimpath -tags mygo_noinspector -ldflags "-H=windowsgui -s -w -X main.version=0.1.0" -o bin\strip-pulse.exe ./cmd/strip-pulse

.\bin\strip-pulse.exe                  # auto-selects the strip display
~~~

Run it from a terminal or a shortcut. The built binary is a Windows GUI-subsystem executable, so no console window opens. An unversioned build reports 0.1.0-dev; pass -Version 0.1.0 to scripts\build.ps1 for a release build.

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
| <code>--exit-after 30s</code> | Quit after a duration; 0 (default) runs until Esc or window close. Handy for smoke checks. |

Example: list displays and pin the strip display explicitly:

~~~powershell
.\bin\strip-pulse.exe --list-displays
.\bin\strip-pulse.exe --display 1
~~~

Inside the dashboard, press **Esc** to quit.

## How it works

```
cmd/strip-pulse/         CLI flags, lifecycle, the whole MyGo ui.View (dashboard)
internal/pulse/          platform telemetry -> comparable immutable Snapshot, 1 s sampler
internal/stripui/        display picker, WindowOptions, log, self-capture
docs/                    architecture, performance evidence, benchmark raw data
```

- A single sampler goroutine refreshes a Snapshot every second. A UI goroutine reads it and posts Signal.Set through win.Update (the UI-thread safe path).
- Every changing text, bar width and chart point is a bound property/signal, so only the affected elements re-layout and repaint.
- GPU data is refreshed every 2 s through nvidia-smi with a hidden child window.
- Keyboard/exit: window close and Esc both stop the app cleanly.

More detail: [docs/architecture.md](docs/architecture.md).

## Development

~~~powershell
go test ./... -count=1
go vet ./...
gofmt -w .
~~~

Tests do not open a window: internal/pulse covers snapshot derivation and a live sampler; cmd/strip-pulse renders the full native view with ui.NewTester and checks text + binding reads.

CI is a Windows GitHub Actions job: gofmt, vet, test and a GUI-subsystem build ([.github/workflows/ci.yml](.github/workflows/ci.yml)).

## Status and roadmap

0.1 is an early public release focused on the 3840×1100 (DIP 2194×629 at 175%) 49-inch strip display used for the experiment; that is the layout the screenshot shows. The view already grows with the window, but automatic DIP scaling for arbitrary strip sizes is not implemented yet.

- Settings file (refresh interval, selected display, accent, clock/timezone settings, hide tiles).
- Tray icon, launch at login, installer/signing, auto-update through MyGo's desktop APIs.
- Cross-platform telemetry (macOS / Linux) and scaling for other ultrawide resolutions.
- Optional energy saving: pause or slow the chart when the display is asleep.

## License

Apache-2.0 © go-kid contributors.
