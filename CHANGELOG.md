# Changelog

## 0.5.0 — 2026-12-21

- Add optional DSH voice-wake visual sync through the Strip Pulse bridge: a small top-right listening bubble, an awake bubble, and a neon voiceprint that replaces the 60-second CPU/GPU curves only after the wake phrase is recognised.
- The voiceprint is drawn in MyGo native UI with layered glow strokes and follows the real normalized microphone RMS; it cross-fades in on awake and fades back to the normal chart after sending/waiting, respecting Reduce Motion.
- Extend the bridge to 0.2.0 with POST /client/voice-wake, Bearer-protected GET /voice-wake, a voiceWake field in /active, CORS, validation and a 3-second stale-state TTL.
- Add a 150 ms wake-state poller, /voice-wake client tests, bridge Node tests (ingest, auth, CORS, invalid input, TTL), and wake UI tests with screenshots.


# Changelog

## 0.4.0 — 2026-12-19

- Make the dashboard an always-bottom, non-activating desktop layer by default: `DisableFocus` (WS_EX_NOACTIVATE) plus Win32 `SetWindowPos(HWND_BOTTOM)` on show.
- Add `--bottom` (default true); `--bottom=false` restores the focusable dashboard and Esc-to-quit behaviour.
- Real pointer-click verification: the dashboard stayed below normal windows, bubble clicks still reached DSH, and DSH was foregrounded and switched to the requested Session.
- Add `docs/always-bottom.md` documents MyGo's z-order capability and the Win32 combination; bump to 0.4.0-dev.
- Keep 0.3's DSH Session bubbles/click-to-open, 0.2's tray/settings/launch-at-login and the 0.1 dashboard.


## 0.3.0 — 2026-12-19

- Add the optional DSH Strip Pulse bridge bundle (Host + Client) with a token-protected loopback API, and install it into the desktop profile.
- Poll DSH running Sessions once per second and render up to three top-bar bubbles, with recent completions retained for 120 seconds and an overflow `+N` bubble.
- Clicking a bubble selects the corresponding DSH conversation via the bridge Client and foregrounds DSH; `+N` only foregrounds it.
- Add `--dsh-bridge-url` and `--dsh-token-file`; missing bridge/token disables only the bubbles.
- Add `internal/dshclient`, bubble tests, bridge documentation and a live screenshot; keep the tray/settings/autostart features from 0.2.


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