# DSH integration

Since 0.3, Strip Pulse can show DSH conversations that are running or have just finished. The titles appear as task bubbles in the dashboard header and clicking one asks DSH to select that conversation.

![DSH session bubbles in the Strip Pulse top bar](screenshots/dsh-bubbles.png)

The screenshot is a live self-capture: the DSH instance had four running/recent Sessions; the first three are shown and `+1` is the overflow bubble.

## Why a local bridge bundle?

DSH Desktop 0.3.0-rc.4 does have a typed Session API: `SessionSummary.running` is the authoritative running flag, `session/list` returns rows with title projections, and `api-session/status` events publish running transitions. Its HTTP/Fetch routes, however, are guarded by the Desktop's private in-memory credential (unauthenticated requests to `http://127.0.0.1:4002/api/session/list` return 401). A separate Go process cannot use that API directly.

The official extension route is a DSH Host plugin. The bridge bundle in
[integrations/dsh-strip-pulse-bridge](../integrations/dsh-strip-pulse-bridge/README.md) injects `sessionController`, exposes only loopback JSON, and mirrors DSH's own running flag. No DSH core files or profiles were edited by hand: the bundle was installed through the DSH plugin manager and is also usable from DSH **Plugins → Add plugin**.

## Data contract

The bridge listens on `127.0.0.1:47320` and validates the local Bearer token for the data and command endpoints.

```http
GET  /health                 -> {ok, service, version}
GET  /active                 -> {ok, version, generatedAt, recentSeconds, sessions:[...], voiceWake}
GET  /voice-wake             -> {ok, voiceWake: null | {state, level, awakeUntil, updatedAt}}
POST /client/voice-wake      -> {state: "idle"|"listening"|"awake", level, awakeUntil}  (202; from DSH Client, CORS)
POST /open                   -> {"sessionId":"session-..."}  (202, queues open request)
GET  /client/open-request    -> {ok, request: null | {id, sessionId, createdAt}}
POST /client/open-request/ack -> text request id (clears the pending request)
```

Each `sessions` item has `sessionId`, `title`, `state` (`running` or `recent`), `lastActiveAt` and `updatedAt`. Titles come from the Session list's title projection and fall back to `未命名会话` when a Session has no title yet. No prompts, transcript text, goal text or model output are read by the bridge. Only the Session title, id, running flag and timestamps leave the Host.

`voiceWake` is optional. The DSH voice-wake plugin (v0.2.0+) posts a tiny state and normalized microphone RMS to `/client/voice-wake` at up to 10 Hz; the Host keeps only the latest value with `updatedAt` and expires it after 3 seconds. It never carries audio or transcripts. `/voice-wake` is the lightweight, Bearer-protected poll endpoint used by Strip Pulse's 150 ms wake poller. The same snapshot also appears in `/active`. Invalid states are rejected with 400; requests without CORS are unaffected.

State is decided as follows:

- A Session is `running` when its `session/list` row has `running: true`. Running Sessions sort first.
- The bridge listens to `api-session/status` transitions and remembers the completion time when a Session stops running. A stopped Session remains `recent` for `recentSeconds` (config value; currently 120 seconds).
- A `SessionSummary` that was never seen running is not inserted, so old idle history does not become a bubble when DSH starts.
- The recent map is process-local. Restarting DSH clears completion timestamps; a Session that is currently running still becomes a bubble immediately from the list.

The implemented window is intentionally scoped to Sessions (the agreed meaning of "活跃任务"), not queued inbox messages, background jobs, todo items or Automation reminders.

## Host and Client halves

The bundle manifest contains `dsh.bundle.patch` and a `dsh.client` entry.

- **Host** `index.js` injects `sessionController`, reads `ctx.sessionController.list({}, AbortSignal.timeout(3000))`, subscribes to `api-session/status` / `api-session/removed`, and owns the HTTP server, pending open request and the 3-second voice-wake state TTL. It compares the Bearer token with `crypto.timingSafeEqual`. It uses `ctx.effect` so the listener closes cleanly when the plugin unloads.
- **Client** `client.js` is loaded in the DSH Web renderer. Every 700 ms it polls `GET /client/open-request`. When a request appears it calls `ctx.uiWorkspace.openSession(sessionId)` (the same navigation API the DSH sidebar uses), then acknowledges the request id. The `/client/*` endpoints use CORS only for this small pending-request exchange and expose no titles or prompts.
- The token file is `%USERPROFILE%\.dsh\strip-pulse-bridge.token` (or `$DSH_HOME/strip-pulse-bridge.token`). It must contain at least 32 characters; it is generated locally and is never stored in this repository or logged.

## Strip Pulse half

`internal/dshclient` is a small standard-library HTTP client. The app creates it at startup with:

```powershell
.\bin\strip-pulse.exe --dsh-bridge-url http://127.0.0.1:47320 --dsh-token-file C:\Users\me\.dsh\strip-pulse-bridge.token
```

The defaults already use that URL and the `DSH_HOME` / home path. An empty `--dsh-bridge-url` disables DSH bubbles. If the token file is missing or the bridge is unreachable, the dashboard logs the reason and continues normally.

A goroutine polls `GET /active` once per second. The display snapshot is comparable (Session id, title, state; at most three Sessions plus an overflow count), so `ui.NewSignalFunc` can skip equal updates and `ui.For` keeps row identity stable. Three consecutive failures clear the bubbles; the next success restores them. The timer is stopped by the same context that ends the sampler when the dashboard closes.

A separate 150 ms poller reads `GET /voice-wake` and feeds `ui.Signal[dshclient.VoiceWake]`. The listening/awake state renders the small top-right bubble; only `awake` starts the MyGo frame-driven neon voiceprint in `cmd/strip-pulse/wakeui.go`, fading the normal CPU/GPU curves out and back in. Three failures clear the state, and the bridge's 3-second TTL protects against a dead DSH client.

In the header a `ui.Show` branch is empty unless there is a Session, so there is no empty container when DSH is idle. Running bubbles use a lime dot; `recent` bubbles use a teal dot. Bubbles are keyboard-accessible MyGo `ui.Button`s with the full title as their label and tooltip. Titles longer than 24 runes are visually shortened while the full title remains accessible.

### Click path

1. A bubble's `OnClick` calls `POST /open` with its `sessionId`. The Host stores a single pending request for 30 seconds.
2. Strip Pulse then enumerates top-level Windows windows for the visible Chromium widget titled `DeepSeek Harness` or `… — DeepSeek Harness`, calls `ShowWindow(SW_RESTORE)` and `SetForegroundWindow`. The `dsh://open` protocol is only the fallback when no window exists: on this machine it did not bring an existing DSH window to the foreground.
3. The DSH Client half polls `/client/open-request`, calls `ctx.uiWorkspace.openSession(sessionId)`, and acknowledges the request. DSH switches to that conversation.
4. The overflow `+N` bubble only brings DSH forward. A second click replaces the previous pending request.

Selection navigation was verified on this machine: clicking the live `探索语音唤起助手功能` bubble changed the DSH window title from `go-kid — DeepSeek Harness` to `探索语音唤起助手功能 — DeepSeek Harness` and made that window foreground. The original `go-kid` selection was then restored. The Bubble click/overflow behavior is also covered by headless `ui.Tester` tests; the Go client's authenticated `/active` and `/voice-wake` reads and `/open` request are covered with `httptest` servers.

### Voice wake visuals (bridge 0.2.0)

![Voice-wake listening bubble](screenshots/voice-wake-listening.png)
![Neon voiceprint when awake](screenshots/voice-wake-awake.png)

The optional [@go-kid/dsh-voice-wake](https://github.com/go-kid/dsh-voice-wake) client publishes `{state, level, awakeUntil}` to the bridge. `state: listening` creates only the top-right **语音唤醒 · 监听中** bubble. `state: awake` turns the bubble pink (**语音唤醒 · 已唤醒**), changes the chart heading to **声纹脉冲 / AI VOICE WAKE · LIVE**, and cross-fades the 60-second CPU/GPU plot into a neon cyan/violet voiceprint whose amplitude follows `level` (normalized RMS). It fades back to the load chart when the plugin reports listening again. No audio bytes, transcript, command text or session text cross this path.

## Install and upgrade

1. Build or check out this repository.
2. Install `integrations/dsh-strip-pulse-bridge` from DSH's plugin list by local directory, or with the DSH `plugin_manager` `install_bundle` action and that directory as target.
3. Create the token file before enabling (see the bundle README for the PowerShell one-liner).
4. Enable the bundle. Verify `http://127.0.0.1:47320/health` returns 200 and `/active` with the Bearer token returns `{ok:true,...}`.
5. Start Strip Pulse. The log should include `DSH bridge connected; N session(s) shown`.
6. For the voice-wake visuals also install/enable `@go-kid/dsh-voice-wake` 0.2.0+ and use bridge 0.2.0+; the visual is optional and no state remains if that plugin is absent.
7. If DSH is upgraded, recheck the contract against `SessionSummary.running`, `sessionController.list`, `api-session/status` and `ctx.uiWorkspace.openSession`. The bridge is built for `0.3.0-rc.4`. If a future version changes these, the optional Strip Pulse client reports the bridge unavailable and the rest of the dashboard still works.