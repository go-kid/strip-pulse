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
- 可选 [DSH](https://github.com/deepseek-ai/deepseek-harness) 接入：本机 DSH bridge 报告正在运行或刚完成的会话时，顶部栏在 STRIP PULSE 品牌与状态胶囊之间显示可点击的任务气泡。
- 可选 **DSH 语音唤醒联动**：监听开启时右上角多一个状态小气泡；命中唤醒词后，CPU/GPU 负载曲线渐变切换为由实时麦克风音量驱动的霓虹声纹，等待指令/发送结束后恢复。只是监听时曲线不变。
- 只读本机数据；无网络访问、无账户、无遥测上传、无外部资源。
- 通知区域（系统托盘）有一个脉冲屏小图标，右键菜单包含 **设置** 与 **退出**。
- **独立设置窗口**：左侧是分区菜单，右侧是设置项；首个分区为 **通用** → **开机自启**，通过 MyGo 原生 App.SetOpenAtLogin 立即保存当前用户的登录启动项。
- **默认始终在最下层**：仪表盘位于普通窗口之下、桌面之上，点击不会激活或抬升窗口；把其他应用拖到长条屏后，该应用保持在前景。`--bottom=false` 可恢复普通焦点和 Esc 退出。仪表盘无边框、固定大小、不占任务栏；在设置窗口按 Esc 只关闭设置窗口。
- 不闪控制台窗口：nvidia-smi 子进程用 CREATE_NO_WINDOW + HideWindow 启动。

## 要求

- Windows 10 / 11 x64（0.4 的遥测代码目前针对 Windows）。
- 构建需要 Go **1.27.3 或更新**。默认 GOTOOLCHAIN=auto 时，旧 Go 会自动下载。
- NVIDIA GPU 可选：没有 nvidia-smi 时 GPU 卡片显示不可用，其它功能照常。
- 运行时不需要 WebView2、Bun、Node、Python、C 工具链。
- DSH Desktop 是可选依赖。气泡需要下面的配套 bridge bundle（针对 DSH 0.3.0-rc.4 编写）和本地 token；没有它，仪表盘照常运行。语音唤醒联动还需要 bridge 0.2.0+ 与可选的 [@go-kid/dsh-voice-wake](https://github.com/go-kid/dsh-voice-wake) 插件。

## 构建与运行

~~~powershell
cd strip-pulse
.\scripts\build.ps1                    # 生成 bin\strip-pulse.exe 并跑测试
# 或者显式构建
go build -trimpath -tags mygo_noinspector -ldflags "-H=windowsgui -s -w -X main.version=0.5.0" -o bin\strip-pulse.exe ./cmd/strip-pulse

.\bin\strip-pulse.exe                  # 自动选择长条副屏
~~~

构建产物是 Windows GUI 子系统程序，不会附带 console。未设置版本的构建显示 0.5.0-dev；发布版用 scripts\build.ps1 -Version 0.5.0。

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
| <code>--exit-after 30s</code> | 运行这么久后退出；0（默认）一直运行到托盘「退出」/关闭窗口，或使用 --bottom=false 时的 Esc。适合快速冒烟检查。 |
| <code>--bottom</code> | **默认 true**：让仪表盘位于其他窗口之下、点击不激活不变前；用托盘退出。传 <code>--bottom=false</code> 可恢复普通可聚焦窗口，此时 Esc 退出。 |
| <code>--open-settings</code> | 启动后直接打开设置窗口（方便自动化、截图）。 |
| <code>--dsh-bridge-url URL</code> | DSH bridge 地址（默认 http://127.0.0.1:47320）；空值禁用 DSH 气泡。 |
| <code>--dsh-token-file PATH</code> | Bearer token 文件。默认 $DSH_HOME/strip-pulse-bridge.token，否则 ~/.dsh/strip-pulse-bridge.token。 |

例如先查看显示器，再明确指定：

~~~powershell
.\bin\strip-pulse.exe --list-displays
.\bin\strip-pulse.exe --display 1
~~~

托盘菜单的 **设置** 打开设置窗口，**退出** 从任何地方结束程序。默认置底模式不会取得键盘焦点，所以用托盘退出。使用 `--bottom=false` 后窗口恢复可聚焦，**Esc** 可以退出仪表盘。

## 始终在最下层

默认情况下仪表盘像桌面的一层：它位于可见顶层窗口 z-order 中 Program Manager 的正上方 —— 在所有普通窗口之下 —— 点击它仍会收到指针输入（例如点击 DSH 气泡），但不会激活窗口或把它抬到其他应用之上。于是把另一个应用拖到长条屏后，该应用保持在前面。

这不是 MyGo 的 z-index 属性。MyGo 只提供 `AlwaysOnTop` / `SetAlwaysOnTop` 和 `DisableFocus`，没有 bottom/level 选项。Strip Pulse 在 `OnShow` 后用了两层 Win32 行为：

- `DisableFocus: true` 创建 `WS_EX_NOACTIVATE` 窗口，并在指针激活时返回 `MA_NOACTIVATE`；窗口不会激活，也不会取得键盘焦点。
- `SetWindowPos(win.NativeHandle(), HWND_BOTTOM, …, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)` 把它放到普通窗口 z-order 的最底部。

已在 Windows 上用真实指针点击验证：窗口的 z-order 位置保持不变，被点击的 DSH 气泡仍会把 DSH 调到前台并选中对应会话。由于此模式下仪表盘没有键盘焦点，请用托盘 **退出**；设置窗口仍是普通可聚焦窗口。需要以前的焦点行为时传 `--bottom=false`。见 [docs/always-bottom.md](docs/always-bottom.md)。

## 托盘与设置

Strip Pulse 在 Windows 通知区域放一个单色脉冲屏小图标。右键菜单先只有两项：

- **设置**：打开一个独立的、可调整大小的窗口，位于主显示器中央。左边选择分区，右边显示该分区的设置项。首个分区是 **通用**，里面有 **开机自启** 复选框；通过 MyGo 原生登录启动 API 为当前用户保存启动项。再次点击设置会聚焦已有窗口，不会重复创建。
- **退出**：从托盘结束程序。

![设置窗口 — 通用 / 开机自启](docs/screenshots/settings.png)

更改会立即保存并生效，不需要确定或重启。在设置窗口按 Esc 只关闭设置窗口。

## DSH 接入

安装了可选的配套 bundle 后，Strip Pulse 会展示正在运行或刚完成不久的 DSH 会话。它们的标题以可点击气泡出现在顶部栏品牌和状态胶囊之间的空白处：

![Strip Pulse 顶部的 DSH 会话气泡](docs/screenshots/dsh-bubbles.png)

- 正在运行的会话是青柠色圆点，排在前面。
- 刚完成的会话保留两分钟，圆点为青色（`recentSeconds`）。
- 最多显示三个会话气泡，更多数量用 `+N` 表示。
- 点击气泡会请求 DSH 选中对应会话，并把 DSH 窗口置于前台；点击 `+N` 只把 DSH 调到前台。
- 没有运行中/刚完成的会话时整组气泡隐藏。轮询不会阻塞仪表盘；bridge 不可用时其它功能照常。

Bridge 是 [integrations/dsh-strip-pulse-bridge](integrations/dsh-strip-pulse-bridge/README.md)：一个只在回环地址监听的 DSH bundle，包含 Host 与轻量 Client 两部分。在 DSH 的 **Plugins → Add plugin** 里选择该本地目录安装，然后生成共享 token 文件 `%USERPROFILE%\.dsh\strip-pulse-bridge.token`（或 `$DSH_HOME/strip-pulse-bridge.token`）。接口、数据契约和安装步骤见 [docs/dsh-integration.md](docs/dsh-integration.md)。

Bridge 使用 DSH 0.3 的类型化会话列表和 `ctx.uiWorkspace.openSession`，DSH 升级后需要复核。没有 bridge 或 token 时，Strip Pulse 只在日志里说明 DSH 气泡被禁用，其余功能正常工作。

### 语音唤醒联动（0.5）

安装可选的 [@go-kid/dsh-voice-wake](https://github.com/go-kid/dsh-voice-wake) 插件后，同一个 bridge 会转发轻量的实时语音唤醒状态（`idle`、`listening`、`awake` 和归一化麦克风音量）。只有监听开启时，右侧状态胶囊旁才多一个小气泡 **语音唤醒 · 监听中**；命中唤醒词后变为 **语音唤醒 · 已唤醒**，此时 60 秒 CPU/GPU 曲线会渐变切换成霓虹青/紫的声纹曲线，并且在只唤醒等待指令、发送中、以及发送成功后短暂停留期间保持；停止监听或等待结束后恢复普通负载曲线。只是监听不会点亮曲线。

![Strip Pulse 右上角的语音唤醒监听小气泡](docs/screenshots/voice-wake-listening.png)
![Strip Pulse 唤醒后的霓虹声纹曲线](docs/screenshots/voice-wake-awake.png)

声纹幅度跟随语音插件上报的归一化麦克风 RMS（最高约 10 Hz）；这个 bridge 只传递状态字符串和音量数值，不传音频。超过 3 秒没有更新状态就会过期，因此关闭 DSH 或停止插件后，曲线会自动回到普通负载图。见 [docs/dsh-integration.md](docs/dsh-integration.md)。

## 工作方式

~~~text
cmd/strip-pulse/         CLI 参数、生命周期、托盘图标/菜单、设置窗口、仪表盘 ui.View、DSH 气泡
cmd/strip-pulse/assets/  64×64 单色模板托盘图标 PNG
internal/pulse/          平台遥测 -> 可比较的不可变 Snapshot，1 秒采样器
internal/dshclient/      DSH 回环 bridge 的认证客户端（/active、/open、/voice-wake）
integrations/dsh-strip-pulse-bridge/  DSH Host + Client bundle（bridge 本体）
internal/stripui/        显示器选择、WindowOptions、日志、自截屏
docs/                    架构、性能证据、基准原始数据
~~~

- 一个采样 goroutine 每秒刷新 Snapshot；UI goroutine 读取它，并通过 win.Update 在 UI 线程调用 Signal.Set。
- 所有变化文字、进度条宽度和折线都是信号/绑定属性，只触发受影响元素的重排和重绘。
- GPU 数据每 2 秒通过 nvidia-smi 刷新一次，子进程窗口隐藏。
- 另一个 goroutine 每秒拉取 DSH bridge 一次。可比较的气泡快照只含 Session id、标题和状态；bridge 按正在运行优先排序。点击气泡先排队 open-session 请求，再把 DSH 窗口调到前台。
- 一个轻量的 150 ms 轮询读取 `/voice-wake`。它的状态驱动右上角气泡和 MyGo 逐帧 `wakeui.go` 绘制循环：只有 `awake` 才开始霓虹渐变，等待结束/发送后恢复普通负载图。不保存音频。
- 默认置底的仪表盘不激活，所以用托盘 **退出** 结束程序；设置窗口的 Esc 仍只关闭设置窗口。传 `--bottom=false` 时仪表盘的 Esc 也可以退出。窗口显示后通过 Win32 HWND_BOTTOM 调用放到普通窗口之下。

更多见 [docs/architecture.md](docs/architecture.md)。

## 开发

~~~powershell
go test ./... -count=1
go vet ./...
gofmt -w .
~~~

测试不开真实窗口：internal/pulse 测试派生字段与实时采样；internal/dshclient 用 httptest 测试认证的 /active、/open、/voice-wake 读取；cmd/strip-pulse 用 ui.NewTester 渲染视图、检查托盘菜单/图标、DSH 气泡/点击动作，以及 listening/awake 小气泡与霓虹声纹状态，并用替身登录启动 API 测试复选框成功/失败路径。

Bridge 另有 Node 测试（Node 20+）：`cd integrations/dsh-strip-pulse-bridge; npm test` 覆盖语音状态接收、CORS、鉴权、/active 快照、非法输入和 3 秒 TTL。

CI 是 Windows GitHub Actions：gofmt、vet、test 和 GUI 子系统构建（[.github/workflows/ci.yml](.github/workflows/ci.yml)）。

## 状态与路线图

0.5 新增可选的 DSH 语音唤醒联动：右上角监听小气泡，以及仅在唤醒后点亮、由实时麦克风音量驱动的霓虹声纹。它建立在 0.4 的默认置于最下层的非激活桌面层、0.3 的 DSH 实时会话气泡/点击打开、0.2 的托盘/设置/开机自启和 0.1 的仪表盘上；仍是早期公开版本，专注实验用的 3840×1100（175% 缩放，DIP 2194×629）49 英寸长条屏；截图展示的是这个布局。视图会随窗口拉伸，但针对任意长条屏的自动 DIP 缩放尚未实现。

- 配置文件（刷新间隔、指定显示器、强调色、时钟/时区、隐藏卡片）。
- 更多设置项（刷新间隔、指定显示器、强调色、时钟/时区、隐藏卡片、DSH 气泡数量限制）、安装包/签名、接入 MyGo 的自动更新。
- DSH 升级后复核本地 bridge 契约（当前针对 0.3.0-rc.4）。
- macOS / Linux 遥测，以及更多超宽分辨率的布局缩放。
- 显示器休眠时暂停或降低刷新以进一步省电。

## 许可证

Apache-2.0 © go-kid contributors。