# Strip Pulse DSH bridge

A small, loopback-only DSH bundle that lets [Strip Pulse](../../README.md) show the
DSH sessions that are currently running or finished within the last two minutes, plus an optional live voice-wake state for Strip Pulse's top-bar bubble and neon voiceprint.

The bundle has both halves:

- **Host** `index.js` injects DSH's `sessionController`, serves JSON on
  `127.0.0.1:47320`, and follows the Host's `api-session/status` events. It
  reports the Session list's authoritative `running` state and keeps a short
  process-local recent window (120 seconds by default, configurable with
  `recentSeconds`).
- **Client** `client.js` polls the bridge for an open-session request and calls
  `ctx.uiWorkspace.openSession(sessionId)`. It is loaded by the Web client
  bundle, so clicking a bubble in Strip Pulse can select the exact DSH Session.

## Token

The protected endpoints require the token in

```text
%USERPROFILE%\.dsh\strip-pulse-bridge.token        (or $DSH_HOME/strip-pulse-bridge.token)
```

Generate it before installing/enabling the bundle; at least 32 characters:

```powershell
New-Item -ItemType Directory -Force "$HOME\.dsh" | Out-Null
[System.IO.File]::WriteAllText("$HOME\.dsh\strip-pulse-bridge.token", [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32)))
```

Strip Pulse reads that same file by default. No token is committed to this
repository or written to logs.

## HTTP API

The listener is only `127.0.0.1:47320`. Protected endpoints use
`Authorization: Bearer <token>`.

| Endpoint | Auth | Purpose |
|---|---|---|
| `GET /health` | none | Liveness only: service name and version. |
| `GET /active` | Bearer | `{ok, version, generatedAt, recentSeconds, sessions:[{sessionId,title,state,lastActiveAt,updatedAt}], voiceWake}`. `state` is `running` or `recent`. Running sessions sort first. `voiceWake` is the same nullable snapshot as `/voice-wake`. |
| `GET /voice-wake` | Bearer | Tiny fast poll: `{ok, voiceWake: null | {state, level, awakeUntil, updatedAt}}`. No Session query is involved. |
| `POST /open` | Bearer | JSON `{"sessionId":"session-..."}`. Queues a 30-second single-use open request and returns 202. |
| `GET /client/open-request` | no (loopback, used by DSH's own client) | Current pending open request for the DSH Client half. |
| `POST /client/open-request/ack` | no | Text body with the request id; clears the pending request. |
| `POST /client/voice-wake` | no (loopback, used by DSH's own client) | JSON `{state: "idle"|"listening"|"awake", level: 0..1, awakeUntil?: epochMs}`; stores the latest state with 202. |

The small `/client/*` endpoints exist only to pass the session identity and
voice-wake visuals to the DSH renderer. They expose no titles or prompts. The
bridge does not read prompts, transcripts, goals or model data: only Session ids,
projection titles, running state, timestamps, and a state name plus normalized
microphone RMS from the optional voice-wake plugin. No audio bytes cross this
path.

## Voice wake state (bridge 0.2.0)

The optional [@go-kid/dsh-voice-wake](https://github.com/go-kid/dsh-voice-wake) Client posts
`{state, level, awakeUntil}` to `/client/voice-wake` at roughly 10 Hz while its
listener is active. Accepted states are `idle`, `listening` and `awake`; anything
else is a 400. `level` is clamped to [0,1] and the Host stamps `updatedAt` itself.
Only the newest value is kept in memory. It is returned by `/voice-wake` and as
`voiceWake` in `/active` until 3 seconds pass without an update (then it becomes
null, so a dead client cannot leave a stuck neon chart). `/client/voice-wake`
answers CORS preflights and echoes the request Origin like the existing
`/client/open-request` routes.

`listening` shows only Strip Pulse's small **语音唤醒 · 监听中** bubble. `awake`
shows the pink awake bubble and lets the native UI switch its 60-second load plot
to the neon voiceprint. The bridge does no drawing and never receives audio.

## How "active" is decided

The bridge uses the Session list row's authoritative `running` flag. A status
event records the moment a Session stops running, which keeps it as `recent`
for `recentSeconds` (default 120). It does not use the internal projection
cache files. The DSH Host note in `dsh-desktop-host` has a broader internal
"active tasks" notion that also counts queued messages and background jobs;
this bridge deliberately exposes Sessions, as agreed for the Strip Pulse
bubbles.

## Install

Install this directory as a DSH bundle from DSH's Plugins interface (Add plugin
→ local directory), or use the `plugin_manager` `install_bundle` action with
this directory as its target. The bundle is then recorded in the desktop
profile and applies to all its sessions. Enable it, confirm the bridge logs a
listener on `127.0.0.1:47320`, and run `GET /health`.

## Compatibility

Written against the installed DSH `0.3.0-rc.4`: `ctx.sessionController.list`
(`SessionSummary.running` / title projection), Host events
`api-session/status` and `api-session/removed`, and the Client service
`ctx.uiWorkspace.openSession(target)`.