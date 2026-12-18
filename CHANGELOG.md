# Changelog

## 0.2.0 — 2026-12-19

- Add a notification-area tray icon (64×64 monochrome template PNG) and its menu: **设置** and **退出**.
- Add an independent Settings window with left section navigation and right settings pane. The first section is **通用** with a **开机自启** checkbox, backed by MyGo `App.OpenAtLogin` / `App.SetOpenAtLogin` for the current user.
- Opening Settings again focuses the existing window; Esc in Settings closes only that window.
- Add `--open-settings` for automation and screenshot tests.
- Add tests for the tray menu, template icon, and autostart checkbox success/failure (with a stubbed login-item API).


## 0.1.0 — 2026-12-18

- Initial public project under go-kid.
- Native MyGo (v1.0.0-beta.14) dashboard for a wide secondary display: clock, day progress, CPU/GPU/memory, 60-second sparkline, next-hour/weekend/year countdowns, world clocks.
- Automatic non-primary wide-display selection (aspect ratio >= 2.5), plus `--display`, `--list-displays`, `--version`, `--log`, `--screenshot`, `--exit-after`.
- Esc quits the full-screen window; one Go process and no browser runtime.
- Hidden `nvidia-smi` child processes on Windows; no console flashes.
- Shared Linux/macOS support is not implemented yet; telemetry currently targets Windows 10/11.
