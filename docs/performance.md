# Performance

Strip Pulse was selected from a two-mode prototype built on MyGo 1.0.0-beta.14: the same dashboard, same 1 s Go telemetry and same 3840×1101 full-screen window were implemented once with native UI and once with WebView2. Only the native build ships in this repository. This page keeps the evidence for that decision.

![Native UI](screenshots/strip-pulse.png)

*Native UI: one Go process, MyGo draws everything on Direct3D 11.*

![WebView2 variant](screenshots/webview2.png)

*Prototype WebView2 variant: same layout in local HTML/CSS/JS. Not shipped here.*

## Five-minute measured result

Environment: Windows 11 Pro, Ryzen 9 5900X (24 logical CPUs), 32 GB RAM, RTX 3080 10 GB; strip display 3840×1100 @ 60 Hz, 175% scaling. Both apps built with Go 1.27.3, MyGo v1.0.0-beta.14 and the same release flags: `go build -trimpath -tags mygo_noinspector -ldflags "-H=windowsgui -s -w -X github.com/egoist/mygo.production=1"`.

Each mode: launch on the strip display, wait for ready, 30 s warm-up, then 300 s (150 samples, one per 2 s). Only the application process tree is counted by psutil: CPU user+system time deltas divided by elapsed time, and summed working set / private bytes. The Python benchmark process is excluded.

| Per-application metric | Native UI | WebView2 | Web / Native |
|---|---:|---:|---:|
| CPU mean (percent of one logical core) | **0.948%** | **1.792%** | **1.89×** |
| CPU median (one core %) | 0.781% | 0.781% | 1.00× |
| CPU P95 | 2.344% | 4.687% | 2.00× |
| CPU P99 | 3.125% | 16.025% | 5.13× |
| CPU max | 3.125% | 20.312% | 6.50× |
| CPU mean (percent of all 24 logical cores) | 0.0395% | 0.0747% | 1.89× |
| CPU time over 300 s | 2.844 s | 5.375 s | 1.89× |
| Working set mean | **99.6 MiB** | **414.6 MiB** | **4.16×** |
| Working set median / max | 93.0 / 121.1 MiB | 414.0 / 451.4 MiB | — |
| Private bytes mean | **147.9 MiB** | **381.7 MiB** | **2.58×** |
| Private bytes P95 / max | 170.3 / 170.5 MiB | 482.3 / 496.6 MiB | — |
| Typical process count | 1 | 7–8 | — |

The WebView2 figure includes all of its msedgewebview2.exe descendants (renderer, GPU, utility etc.) in addition to the Go host. The native figure is the single StripPulseNative.exe process.

### Reading the numbers

- **The CPU difference is in the tail.** Both distributions have the same median (0.78% of a core). The WebView2 variant has more and bigger bursts: P95 is 2×, P99 is 5× and max is 20.3% vs 3.1%. Across five minutes it used 2.53 more CPU seconds.
- **Memory is the clear, steady difference.** WebView2 adds six or seven browser processes and about 315 MiB to the working set. The native build uses roughly a quarter of the memory (76% less).
- **Both are very light in absolute terms.** Native averages about 0.01 logical core and WebView2 0.018 core on a 24-thread machine.
- **Sharpening the view.** After 120 s, native CPU averaged 0.92% with 93.0 MiB working set and 140.9 MiB private; WebView2 averaged 1.76% with 417.9 MiB working set and 402.3 MiB private. These ratios (1.92× CPU, 4.49× working set, 2.86× private) agree with the full-window comparison. Native had a GC/allocator phase during the first two minutes; its warmup was only 30 s.
- **Measurement caveat:** working set is the sum of process RSS (shared pages are counted more than once), private is private commit bytes. They are different measures and must not be added together. The short-lived nvidia-smi child is usually missed by 2 s snapshots in both variants, so both CPU figures are a slight undercount. GPU utilisation is not part of this CPU/memory comparison.
- **Window-flash incident:** the first prototype run launched nvidia-smi without hiding its console window and produced console flashes every two seconds. That run was stopped and discarded. Both modes were rebuilt with SysProcAttr{HideWindow:true, CreationFlags:0x08000000}; a 6-second EnumWindows check confirmed only the app's own window was visible. All numbers here are from the fixed builds.

## Raw data

- [docs/benchmark/comparison.json](benchmark/comparison.json) — ratios, deltas, late-window summary.
- [docs/benchmark/final-native.json](benchmark/final-native.json) and [final-web.json](benchmark/final-web.json) — per-mode summaries.
- The matching .jsonl files next to them contain the 150 per-sample rows for each mode. Fields include process counts, CPU one-core and 24-core capacity percentages, working set, private bytes, per-process-name breakdown and collector overhead.
- Timestamps: native 2026-12-18 23:30:41–23:35:41 +08:00; WebView2 23:36:12–23:41:12 +08:00. Order was native then WebView2; one run per mode.

The prototype benchmark script and full narrative remain in the original exploration workspace outside this repository. The product repository is this native-only project.
