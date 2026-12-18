# Strip Pulse

[English](README.md) | 中文

**用 Go 和 MyGo 原生 UI 写的低占用长条副屏常亮仪表盘。**

Strip Pulse 把一块 49 英寸级的长条副屏变成安静的桌面驾驶舱：左边是本地时间与今天进度，中间是 CPU / GPU / 内存和 60 秒负载曲线，右边是下一个整点、周末 / 新年倒计时和伦敦、纽约、旧金山、东京四个世界时钟。

![Strip Pulse 实机自截屏](docs/screenshots/strip-pulse.png)

界面全部由 MyGo 在 Direct3D 11 上自绘：**一个 Go 进程，没有 HTML、JavaScript、WebView2 或浏览器进程。**

## 为什么只保留 Native UI？

原型用 MyGo 的 Native UI 与 WebView2 各实现了同一套版式，并在目标长条屏上各测了五分钟。对常亮副屏，Native 版明显更合适：

| 只统计应用进程树 | Native UI | WebView2 | Web / Native |
|---|---:|---:|---:|
| 平均 CPU（占一个逻辑核） | **0.95%** | **1.79%** | **1.89×** |
| 平均工作集 | **99.6 MiB** | **414.6 MiB** | **4.16×** |
| 平均私有提交 | **147.9 MiB** | **381.7 MiB** | **2.58×** |
| 进程数 | 1 | 7–8 | — |

两者绝对 CPU 都很低；WebView2 的真正代价是 315 MiB 的常驻浏览器内存和明显更重的 CPU 尖峰（P99 为单核 16.0% 对 3.1%）。方法、完整分布和原始数据见 [docs/performance.md](docs/performance.md) 与 [docs/benchmark](docs/benchmark)。

## 功能

- 大号本地时钟与秒数、日期、问候语；今天已过百分比；年内日序、ISO 周数、距下一年天数。
- CPU、GPU（nvidia-smi：利用率 / 温度 / 功耗 / 显存）与内存的数字、详情和实时进度条。
- 完全由 MyGo 直接绘制的 CPU / GPU 60 秒折线。
- 下一个整点倒计时与本小时进度；周末与新年倒计时。
- 伦敦、纽约、旧金山、东京世界时钟。
- 自动放到最大的非主屏且宽高比 ≥ 2.5 的显示器上；支持手动选择显示器。
- 只读本机数据；无网络访问、无账户、无遥测上传、无外部资源。
- 按 Esc 退出；无边框、固定大小、不占任务栏。
- 不闪控制台窗口：nvidia-smi 子进程用 CREATE_NO_WINDOW + HideWindow 启动。

## 要求

- Windows 10 / 11 x64（0.1 的遥测代码目前针对 Windows）。
- 构建需要 Go **1.27.3 或更新**。默认 GOTOOLCHAIN=auto 时，旧 Go 会自动下载。
- NVIDIA GPU 可选：没有 nvidia-smi 时 GPU 卡片显示不可用，其它功能照常。
- 运行时不需要 WebView2、Bun、Node、Python、C 工具链。

## 构建与运行

~~~powershell
cd strip-pulse
.\scripts\build.ps1                    # 生成 bin\strip-pulse.exe 并跑测试
# 或者显式构建
go build -trimpath -tags mygo_noinspector -ldflags "-H=windowsgui -s -w -X main.version=0.1.0" -o bin\strip-pulse.exe ./cmd/strip-pulse

.\bin\strip-pulse.exe                  # 自动选择长条副屏
~~~

构建产物是 Windows GUI 子系统程序，不会附带 console。未设置版本的构建显示 0.1.0-dev；发布版用 scripts\build.ps1 -Version 0.1.0。

> **日常使用不要把本项目构建成 console 程序**，否则界面旁边会多一个终端窗口。本地开发用 go run ./cmd/strip-pulse 即可。

## 命令行

| 参数 | 作用 |
|---|---|
| <code>--display auto|N</code> | auto（默认）自动选最大的非主屏、宽高比 ≥ 2.5 的显示器；N 为 --list-displays 的零基索引。 |
| <code>--list-displays</code> | 打印显示器索引、MyGo ID、是否主屏、DIP 边界、缩放和标签后退出。 |
| <code>--version</code> | 打印版本后退出。 |
| <code>--log PATH</code> | 诊断日志追加到文件（GUI 子系统程序用）。 |
| <code>--screenshot PATH</code> | 用 MyGo 自己的 Window.CapturePage 保存窗口 PNG 自截屏。 |
| <code>--screenshot-delay 3s</code> | 截屏前等待时长（默认 3s）。 |
| <code>--exit-after 30s</code> | 运行这么久后退出；0（默认）一直运行到 Esc 或关闭窗口。适合快速冒烟检查。 |

例如先查看显示器，再明确指定：

~~~powershell
.\bin\strip-pulse.exe --list-displays
.\bin\strip-pulse.exe --display 1
~~~

在窗口里按 **Esc** 退出。

## 工作方式

~~~text
cmd/strip-pulse/         CLI 参数、生命周期、完整的 MyGo ui.View（界面）
internal/pulse/          平台遥测 -> 可比较的不可变 Snapshot，1 秒采样器
internal/stripui/        显示器选择、WindowOptions、日志、自截屏
docs/                    架构、性能证据、基准原始数据
~~~

- 一个采样 goroutine 每秒刷新 Snapshot；UI goroutine 读取它，并通过 win.Update 在 UI 线程调用 Signal.Set。
- 所有变化文字、进度条宽度和折线都是信号/绑定属性，只触发受影响元素的重排和重绘。
- GPU 数据每 2 秒通过 nvidia-smi 刷新一次，子进程窗口隐藏。
- 关闭窗口和 Esc 都走同一条退出清理。

更多见 [docs/architecture.md](docs/architecture.md)。

## 开发

~~~powershell
go test ./... -count=1
go vet ./...
gofmt -w .
~~~

测试不开真实窗口：internal/pulse 测试派生字段与实时采样；cmd/strip-pulse 用 ui.NewTester 完整渲染原生视图并检查文字和绑定读取。

CI 是 Windows GitHub Actions：gofmt、vet、test 和 GUI 子系统构建（[.github/workflows/ci.yml](.github/workflows/ci.yml)）。

## 状态与路线图

0.1 是早期公开版本，专注实验用的 3840×1100（175% 缩放，DIP 2194×629）49 英寸长条屏；截图展示的是这个布局。视图会随窗口拉伸，但针对任意长条屏的自动 DIP 缩放尚未实现。

- 配置文件（刷新间隔、指定显示器、强调色、时钟/时区、隐藏卡片）。
- 托盘图标、登录时启动、安装包/签名、接入 MyGo 的自动更新。
- macOS / Linux 遥测，以及更多超宽分辨率的布局缩放。
- 显示器休眠时暂停或降低刷新以进一步省电。

## 许可证

Apache-2.0 © go-kid contributors。
