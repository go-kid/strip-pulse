# Changelog

## 0.1.0 — 2026-12-18

- Initial public project under go-kid.
- Native MyGo (v1.0.0-beta.14) dashboard for a wide secondary display: clock, day progress, CPU/GPU/memory, 60-second sparkline, next-hour/weekend/year countdowns, world clocks.
- Automatic non-primary wide-display selection (aspect ratio >= 2.5), plus `--display`, `--list-displays`, `--version`, `--log`, `--screenshot`, `--exit-after`.
- Esc quits the full-screen window; one Go process and no browser runtime.
- Hidden `nvidia-smi` child processes on Windows; no console flashes.
- Shared Linux/macOS support is not implemented yet; telemetry currently targets Windows 10/11.
