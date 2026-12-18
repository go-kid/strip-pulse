# Architecture

Strip Pulse is deliberately small: one executable, three internal seams, no runtime services.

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
~~~

## Packages

| Package | Responsibility |
|---|---|
| cmd/strip-pulse | CLI flags, lifecycle, the complete `ui.View` and its bound properties, Esc-to-quit, snapshot-to-signal loop. |
| internal/pulse | A 1 s telemetry sampler and one comparable Snapshot value. Contains Windows CPU/memory reads, nvidia-smi polling, calendar/world-clock derivation and 60-sample CPU/GPU history. No MyGo import, easy to test. |
| internal/stripui | Display listing/picking, borderless WindowOptions, log file setup, `Window.CapturePage` self-screenshot helper. |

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

- Esc is registered with `ui.Shortcut` and calls `mygo.App.Quit`; closing the window cancels the context and stops both tickers.
- `--exit-after` schedules `mygo.App.Quit` for smoke tests and screenshots.
- `--log PATH` redirects the standard logger to an append-mode file because the Windows GUI-subsystem build has no console.
- `--screenshot PATH` uses MyGo's own `Window.CapturePage()` after a delay. It is a self-screenshot, not a desktop screen grab.
- The full-screen window has no title bar; Esc is the normal interactive exit. A shortcut can also call `Stop-Process -Name strip-pulse`.
