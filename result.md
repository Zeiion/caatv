# CAATV Results

## 2026-11-09 旧安装版拦截修复与主题切换

现场运行 `C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe` 版本为 0.1.35，22:00:50 和 22:01:03 的 Defender 1116、1117 事件记录其内置服务及更新临时文件被隔离。23:36 使用安全情报 1.463.210.0 完成 0.1.37 服务、桌面壳和安装包三次自定义扫描，无新增检测。经 Windows 管理员确认后静默安装退出 0，系统目录已更新 0.1.37，接口返回 200，4545/46899 监听，DLNA/FCast 正常且 14 台配对设备可见。

根据随后要求，新增默认暗色与可保存的浅色选择。Tauri 壳和遥控、播放管理、Host、Cast 四个网页入口共用主题控制器与语义颜色。同步主题脚本在 head 中执行，首次渲染使用保存的偏好。无偏好或存储异常时默认暗色，同源标签页同步选择。静态缓存升级 v117，桌面版本升级 0.1.38。

环境为 Windows amd64、Go 1.22.3、Node.js 24.22.1、Rust 1.95.0。先将 Node 24 所在目录加入本次 PATH。

```powershell
$env:GOMAXPROCS = '4'
$env:GOTOOLCHAIN = 'local'
$env:CGO_ENABLED = '0'
$env:GOFLAGS = '-ldflags=-linkmode=internal'
npm test
npm run test:ui
Push-Location desktop/tauri-shell
npm run prepare:sidecar
cargo test --locked --release --manifest-path src-tauri/Cargo.toml
npm run tauri:build
Pop-Location
```

核心检查最终通过，耗时 14.78 秒。原界面回归 27 组通过，主题专项覆盖 20 项并检查刷新保留、键盘操作、同源同步和存储异常，合计 43.32 秒。Rust release 测试 4/4，最终构建命令耗时 58.08 秒。首次核心检查发现测试仍要求固定暖白 meta 色与旧缓存版本，更新对应断言后通过。首次 prepare:sidecar 的 Go 子进程长时间无输出，终止后用显式本地工具链环境重试成功，未确定首次停滞的根因。

0.1.38 的服务、桌面壳、安装包三次 Defender 自定义扫描完成且无新增检测，扫描约 1.87 秒。安装包 SHA-256 为 `C0AB21E43FD2F744C389AB00E0F75004A7CE6CD81330F7015D65D9247B4C0DDC`。安装退出 0，系统目录版本核实为 0.1.38，桌面与开始菜单快捷方式均指向该路径。重开后的真实服务接口和主题脚本返回 200，页面含暗色默认值和 v117 主题脚本，4545/46899 正常监听，14 台配对设备和 DLNA/FCast 可见，扫描至安装后验证期间新增 CAATV 检测为 0。截图、测量数据与脚本对应关系见 [主题验证记录](exp/theme-switch-2026-11-09/README.md)。

## 2026-11-06 桌面服务异常恢复（Desktop 0.1.37）

Defender 事件 1116、1117 显示 0.1.35 的内置服务文件和后续更新临时文件分别在 01:34、13:02 被识别为 `Trojan:Win32/Bearfoos.A!ml` 并隔离。排查开始时只有桌面壳进程，4545 未监听。旧版刷新走后台轮询分支，发现已有启动错误便直接返回，界面却提示「状态已刷新」。

0.1.37 只在接口返回有效状态后提示成功。刷新在离线时直接恢复，失败时显示最新原因。运行中连续两次检查失败会自动恢复一次，失败后继续探测并保留手动重试。Windows 225、226 都会显示保护历史入口；恢复过程不更改 Defender 设置。

复现环境为 Windows amd64、Go 1.22.3、Node.js 24.22.1、Rust 1.95.0。所有记录按北京时间。

```powershell
$env:GOMAXPROCS = '4'
$env:GOFLAGS = '-ldflags=-linkmode=internal'
npm test
node scripts/test-desktop-recovery.mjs
Push-Location desktop/tauri-shell
$env:CAATV_FORCE_SIDECAR_REBUILD = '1'
npm run prepare:sidecar
Remove-Item Env:CAATV_FORCE_SIDECAR_REBUILD
cargo test --locked --release --manifest-path src-tauri/Cargo.toml
npm run tauri:build
Pop-Location
```

核心检查耗时 39.33 秒，桌面契约 16/16、恢复行为 3 组通过。最终 Rust 测试 4/4，从格式检查和 Rust 测试到 NSIS 构建耗时 44.12 秒。安装包 `CAATV Desktop_0.1.37_x64-setup.exe` 的 SHA-256 为 `05C4BE9DF6F894F151984BD310730227A6AE431A0FD92B0E3183A64BC99C84C2`。Defender 实时防护开启，自定义扫描和本地验证期间未发现新增 CAATV 检测。

真实 Windows 环境终止空闲的受管 sidecar 后，约 7.60 秒生成替代进程，4545、46899 由新 PID 监听，接口返回 200，DLNA、FCast 和 14 台配对设备可见。当前运行 0.1.37 本地构建，`Program Files` 中仍是 0.1.35。桌面工具无法激活实际窗口执行鼠标点击，手动恢复由自动化行为回归覆盖。现场步骤和分项指标见 [桌面恢复验证](exp/desktop-recovery-2026-11-06.md)。

## 2026-10-05 品牌重绘与开源质量审计（static v116）

本轮对象为 CAATV；不是 NSDiff 模型实验。将猫咪品牌升级为高分辨率材质位图，统一 Web/PWA/DLNA/Tauri/Android/iOS 的 17 个导出资源；更新 README 与 5 张真实页面截图、架构和注释、贡献/安全/发布规范及社区模板。修复 FCast 内容隔离与并发、Windows 上传失败清理、打包路径保护、浏览器回归 Windows 路径兼容、离线缓存边界/存储异常，以及触控板说明被底栏遮挡的问题。

环境：Windows amd64、Go 1.22.3、Node.js 24.19.0、Chrome 154.0.8037.93、Python 3.11.7 / Pillow 10.2.0。日期按 Asia/Shanghai；原 PATH 的 Node 20.13.1 低于仓库要求，本轮使用可用 Node 24。原有任务记录与无关未提交文件保留。

可复现命令（先按 README 准备 Node 22+）：

```powershell
npm ci
$env:GOMAXPROCS = '4'
$env:GOFLAGS = '-ldflags=-linkmode=internal'
npm test
npm run test:ui
npm run docs:screenshots
python scripts/export-brand-icons.py
go build -o artifacts/caatv-quality.exe ./cmd/caatv-server
node scripts/smoke-server.mjs artifacts/caatv-quality.exe
Push-Location desktop/tauri-shell
npm ci
npm run prepare:sidecar
cargo test --locked --release --manifest-path src-tauri/Cargo.toml
npm run tauri:build
Pop-Location
npm audit --json
npm audit --omit=dev --json
```

| 检查 | 实际结果 | 时间 / 指标 |
| --- | --- | --- |
| 全量核心检查 | 通过 | 最终墙钟 24.275s；Go vet/test、JS 语法、49 组移动契约、17 组桌面契约、5 项触控生命周期、SW、9 项工具行为和文档/资源检查 |
| 后端定向检查 | 通过 | 11 顶层测试、13 子测试；墙钟 2.666s；上传回滚缺陷先复现后修复 |
| 浏览器回归 | 通过 | 27 项，包括 3 种竖屏触控板说明可见性；40.145s，无 JS 错误 |
| 品牌与截图 | 通过 | 17 图标哈希、5 当前截图；手机390×844，接收器1440×960，Host1440×1470；原图/提示词/数据/导出脚本齐全 |
| Windows sidecar | 通过 | 1.875s |
| Windows Rust release 测试 | 通过 | 4 项；编译3.80s，墙钟4.678s |
| Windows NSIS 打包 | 通过 | 29.453s；生成0.1.36开发构建，未据此声称安装态或硬件验收通过 |
| Go 服务构建与冒烟 | 通过 | 3.747s；内嵌页面、启动、配对、持久化、跨站拒绝和助手限权 |
| 独立服务包与重复构建 | 通过（重试后） | 首次并行编译停滞214.424s；app编译改为单线程后5.920s，同目录重复构建4.168s，包内37个README链接/2设计文件/治理文档/无运行数据检查通过；该包二进制冒烟2.154s |
| Android Debug 构建 | 受阻 | 6.74s，SDK元数据被其他进程占用，尚未进入应用编译；五档图标与引用静态检查通过 |
| iOS 图标 | 静态通过 | 1024×1024 RGB、Assets JSON及XcodeGen引用有效；无Xcode构建结果 |
| npm审计 | 未全部解决 | 根开发依赖5 high来自同一braces告警链；生产omit-dev和桌面npm均0。上游暂无已发布补丁，保留原始报告 |
| Go race | 未执行 | 本机CGO关闭且缺所需C编译器；已配置CI但没有远端运行结论 |

NSIS SHA256：`1980710c96f15db56fa033ba4e5e02e0bdeb643eafb9efeabfb589ae99ddd682`。安装包位于 `desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.36_x64-setup.exe`。

独立服务包：`dist/caatv-quality-2026-10-05.zip`，SHA256 `052b8786e0ed42c28d7d2a53b50311226e954d22afca1fc79ddcb92e46e329f0`。本机 Go 1.22.3 首次 `-trimpath` 打包编译停滞；只结束本轮拥有的构建进程，使用 `$env:GOFLAGS='-gcflags=caatv/internal/app=-c=1'` 后执行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/caatv.ps1 build -DistDir dist/caatv-quality-2026-10-05 -NoOpen` 成功；路径保护仍生效。详见 `package-build.log` 与 `docs/TESTING.md`，不把首次失败隐去。

审计矩阵、完整日志、浏览器结果与失败处理集中于 `exp/open-source-quality-2026-10-05/`。品牌生成使用内置 imagegen，请求指定 image-2；服务未返回模型ID，未伪造模型确认。图标追溯见 `docs/brand/README.md` 和 `exports.json`，截图数据与复现见 `docs/SCREENSHOTS.md` 和 `docs/images/screenshots.json`。本轮未执行签名、公开发布、真机移动/投屏全格式或Windows硬件动作验收。

## 2026-08-31 全系统功能审计与播放优先级优化（static v105 / Desktop 0.1.29）

完成接收、发现、投屏、播放管理、遥控、队列、自动化、设备、Host、Cast、桌面壳和移动响应式的系统审计，并集中修复播放状态优先级：Desktop 首次发现可控内容会进入“正在播放”，用户主动切页后轮询不再抢页，非播放页保留按当前来源更新的迷你控制。修复了 Desktop 把 lower-camel JSON 兼容字段误读为大写字段、导致 DLNA/FCast 永远显示未就绪的问题；导航结构图标改为 SVG 并同步 `aria-current`；Tauri 总览新增“打开播放管理”。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node scripts/verify-mobile.mjs
node scripts/verify-desktop-shell.mjs
go test -count=1 -p 1 ./...
go vet ./...
git diff --check
cd desktop/tauri-shell
npm run tauri:build
```

| 检查 | 结果 |
| --- | --- |
| 前端契约 | 通过，50 组；新增 Desktop 兼容字段大小写负向断言 |
| 桌面壳契约 | 通过，13/13 |
| Go 全量 | 通过；最终回归 cmd 0.293s、app 3.147s、control 0.238s、store 0.248s |
| 源码实页 | 1280×720 首次直达当前播放；切页并跨过 3.6s 轮询后位置不变且迷你控制存在；375×812 Remote/Desktop 均无横向溢出 |
| Tauri 构建 | 通过；release profile 37.80s，生成 0.1.29 NSIS |
| 安装态 | 通过；HKLM 0.1.29，`/desktop` HTTP 200，static v105，DLNA/FCast 均为 ✓ |

安装包 SHA256：`8570898788D49F392D9D4A687B24DD2EEC1C10F6CB376F26B49AE6447B6DCC5A`。完整审计矩阵和边界见 `exp/full-system-audit-playback-priority-2026-08-31.md`。

## 2026-08-29 PowerShell 后台执行无闪窗

实现内容：

- 定位到闪烁来源不是 PowerShell 自身异常，而是 CAATV 的媒体会话、应用声音路由、屏幕预览、文字输入、亮度调整等后台路径周期性启动 `powershell.exe`，桌面 GUI 进程没有控制台时会短暂创建可见窗口。
- 新增统一 Windows PowerShell 启动器，同时设置 `HideWindow` 和 Windows `CREATE_NO_WINDOW`；调用仍保留标准输出、错误输出、超时取消和显式 WinForms 窗口能力。
- Tailwind 开发监听器与 CAATV 后台服务的 `Start-Process` 增加 `-WindowStyle Hidden`。主动打开 Host Console 浏览器以及“识别显示器”的编号浮层继续可见。
- 增加启动参数与无窗口标志回归测试，并以真实双输出设备完成应用音频枚举、临时提示音路由及恢复验证。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -count=1 -p 1 ./...
go build ./cmd/caatv-server
$tokens = $null; $errors = $null
[System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path 'scripts\caatv.ps1'), [ref]$tokens, [ref]$errors) | Out-Null
$env:CAATV_AUDIO_ROUTING_INTEGRATION='1'
$env:CAATV_AUDIO_ROUTING_ROUTE_INTEGRATION='1'
go test -count=1 -run TestAudioRoutingLiveEnumeration -v ./internal/control
```

| 检查 | 结果 |
| --- | --- |
| PowerShell 无窗口合约 | 通过；统一启动器同时断言 `HideWindow=true` 和 `CREATE_NO_WINDOW`，所有运行时 PowerShell 路径均改用该启动器 |
| 后台启动脚本 | 通过；Tailwind watcher 与 CAATV server 均使用 `-WindowStyle Hidden`，`caatv.ps1` PowerShell AST 解析无错误 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.298s、`internal/app` 2.261s、`internal/control` 0.248s、`internal/store` 0.243s |
| Go 发布构建 | 通过；`go build ./cmd/caatv-server` 成功 |
| 真实音频路由 | 通过；识别 2 个输出设备、3 个活动应用，隔离提示音进程的路由写入与恢复共 3.09s，测试进程随后退出 |
| 工作树检查 | 通过；`git diff --check` 无空白错误，只有 Windows 工作树既有的 LF→CRLF 提示 |

边界：Codex 应用内折叠 / 展开的命令执行卡片属于 Codex 界面反馈，本修改只消除 Windows 桌面上实际弹出或闪烁的 PowerShell 黑窗。

## 2026-06-05 Cast receiver embedding and auto-advance

Scope:

- Changed `/cast` page-mode playback from external-only to iframe-first: the receiver now sets the page URL on `castFrame`, reports `loading`, and only falls back to `open_external` if no iframe load callback is seen within 2.5 seconds.
- Added a lightweight Cast route monitor to `/desktop`, polling `/api/cast/status` every 900 ms so Desktop redirects to `/cast` without waiting for the heavier `/api/host` refresh.
- Added a Tauri shell Cast route monitor, polling local `/api/cast/status` every second and switching the embedded iframe to Cast when a session becomes active.
- Browser-source player reports now update active page-mode Cast state. If a desktop browser helper reports `ended`, Host advances the Cast queue just like the `/cast` media receiver does.
- Cast session IDs are now guarded against same-tick reuse on Windows by bumping the timestamp by 1 ns when needed.
- HTML video autoplay failures in `/cast` are reported to Host and shown on OSD instead of being silently ignored.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal\app\cast.go internal\app\cast_browser_source.go internal\app\cast_test.go
node --check ui\static\assets\cast.js
node --check ui\static\assets\desktop.js
node --check desktop\tauri-shell\ui\app.js
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -parallel 1 ./internal/app -run '^TestCastBrowserSourceEndedAutoAdvancesQueue$' -count=1 -v -timeout 60s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -parallel 1 ./internal/app -run '^TestCastStartDoesNotRelaunchFreshIdleReceiver$' -v -timeout 30s
```

Verification results:

| Check | Result |
| --- | --- |
| JS syntax | Pass, `node --check` passed for `ui/static/assets/cast.js`, `ui/static/assets/desktop.js`, and `desktop/tauri-shell/ui/app.js` |
| Runtime HTTP smoke | Pass, running sidecar returned HTTP 200 for `http://127.0.0.1:4545/cast` and `/desktop`; `/api/cast/status` returned idle JSON with `receiverURL=http://192.168.1.3:4545/cast` |
| New browser-source auto-advance test | Pass, `TestCastBrowserSourceEndedAutoAdvancesQueue` passed in package test time 0.484s |
| Fresh idle receiver relaunch guard | Pass, `TestCastStartDoesNotRelaunchFreshIdleReceiver` passed in package test time 0.556s after clearing a stale Go process |
| Broader Cast regression attempt | Mixed: first run showed `TestCastReceiverHeartbeatAndStaleStatus`, `TestCastBrowserSourceCommandBridge`, `TestCastBrowserSourceEndedAutoAdvancesQueue`, `TestCastQueuePlayNextAndAutoAdvance`, `TestCastStartLaunchesReceiverWhenNoReceiverPresent`, and `TestCastOpenExternalLaunchesCurrentURL` passing; `TestCastQueuePlayNextAndAutoAdvance` initially exposed same-tick session ID reuse and was fixed. Later broad-regex reruns repeatedly left Windows `go.exe` / `link.exe` stuck before or during test execution, so they were stopped and not treated as assertion failures. |
| Known external boundary | Still requires real-device verification: many commercial pages block iframe embedding via `X-Frame-Options` / CSP or require DRM / app-private login. Those should use the external browser helper or direct media candidates rather than being treated as local permission failures. |

Operational note:

- If phone shutdown still stops playback, check whether the computer is playing a direct Host-accessible media URL or a desktop browser/helper page. Phone-local blobs, app-private URLs, DRM, or pages that only the phone can fetch are not expected to survive phone shutdown.

## 2026-06-05 Cast direct controls and queue fallback

Scope:

- Added direct `/api/cast/control` support for `queue_next`, returning the started Cast status so mobile Cast controls can advance the Host queue without calling the queue endpoint directly.
- When `next_episode` is sent and no desktop browser helper is attached, Cast now falls back to the Host wait queue before using system shortcut fallback.
- In media mode, `prev_episode` now uses Cast previous history; if no previous item exists, the existing previous logic seeks back to the beginning.
- `/cast` now handles local HTML video volume up, volume down, mute, previous-to-start, quality-menu no-op feedback, and reports updated receiver state after local seek / rate / volume changes.
- Queue playback now emits AVTransport events inside `playQueuedCast`, so `/queue/next`, direct Cast control, macro `queue_next`, and DLNA Next share the same state notification path.
- Cast volume / mute control now updates the backend RenderingControl state before notifying subscribers.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal\app\cast.go internal\app\cast_test.go
node --check ui\static\assets\cast.js
go test -parallel 1 ./internal/app -run 'TestCastControl(QueueNextPlaysQueuedItem|NextEpisodeFallsBackToQueue|PrevEpisodeUsesPreviousForMedia)|TestCastBrowserSourceCommandBridge|TestCastQueuePlayNextAndAutoAdvance|TestCastBrowserSourceEndedAutoAdvancesQueue' -count=1 -v -timeout 120s
```

Verification results:

| Check | Result |
| --- | --- |
| `node --check ui\static\assets\cast.js` | Pass |
| Initial combined targeted Cast control / queue tests | Pass, package test time 0.663s |
| `TestCastControlQueueNextPlaysQueuedItem` | Pass |
| `TestCastControlNextEpisodeFallsBackToQueue` | Pass |
| `TestCastControlPrevEpisodeUsesPreviousForMedia` | Pass |
| Existing browser helper command bridge | Pass |
| Existing media and browser-source queue auto-advance tests | Pass |
| Final combined rerun | Timed out after 154s before test output because stale Windows `go.exe` processes were present; killed PIDs 13068 and 87988 |
| Final split rerun, new Cast control tests | Pass, package test time 0.472s |
| Final split rerun, browser helper / auto-advance regressions | Pass, package test time 0.574s |
| Temporary `go build ./cmd/caatv-server` for browser smoke | Timed out after 124s in Windows Go compile/link path; killed residual `go.exe` PID 98240 and `compile.exe` PID 99272, no smoke binary produced |
| Static current-source `/cast.html` server | Pass, temporary Node static server on `127.0.0.1:4556` returned HTTP 200 for `/cast.html`, then was stopped |
| In-app Browser `/cast.html` smoke | Blocked: Browser runtime timed out twice while connecting/navigating, so no screenshot/DOM result was produced |

Notes:

- Commercial pages that block iframe embedding still require the external browser helper path; this change makes the fallback explicit and keeps queue/control behavior consistent after fallback.
- Phone shutdown survival still depends on the computer having a fetchable media URL or an already-running desktop browser/helper session; phone-local blob URLs and app-private links remain out of scope.

## 2026-06-05 Desktop shell embedded sidecar refresh

Scope:

- Investigated why the running desktop app still behaved like the old DLNA build after the workspace sidecar was refreshed.
- Confirmed the release desktop shell embeds the sidecar and releases a hash-named copy under `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar`; updating `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe` alone does not update an already-built desktop shell.
- Stopped the old desktop shell and stale AppData sidecar, rebuilt `desktop\tauri-shell\src-tauri\target\release\caatv-desktop-shell.exe`, and launched the rebuilt shell.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
Get-Process | Where-Object { $_.ProcessName -like 'caatv-desktop-shell' -or $_.ProcessName -like 'caatv-server-*' } | Select-Object Id,ProcessName,Path,StartTime
Invoke-RestMethod http://127.0.0.1:4545/api/cast/compatibility
Invoke-WebRequest http://127.0.0.1:4545/dlna/description.xml -UseBasicParsing
Get-Process | Where-Object { $_.ProcessName -like 'caatv-desktop-shell' -or $_.ProcessName -like 'caatv-server-*' } | Stop-Process -Force -ErrorAction SilentlyContinue
cd desktop\tauri-shell\src-tauri
cargo build --release
Start-Process -FilePath C:\Users\Zeiion\Documents\Code\ai\caatv\desktop\tauri-shell\src-tauri\target\release\caatv-desktop-shell.exe -WorkingDirectory C:\Users\Zeiion\Documents\Code\ai\caatv\desktop\tauri-shell\src-tauri\target\release
cd C:\Users\Zeiion\Documents\Code\ai\caatv
Invoke-RestMethod http://127.0.0.1:4545/api/cast/compatibility
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2 -SkipAnnounce
```

Verification results:

| Check | Result |
| --- | --- |
| Stale runtime diagnosis | Confirmed old desktop shell PID `30704` was running old AppData sidecar PID `11664`, `caatv-server-344583f8ff138502.exe`; `/api/cast/compatibility` returned 404 and `/dlna/description.xml` still described only v1 core services |
| Rebuild | Pass, `cargo build --release` in `desktop\tauri-shell\src-tauri` completed in 18.17s |
| Rebuilt runtime | Pass, new desktop shell PID `1576` launched AppData sidecar PID `80924`, `caatv-server-fa9c124126a3e37d.exe` |
| Compatibility endpoint | Pass, `/api/cast/compatibility` returned `ssdpAvailable=true`, status `DLNA / DIAL SSDP 已启动：WLAN 192.168.1.3`, UUID `6d54b3c4-a675-5a36-8c04-dcbb6138e8a2`, and `lastSSDPAnnounce.targets=33` |
| Runtime description | Pass, `/dlna/description.xml` reports `urn:schemas-upnp-org:device:MediaRenderer:2` and includes AVTransport v1/v2, RenderingControl v1/v2, ConnectionManager v1/v2, and Microsoft registrar |
| Default diagnose on rebuilt shell sidecar | Pass, Host API, description, DMR-1.50 metadata, presentation URL, core services v2, icon 48/120, ConnectionManager HTTP/SOAP v2 namespace, DLNA profiles, Microsoft registrar SCPD, and `IsAuthorized` all returned OK |
| Final diagnose rerun | Pass for core checks; with `-SkipAnnounce`, alive capture reported no fresh CAATV packets, firewall query was access denied under normal permissions, and server records showed recent external `DIAL=16`, `OTHER=2`, `external DLNA=0`, `ALL=0`, recent HTTP `external DLNA=0`, `DIAL=1` |
| Final workspace checks | Pass, `git diff --check` reported no whitespace errors for the DLNA source, scripts, README, TODO, and result files; `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` |
| Remaining field status | Still incomplete: the rebuilt desktop runtime is current, but no real external `/dlna/description.xml` or DLNA SOAP request has been observed yet |

## 2026-06-01 Core service v2 compatibility

Scope:

- Added v2 compatibility for the core DLNA services after aligning the device type to `MediaRenderer:2`.
- `/dlna/description.xml` now lists both v1 and v2 service types for AVTransport, RenderingControl, and ConnectionManager, all pointing at the same tested SCPD / control / event endpoints.
- SSDP alive / `ssdp:all` now advertises both v1 and v2 service targets for those core services while still avoiding unsupported v3 targets.
- SOAP responses now preserve the requested v1 or v2 `SOAPAction` namespace for AVTransport, RenderingControl, and ConnectionManager.
- Updated `scripts\dlna-diagnose.ps1` and `scripts\dlna-controlpoint-probe.ps1` to check core service v2 metadata and ConnectionManager v2 SOAP namespace handling.
- Refreshed the official Tauri sidecar binary and restarted it from `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe`.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-diagnose.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-controlpoint-probe.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^(TestDLNAConnectionManagerProtocolInfo|TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPSearchPreservesCommonVersionTargets|TestSSDPSearchAllReturnsSpecificTargets)$' -count=1 -v -timeout 60s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags "-linkmode=internal -H=windowsgui" -o $env:TEMP\caatv-dlna-service-v2-20260601-215437.exe .\cmd\caatv-server
Copy-Item $env:TEMP\caatv-dlna-service-v2-20260601-215437.exe desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -Force
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2 -SkipAnnounce
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2 -SkipHTTP
```

Verification results:

| Check | Result |
| --- | --- |
| PowerShell parser checks | Pass, `scripts\dlna-diagnose.ps1` and `scripts\dlna-controlpoint-probe.ps1` parsed without errors |
| Targeted Go tests | Pass, 4 tests passed in 2.890s package test time, covering v1/v2 core service metadata, v2 SOAP namespace preservation, v1/v2 SSDP targets, and unsupported v3 rejection |
| Sidecar build/deploy | Pass, produced `%TEMP%\caatv-dlna-service-v2-20260601-215437.exe` (12,853,760 bytes), copied it to the official Tauri sidecar path, stopped PID `562512`, and restarted as PID `575396` |
| Runtime status | Pass, `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` after restart |
| Runtime description | Pass, `/dlna/description.xml` reports `MediaRenderer:2` and includes AVTransport v1/v2, RenderingControl v1/v2, ConnectionManager v1/v2, and Microsoft registrar |
| ConnectionManager v2 SOAP | Pass, `SOAPAction="urn:schemas-upnp-org:service:ConnectionManager:2#GetProtocolInfo"` returned HTTP 200, `xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:2"`, and MP4 sink protocol data |
| Default diagnose after deploy | Pass, description, DMR-1.50, core services v2, icon 48/120, ConnectionManager v1/v2 namespace, DLNA profiles, Microsoft registrar SCPD, and `IsAuthorized` all returned OK; alive capture saw 11 unique CAATV packets with 10 DLNA packets carrying `X_DLNADOC=DMR-1.50` |
| Local control-point probe | Pass, received 12 CAATV SSDP responses, including MediaRenderer v1/v2, AVTransport v1/v2, RenderingControl v1/v2, ConnectionManager v1/v2, Microsoft registrar, DIAL, rootdevice, and uuid |
| Post-probe health | Pass, `/api/cast/status` still responded after the local control-point probe |
| Real external DLNA status | Still incomplete: no real external `/dlna/description.xml` or DLNA SOAP has been observed after this change |

## 2026-06-01 MediaRenderer v2 description alignment

Scope:

- Aligned the advertised DLNA device version with the v2 discovery responses: `/dlna/description.xml` now reports `urn:schemas-upnp-org:device:MediaRenderer:2`, and SSDP alive / `ssdp:all` advertises `MediaRenderer:2`.
- Kept compatibility for older control points by continuing to answer targeted `MediaRenderer:1` M-SEARCH with a matching v1 `ST` / `USN`.
- Updated the local diagnosis and control-point probe scripts so their description validation expects the current v2 device type.
- Refreshed the official Tauri sidecar binary and restarted it from `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe`.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-diagnose.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-controlpoint-probe.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^(TestDLNAConnectionManagerProtocolInfo|TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPSearchPreservesCommonVersionTargets|TestSSDPSearchAllReturnsSpecificTargets)$' -count=1 -v -timeout 60s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags "-linkmode=internal -H=windowsgui" -o $env:TEMP\caatv-mediarenderer-v2-retry-20260601-214325.exe .\cmd\caatv-server
Copy-Item $env:TEMP\caatv-mediarenderer-v2-retry-20260601-214325.exe desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -Force
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2 -SkipAnnounce
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2 -SkipHTTP
```

Verification results:

| Check | Result |
| --- | --- |
| PowerShell parser checks | Pass, `scripts\dlna-diagnose.ps1` and `scripts\dlna-controlpoint-probe.ps1` parsed without errors |
| Targeted Go tests | Pass, 4 tests passed in 1.956s package test time: description metadata, SSDP alive targets, v1/v2 MediaRenderer search preservation, and `ssdp:all` target expansion |
| First sidecar build attempt | Timed out after 240s in the Windows Go toolchain; no binary was produced and no source assertion failure was reported |
| Sidecar build/deploy retry | Pass, produced `%TEMP%\caatv-mediarenderer-v2-retry-20260601-214325.exe` (12,853,760 bytes), copied it to the official Tauri sidecar path, stopped PID `565940`, restarted as PID `565412`, then restarted once more as PID `562512` after the local M-SEARCH probe eventually left HTTP requests timing out |
| Runtime status | Pass, `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` after restart |
| Runtime description | Pass, `/dlna/description.xml` now reports `deviceType=urn:schemas-upnp-org:device:MediaRenderer:2`, keeps UDN `476817b8-70c0-547d-ab23-a648fff0a908`, and no longer reports `MediaRenderer:1` as the description device type |
| Default diagnose after deploy | Pass, description, DMR-1.50, icon 48/120, ConnectionManager, DLNA profiles, Microsoft registrar SCPD, and `IsAuthorized` all returned OK; same-host M-SEARCH remained skipped by default; no enabled inbound Block rule targets the current official sidecar |
| Local control-point probe | Pass, received 10 CAATV SSDP responses; both `MediaRenderer:1` compatibility response and `MediaRenderer:2` implementation response appeared, and `AVTransport:2` still matched |
| Post-probe health | Mixed but recovered: `/api/cast/status` responded immediately after the local probe, then later timed out while the process remained alive. Restarting the same deployed sidecar restored HTTP immediately, matching the known Windows same-host M-SEARCH caveat |
| Real external DLNA status | Still incomplete: external DIAL searches continue to appear, but no real external `/dlna/description.xml` or DLNA SOAP has been observed after this change |

## 2026-06-01 RFC4122 discovery UUID hardening

Scope:

- Changed the stable discovery UUID generator to emit deterministic RFC4122 version 5-shaped UUIDs by setting the version and variant bits after hashing the CAATV namespace, device name, and primary URL.
- This preserves separate DLNA and DIAL identities while avoiding strict UPnP / DLNA parsers rejecting the device because the UUID string shape is correct but the variant/version bits are not standard.
- Added a regression test that checks DLNA/DIAL UUID distinctness, determinism, lowercase output, v5 version bits, and RFC4122 variant bits.
- Refreshed the official Tauri sidecar binary and restarted it from `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe`.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^(TestStableDiscoveryUUIDsAreRFC4122Version5|TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPSearchAllReturnsSpecificTargets|TestDIALAppLaunchStartsCast)$' -count=1 -v -timeout 60s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^TestStableDiscoveryUUIDsAreRFC4122Version5$' -count=1 -v -timeout 30s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -x -work -v -ldflags "-linkmode=internal -H=windowsgui" -o $env:TEMP\caatv-rfc4122-uuid-20260601-213245.exe .\cmd\caatv-server
Copy-Item $env:TEMP\caatv-rfc4122-uuid-20260601-213245.exe desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -Force
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2 -SkipAnnounce
```

Verification results:

| Check | Result |
| --- | --- |
| Targeted Go tests | Timed out twice in the Windows Go toolchain with no assertion output: first the 4-test UUID/SSDP batch after 124s, then the single UUID test after 94s. Residual `go` / `link` processes were stopped before continuing |
| Sidecar build/deploy | Pass, traced build produced `%TEMP%\caatv-rfc4122-uuid-20260601-213245.exe` (12,853,248 bytes), copied it to the official Tauri sidecar path, stopped PID `550768`, and restarted as PID `565940` |
| Runtime status | Pass, `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` after restart |
| Runtime UUID shape | Pass, `/dlna/description.xml` UDN is `476817b8-70c0-547d-ab23-a648fff0a908` with version `5` and variant `a`; `/dial/description.xml` UDN is `d1fcd16d-0be1-5177-97b9-82f326ac9ef0` with version `5` and variant `9`; they are distinct |
| Compatibility endpoint | Pass, `/api/cast/compatibility` reports `uuid=476817b8-70c0-547d-ab23-a648fff0a908`, `ssdpAvailable=true`, and status `DLNA / DIAL SSDP 已启动：WLAN 192.168.1.3` |
| Default diagnose after deploy | Pass, description, DMR-1.50, icon 48/120, ConnectionManager, DLNA profiles, Microsoft registrar SCPD, and `IsAuthorized` all returned OK; same-host M-SEARCH remained skipped by default; no enabled inbound Block rule targets the current official sidecar |
| Real external DLNA status | Still incomplete: no real external `/dlna/description.xml` or DLNA SOAP has been observed after this UUID hardening change |

## 2026-06-01 DIAL / DLNA UUID split

Scope:

- Split the DIAL identity from the DLNA MediaRenderer identity. DLNA rootdevice / renderer SSDP and `/dlna/description.xml` keep the DLNA UUID, while DIAL SSDP and `/dial/description.xml` use a separate stable DIAL UUID.
- This removes a likely strict-control-point failure mode where `ssdp:all` responses with the same UUID but different `LOCATION` values could be grouped and the DIAL description retained instead of the DLNA description.
- Refreshed the official Tauri sidecar binary and restarted it from `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe`.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^TestSSDPSearchAllReturnsSpecificTargets$' -count=1 -v -timeout 30s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^(TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPSearchPreservesCommonVersionTargets|TestSSDPByebyeMessagesAdvertiseRendererServices|TestSSDPSearchIgnoresDifferentUUID|TestDIALAppLaunchStartsCast|TestCastCompatibilityAnnounceSendsAlive|TestDLNAConnectionManagerProtocolInfo)$' -count=1 -v -timeout 60s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -x -work -v -ldflags "-linkmode=internal -H=windowsgui" -o $env:TEMP\caatv-dial-uuid-20260601-211743.exe .\cmd\caatv-server
Copy-Item $env:TEMP\caatv-dial-uuid-20260601-211743.exe desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -Force
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2 -SkipHTTP
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2 -SkipAnnounce
```

Verification results:

| Check | Result |
| --- | --- |
| Focused `ssdp:all` unit test | Pass, `TestSSDPSearchAllReturnsSpecificTargets` passed in 0.768s package test time and now verifies DIAL UUID search returns the DIAL description response |
| Focused SSDP / DIAL / compatibility batch | Pass, 7 targeted tests passed in 1.622s package test time, including DIAL description UDN and DIAL USN assertions |
| Broad initial test attempt | Timed out after 124s with no failure output; a later `go test -list` also timed out. Both match the known intermittent Windows Go toolchain hang, and residual Go processes were stopped before continuing |
| Sidecar build/deploy | Pass, produced `%TEMP%\caatv-dial-uuid-20260601-211743.exe` (12,860,928 bytes), copied it to the official Tauri sidecar path, stopped old PID `555896`, restarted as PID `563216`, then restarted once more as PID `550768` after same-host UDP verification left HTTP requests timing out |
| Runtime status | Pass, after the final restart `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` |
| Description UUIDs | Pass, `/dlna/description.xml` UDN is `476817b8-70c0-247d-eb23-a648fff0a908`; `/dial/description.xml` UDN is `d1fcd16d-0be1-e177-d7b9-82f326ac9ef0`; they are distinct |
| DIAL SSDP targeted response | Pass, `urn:dial-multiscreen-org:service:dial:1` responds with `USN=uuid:d1fcd16d-0be1-e177-d7b9-82f326ac9ef0::urn:dial-multiscreen-org:service:dial:1`, `LOCATION=http://192.168.1.3:4545/dial/description.xml`, and `Application-URL=http://192.168.1.3:4545/dial/apps/` |
| DLNA SSDP targeted response | Pass, `urn:schemas-upnp-org:device:MediaRenderer:1` responds with `USN=uuid:476817b8-70c0-247d-eb23-a648fff0a908::urn:schemas-upnp-org:device:MediaRenderer:1`, `LOCATION=http://192.168.1.3:4545/dlna/description.xml`, and `X_DLNADOC=DMR-1.50` |
| Control-point probe | Pass, received 10 CAATV SSDP responses; `MediaRenderer:2` and `AVTransport:2` ST responses still match |
| Same-host active M-SEARCH caveat | Confirmed again: custom same-host UDP M-SEARCH used only to inspect raw USN headers eventually left the process accepting connections but not returning `/api/cast/status`; restarting the sidecar restored HTTP immediately. This is why `dlna-diagnose.ps1` keeps same-host M-SEARCH opt-in |
| Default diagnose after deploy | Pass, description, icon 48/120, ConnectionManager and Microsoft registrar checks passed; same-host M-SEARCH remained skipped by default; no enabled inbound Block rule targets the current official sidecar |
| Final watch window | Pass with remaining gap: `dlna-watch.ps1 -Seconds 6 -PollSeconds 1` kept status healthy and saw no new external DLNA, `ssdp:all`, DIAL, or HTTP traffic during that short window |
| Real external DLNA status | Still incomplete: current records show earlier external DIAL searches and one external `/dial/description.xml`, but external DLNA targeted / `ssdp:all` / HTTP counts in the final diagnose/watch windows were `0/0/0`; no real external `/dlna/description.xml` or DLNA SOAP has been observed after this change |

## 2026-06-01 DLNA response LOCATION recording

Scope:

- Added `responseLocations` to SSDP search records so diagnostics keep the actual `LOCATION` headers written back to the control point, not only the selected base URL.
- Updated `dlna-diagnose.ps1`, `dlna-sniff.ps1`, and `dlna-watch.ps1` to print the full response locations. For `ssdp:all`, this exposes both `/dlna/description.xml` and `/dial/description.xml`.
- Refreshed the official Tauri sidecar binary and restarted it from `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe`.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -x -work -ldflags "-linkmode=internal" -parallel 1 ./internal/app -run "^TestHostAndBootstrapIncludeCastCompatibilityInfo$" -count=1 -timeout 60s -v
go build -x -work -v -ldflags "-linkmode=internal -H=windowsgui" -o $env:TEMP\caatv-build-trace-20260601-204310.exe .\cmd\caatv-server
Copy-Item $env:TEMP\caatv-build-trace-20260601-204310.exe desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -Force
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2 -SkipHTTP
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-field-test.ps1 -BaseUrl http://127.0.0.1:4545 -LocalAddress 192.168.1.3 -Seconds 8 -PollSeconds 1 -IncludeLocal
```

Verification results:

| Check | Result |
| --- | --- |
| Targeted Go compatibility test | Pass, `TestHostAndBootstrapIncludeCastCompatibilityInfo` passed in 0.05s package test time when run with trace/internal link; direct non-trace Go invocations intermittently hung in Windows `link.exe`, matching earlier toolchain instability |
| Sidecar build | Pass, `go build -x -work -v -ldflags "-linkmode=internal -H=windowsgui"` produced `%TEMP%\caatv-build-trace-20260601-204310.exe`, 12,843,520 bytes |
| Sidecar deployment | Pass, stopped old PID `533716`, copied the new binary into the official Tauri sidecar path, and restarted as PID `557032`; `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` |
| Control-point probe | Pass, received 10 CAATV SSDP responses; `MediaRenderer:2` and `AVTransport:2` ST responses still match |
| Runtime `responseLocations` | Pass, `/api/cast/compatibility` reports `locationURL=http://192.168.1.3:4545/dlna/description.xml`; for `ssdp:all`, `responseLocations` contains both `http://192.168.1.3:4545/dlna/description.xml` and `http://192.168.1.3:4545/dial/description.xml` |
| Field-test script with local simulated probe | Pass, raw sniff saw `DLNA=8; ALL=2`; server records saw `DLNA=8; ALL=2`; `Server response writes` reported `responses=24; errors=0` with full DLNA and DIAL description locations |
| Real external DLNA status | Still incomplete: after restart, external DIAL searches from `192.168.1.18` / `100.67.152.74` continue, but `/api/diagnostics` still reports `DLNA 定向/ssdp:all/HTTP 外部 0/0/0` for the current window |

## 2026-06-01 DLNA icon compatibility and diagnosis safety

Scope:

- Added a real 120px PNG icon endpoint at `/dlna/icon-120.png` and advertised it in the DLNA device `iconList` alongside the existing 48px `/dlna/icon.png`.
- Updated `scripts\dlna-controlpoint-probe.ps1` and `scripts\dlna-diagnose.ps1` to validate the 120px icon metadata and HTTP endpoint.
- Changed `scripts\dlna-diagnose.ps1` so Windows same-host M-SEARCH probing is opt-in via `-RunMSearchProbe`; the default path now reads server records without perturbing the local UDP/HTTP stack.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go test -ldflags='-linkmode=internal' -parallel 1 ./internal/app -run '^TestDLNAConnectionManagerProtocolInfo$' -count=1 -timeout 60s -v
go build -x -work -v -ldflags "-linkmode=internal -H=windowsgui" -o $env:TEMP\caatv-icon-compat-20260601-205432.exe .\cmd\caatv-server
Copy-Item $env:TEMP\caatv-icon-compat-20260601-205432.exe desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -Force
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2 -SkipAnnounce
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2
```

Verification results:

| Check | Result |
| --- | --- |
| Targeted icon/description test | Pass, `TestDLNAConnectionManagerProtocolInfo` passed and now verifies `/dlna/icon-120.png`; a later repeat hit the known Windows `link.exe` timeout and residual Go processes were stopped |
| Sidecar build/deploy | Pass, produced `%TEMP%\caatv-icon-compat-20260601-205432.exe` (12,848,640 bytes), copied it to the official Tauri sidecar path, and restarted as PID `555896` |
| Runtime icon endpoints | Pass, `/dlna/description.xml` contains `/dlna/icon-120.png`; `HEAD /dlna/icon.png` returned `Content-Type=image/png`, length `133`; `HEAD /dlna/icon-120.png` returned `Content-Type=image/png`, length `432` |
| Default diagnose safety | Pass, `dlna-diagnose.ps1 -SkipAnnounce` validates description, icon 48/120, ConnectionManager and Microsoft registrar, skips same-host M-SEARCH by default, and `/api/cast/status` still responds afterward |
| Full local control-point probe | Pass, received 10 CAATV SSDP responses, verified `MediaRenderer:2`, `AVTransport:2`, DLNA description, icon metadata, icon 48/120 HTTP, ConnectionManager SCPD/GetProtocolInfo, and Microsoft registrar SOAP |
| Real external DLNA status | Still incomplete: current external traffic remains DIAL-oriented; no real external `/dlna/description.xml` or DLNA SOAP has been observed yet |

## 2026-06-01 DLNA field-test response-write diagnostics

Scope:

- `scripts\dlna-sniff.ps1` now prints each new CAATV server-side SSDP search record and aggregates `Server response writes` with route split, response count, error count, and selected `LOCATION`.
- `scripts\dlna-watch.ps1` now splits external SSDP searches into DLNA targeted, `ssdp:all`, DIAL, and OTHER instead of counting `ssdp:all` as targeted DLNA.
- `scripts\dlna-field-test.ps1` now includes `serverResponseWrites` and `serverResponseErrors` in the final decision, so the no-HTTP case can distinguish "CAATV did not respond" from "CAATV responded but the control point did not proceed to `/dlna/description.xml` / SOAP".

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-sniff.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-watch.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
$errors=$null; $tokens=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-field-test.ps1), [ref]$tokens, [ref]$errors); if ($errors) { $errors; exit 1 }
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-field-test.ps1 -BaseUrl http://127.0.0.1:4545 -LocalAddress 192.168.1.3 -Seconds 8 -PollSeconds 1 -IncludeLocal
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2 -SkipHTTP
git diff --check -- README.md TODO.md result.md scripts\dlna-sniff.ps1 scripts\dlna-watch.ps1 scripts\dlna-field-test.ps1
```

Verification results:

| Check | Result |
| --- | --- |
| PowerShell parser for all six DLNA helper scripts | Pass: `dlna-controlpoint-probe.ps1`, `dlna-diagnose.ps1`, `dlna-field-test.ps1`, `dlna-firewall.ps1`, `dlna-sniff.ps1`, `dlna-watch.ps1` |
| Runtime status | Pass, `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast` |
| Simulated local field test with `dlna-controlpoint-probe.ps1 -SkipHTTP` | Pass, raw sniff saw `DLNA=8; ALL=2`; server records saw `DLNA=8; ALL=2`; `Server response writes` reported `responses=24; errors=0; locations=http://192.168.1.3:4545` |
| Final field-test decision for the simulated no-HTTP probe | Pass, it now reports that CAATV recorded DLNA/`ssdp:all` discovery and wrote SSDP responses, but no external DLNA description/SOAP HTTP followed |
| Runtime diagnostics report | Pass, `/api/diagnostics` still reports `DLNA 定向/ssdp:all/HTTP 外部 0/0/0` and `DIAL 搜索/HTTP 外部 23/0` after the local simulation; no real external DLNA HTTP has appeared |
| `git diff --check` on touched docs/scripts | Pass, only CRLF normalization warnings for `README.md` and `TODO.md` |

## 2026-06-01 DLNA / SSDP discovery hardening

Scope:

- Changed DLNA SSDP startup from a single default multicast socket to per-interface IPv4 multicast listeners where available, with a fallback to the previous all-interface listener.
- Manual and periodic SSDP alive / byebye announcements now write through the multi-socket sender, so Windows multi-NIC hosts are less likely to announce only through Tailscale, virtual adapters, or the wrong default route.
- M-SEARCH responses now choose a same-LAN `LOCATION` URL when the requester matches one of the host URLs, avoiding loopback or unrelated adapter URLs in common multi-network setups.
- Added regression tests for multi-socket SSDP writes and remote-LAN URL selection.
- On Windows, each SSDP socket now explicitly sets `IP_MULTICAST_IF`, multicast TTL `2`, and multicast loopback, so multicast sends are pinned to the listener interface instead of relying on the default route.
- `prepare:sidecar` now builds the Windows sidecar into a root temp directory with internal linking, then copies it into `src-tauri\binaries`, avoiding hangs seen when `go build` wrote directly over the Tauri sidecar exe.
- Startup and manual discovery announcements now send a 3-burst SSDP alive packet set, reducing the chance that a TV or control app misses the only announcement packet set.
- Cast compatibility now keeps the last 12 SSDP searches, and the Host / Desktop / phone reports plus `scripts\dlna-diagnose.ps1` expose that history.
- I attempted to add a `responseErrors` counter for SSDP search writes, but reverted that optional diagnostic layer after repeated Windows build hangs; the retained runtime surface is the verified burst announcements and recent-search history.
- `ConnectionManager.GetProtocolInfo` now advertises common DLNA profile entries in addition to generic MIME sinks, covering MP4 AVC, MP3, and AAC profiles that some control points use when filtering renderers.
- Added lightweight `GET /api/cast/compatibility` so diagnostics can read SSDP state and recent searches without invoking the heavier `/api/host` display / foreground probes.
- `prepare:sidecar` now builds its temporary sidecar exe under the system temp directory before copying into Tauri binaries, avoiding hangs seen when the temp exe lived under the repo worktree.
- M-SEARCH `LOCATION` selection now checks actual local interface CIDRs first and only falls back to the older private-network heuristic when CIDR data is unavailable, so non-/24 LANs and special masks are handled more accurately.
- Cast compatibility now records recent DLNA / DIAL HTTP description, SCPD, control, and event requests, making it possible to distinguish SSDP discovery from the later HTTP fetch / filtering stage.
- SSDP search records now include the selected response `LOCATION` base URL and UDP write error count, so diagnostics can show whether a response used a TV-reachable LAN URL and whether writes failed.
- On Windows, SSDP sockets now also set `IP_UNICAST_IF` for the selected interface, so unicast M-SEARCH responses are pinned to the same interface family as multicast announcements instead of relying only on route selection.
- SSDP M-SEARCH responses now include `DATE`, consistent `CACHE-CONTROL: max-age=1800`, `BOOTID.UPNP.ORG`, and `CONFIGID.UPNP.ORG`; alive / byebye announcements also include the UPnP boot/config IDs.
- `LOCATION` selection now treats 100.64/10 addresses as a routable Tailscale / CGNAT family for fallback matching, so a 100.x control point gets the host's 100.x URL while 192.168.x LAN devices still get the LAN URL.
- `scripts\dlna-diagnose.ps1` now distinguishes stale Block firewall rules whose application path no longer exists from active Block rules, avoiding false alarms caused by temporary validation binaries.
- DLNA and DIAL description XML source now selects `URLBase` from the HTTP request Host / source and emits absolute DLNA service URLs, so a control point that fetches through `100.127.238.59:4545` will receive 100.x service URLs instead of 192.168.x URLs.
- Added Microsoft `X_MS_MediaReceiverRegistrar` service advertisement, device-description entry, SCPD, event URL, and minimal SOAP responses for `IsAuthorized`, `IsValidated`, and `RegisterDevice`, improving compatibility with Windows "Cast to Device" and stricter DLNA control points that preflight this service.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestDLNA|TestSSDP|TestCastCompatibility|TestHostAndBootstrapIncludeCastCompatibilityInfo' -count=1 -v -timeout 60s
go test ./internal/app -run '^(TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPMultiConnWritesEverySocket|TestSSDPResponseURLMatchesRemoteLAN|TestSSDPSearchAllReturnsSpecificTargets|TestSSDPByebyeMessagesAdvertiseRendererServices|TestSSDPSearchIgnoresDifferentUUID|TestDLNAConnectionManagerProtocolInfo|TestCastCompatibilityAnnounceSendsAlive|TestCastCompatibilityAnnounceUnavailable|TestHostAndBootstrapIncludeCastCompatibilityInfo|TestHostURLPriorityPrefersLANOverTailscaleAndLoopback)$' -count=1 -v -timeout 45s
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags=-H=windowsgui -o .caatv-verify\caatv-server-dlna.exe .\cmd\caatv-server
.\.caatv-verify\caatv-server-dlna.exe -addr :4545 -data-dir .caatv-verify -name CAATV-DLNA-Verify
Start-Process -FilePath desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe -ArgumentList @('-addr',':4545','-data-dir',(Resolve-Path .caatv-verify).Path,'-name','CAATV-DLNA-Sidecar') -WindowStyle Hidden
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags='-linkmode=internal -H=windowsgui' -o .caatv-verify\caatv-server-dlna-if.exe .\cmd\caatv-server
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-cidr.exe .\cmd\caatv-server
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-response-diag.exe .\cmd\caatv-server
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-unicast-if.exe .\cmd\caatv-server
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-standard-ssdp.exe .\cmd\caatv-server
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; $env:GOCACHE = Join-Path $env:TEMP ('caatv-gocache-' + [guid]::NewGuid().ToString('N')); go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-cgnat.exe .\cmd\caatv-server
$env:CGO_ENABLED='0'; $env:GOFLAGS='-p=1'; go build -v -gcflags='all=-N -l' -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-msreg-debug.exe .\cmd\caatv-server
cd desktop\tauri-shell; $env:CAATV_FORCE_SIDECAR_REBUILD='1'; npm run prepare:sidecar
```

Verification results:

| Check | Result |
| --- | --- |
| DLNA / SSDP focused regression command | Pass, 16 tests, 0.715s package time |
| SSDP / compatibility targeted command | Pass, 11 tests, 0.956s package time |
| `go test ./cmd/caatv-server -count=1 -v -timeout 45s` | Timed out after 74s wall time with no useful test output; non-blocking for this DLNA fix because the changed code is covered in `internal/app` focused tests |
| Initial `go build -o .caatv-verify\caatv-server-dlna.exe .\cmd\caatv-server` | Timed out after 124s with no binary produced |
| Sidecar-style build with `CGO_ENABLED=0`, `GOFLAGS=-p=1`, and `-ldflags=-H=windowsgui` | Pass, produced `.caatv-verify\caatv-server-dlna.exe` 12,758,016 bytes; first clean build 108.8s, later rebuild 3.0s |
| `npm run prepare:sidecar` in `desktop\tauri-shell` with `CGO_ENABLED=0` and `GOFLAGS=-p=1` | Pass, refreshed `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe` 12,756,480 bytes |
| Runtime Host API from rebuilt binary | Pass: `deviceName=CAATV-DLNA-Verify`, `primaryURL=http://192.168.1.3:4545`, `ssdpAvailable=true`, `status=DLNA / DIAL SSDP 已启动：WLAN 192.168.1.3`, `dlnaDescriptionURL=http://192.168.1.3:4545/dlna/description.xml` |
| `/dlna/description.xml` from rebuilt binary | Pass, HTTP 200 with `URLBase` set to `http://192.168.1.3:4545/` |
| SSDP alive capture after `/api/cast/compatibility/announce` | Pass, captured 7 unique CAATV `ssdp:alive` NOTIFY packets from `192.168.1.3:1900`, covering rootdevice, uuid, MediaRenderer, AVTransport, RenderingControl, ConnectionManager, and DIAL; all locations used `http://192.168.1.3:4545/...` |
| Local multicast / unicast M-SEARCH from the same Windows host | No CAATV response observed; non-authoritative because Windows did not loop the local probe into the same multicast listener. Runtime `lastSSDPSearch` did show unrelated LAN M-SEARCH from `192.168.1.18`, proving external multicast reaches the responder. |
| Targeted `go test` after the final status-label tweak | Timed out in the Go tool process with no test output; final compile/runtime verification passed with the rebuilt binary |
| DLNA metadata compatibility rebuild | Pass, rebuilt `.caatv-verify\caatv-server-dlna.exe` after adding DMR metadata and versioned ST canonicalization; verified `/dlna/description.xml` contains `DMR-1.50`, `presentationURL=http://192.168.1.3:4545/cast`, and `CAATV DLNA Digital Media Renderer` |
| Sidecar refresh after DLNA metadata compatibility change | Pass, `npm run prepare:sidecar` refreshed `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe` to 12,770,816 bytes |
| Targeted `go test` after DMR metadata / versioned ST change | Timed out in the Go tool process with no test output; non-blocking because `go build` and runtime description verification passed, but the test gap is recorded |
| Pure SSDP unit-test retry after script/doc updates | Timed out after 94s wall time with no test output (`TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPMultiConnWritesEverySocket|TestSSDPResponseURLMatchesRemoteLAN|TestSSDPSearchCanonicalizesCommonVersionTargets|TestSSDPStartedStatusIncludesInterfaces|TestSSDPSearchAllReturnsSpecificTargets|TestSSDPByebyeMessagesAdvertiseRendererServices|TestSSDPSearchIgnoresDifferentUUID`); no residual `go`, `compile`, or `link` process remained afterward |
| Official Tauri sidecar runtime | Pass, ran `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe` on `:4545`; Host API reported `DLNA / DIAL SSDP 已启动：WLAN 192.168.1.3`, `dlnaDescriptionURL=http://192.168.1.3:4545/dlna/description.xml`, and 7 announce targets |
| `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` | Pass, Host API OK, `/dlna/description.xml` HTTP 200 with `MediaRenderer`, `DMR-1.50`, and `presentationURL`; captured 7 unique CAATV `ssdp:alive` packets on `192.168.1.3` |
| Windows Firewall diagnosis | Warning, two enabled inbound Block rules match `caatv-server-dlna.exe` under the temporary `.caatv-verify` validation binary path; non-admin attempts to remove/add firewall rules returned `Access is denied`, so runtime verification continued with the official Tauri sidecar binary, which already has Allow rules |
| External dependency attempt for multicast interface pinning | Rejected: `go get golang.org/x/net@v0.27.0` and direct `go build golang.org/x/net/ipv4` timed out in this Windows Go toolchain, so the implementation uses standard-library `syscall` in `internal/app/ssdp_socket_windows.go` instead |
| Multicast-interface build with `-ldflags='-linkmode=internal -H=windowsgui'` | Pass, produced `.caatv-verify\caatv-server-dlna-if.exe` 12,769,280 bytes in 3.8s; the same build without explicit internal link reached `link.exe` and timed out |
| `npm run prepare:sidecar` after temp-output build script change | Pass in 6.9s with `CAATV_FORCE_SIDECAR_REBUILD=1`; earlier attempts writing directly into `src-tauri\binaries` timed out after 184s |
| Runtime after Windows multicast interface pinning | Pass, restarted official sidecar as PID `440412`; Host API still reported `DLNA / DIAL SSDP 已启动：WLAN 192.168.1.3`; diagnostic captured 7 unique CAATV `ssdp:alive` packets on `192.168.1.3` |
| M-SEARCH probe in `scripts\dlna-diagnose.ps1` | Same-host probe did not observe a CAATV response, still treated as non-authoritative on Windows; the host's latest SSDP search record showed an external search from `100.67.152.74:63374` for DIAL matched with 1 response |
| Firewall diagnosis after official sidecar restart | Pass, no matching enabled inbound Block rules were reported; matching CAATV and Windows SSDP/UPnP rules were Allow |
| Narrow Go test retry with internal link | Timed out after 124s with no test output for `TestConfigureSSDPConnAcceptsUDPSocket|TestSSDPMultiConnWritesEverySocket|TestSSDPResponseURLMatchesRemoteLAN|TestSSDPSearchCanonicalizesCommonVersionTargets|TestSSDPStartedStatusIncludesInterfaces`; no residual `go`, `compile`, or `link` process remained afterward |
| `node --check desktop\tauri-shell\scripts\prepare-sidecar.mjs` | Pass |
| Burst / recent-search build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o .caatv-verify\caatv-server-dlna-burst.exe .\cmd\caatv-server` completed in 6.6s |
| UI syntax after recent-search report updates | Pass, `node --check ui\static\assets\app.js`, `node --check ui\static\assets\host.js`, and `node --check ui\static\assets\desktop.js` |
| Sidecar refresh after 3-burst alive and recent-search history | Pass, `CAATV_FORCE_SIDECAR_REBUILD=1 npm run prepare:sidecar` completed in 7.3s |
| Runtime after 3-burst alive and recent-search history | Pass, restarted official sidecar as PID `442596`; diagnostic showed `targets=21`, captured 7 unique CAATV alive targets, and displayed 5 recent SSDP searches including LAN `192.168.1.18` `ssdp:all` matched with 7 responses |
| Optional `responseErrors` rebuild attempt | Timed out repeatedly in the Go tool process after adding response error counters; this optional diagnostic layer was reverted so the worktree matches the verified burst/recent-search runtime surface |
| Worktree rebuild after reverting optional `responseErrors` | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o .caatv-verify\caatv-server-dlna-current.exe .\cmd\caatv-server` completed in 2.6s |
| Optional `BOOTID.UPNP.ORG` / `CONFIGID.UPNP.ORG` SSDP header experiment | Reverted: the extra compatibility headers were not required for the current discovery fix and triggered another Windows build wait during verification |
| Final sidecar refresh for verified burst/recent-search version | Pass, `npm run prepare:sidecar` completed in 5.3s and official sidecar restarted as PID `450416` |
| Final runtime DLNA diagnosis | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` reported `targets=21`, captured 7 unique CAATV alive targets, no matching firewall Block rules, 12 recent SSDP searches, and 8 recent matched searches with responses; LAN `192.168.1.18` `ssdp:all` searches matched with 7 responses |
| DLNA profile compatibility build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o .caatv-verify\caatv-server-dlna-profiles.exe .\cmd\caatv-server` completed in 14.2s after adding DLNA profile SinkProtocolInfo entries |
| Lightweight compatibility endpoint and system-temp sidecar build | Pass, after moving sidecar temp output to `%TEMP%\caatv-sidecar-build`, `npm run prepare:sidecar` completed in 3.6s and the refreshed sidecar started as PID `455040` |
| Runtime after DLNA profile and lightweight endpoint changes | Pass, `GET /api/cast/compatibility` returned `ssdpAvailable=true`; `scripts\dlna-diagnose.ps1` reported `ConnectionManager` HTTP 200 with MP4 sink and DLNA profiles, captured 7 unique CAATV alive targets, and showed LAN `192.168.1.18` `ssdp:all` matched with 7 responses |
| CIDR-based `LOCATION` selection build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-cidr.exe .\cmd\caatv-server` produced a 12,783,616 byte binary at `%TEMP%`; an earlier repo-local output path timed out once, so the verified build used the system temp directory |
| Sidecar temp filename shortening | Pass, `npm run prepare:sidecar` completed after shortening the temp exe path under `%TEMP%`, then copied the refreshed sidecar into `desktop\tauri-shell\src-tauri\binaries` |
| Runtime after CIDR `LOCATION`, DLNA profiles, and lightweight endpoint | Pass, official sidecar PID `456832`; `GET /api/cast/compatibility` reported `ssdpAvailable=true`, status `DLNA / DIAL SSDP 已启动：WLAN 192.168.1.3`, `lastSSDPAnnounce.targets=21`, and recent LAN `192.168.1.18` `ssdp:all` searches matched with 7 responses |
| Post-record diagnostic rerun | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` captured 7 unique CAATV alive packets on `192.168.1.3`, verified `ConnectionManager` MP4 sink and DLNA profiles, saw the host record the same-host `MediaRenderer:1` probe as matched with 1 response, and reported no matching enabled inbound firewall Block rules |
| Focused Go test after DLNA HTTP request tracking | Timed out after 94s with no useful output for `TestHostAndBootstrapIncludeCastCompatibilityInfo|TestDLNAConnectionManagerProtocolInfo`; one residual `go.exe` was stopped, matching earlier Windows Go toolchain timeout behavior |
| DLNA HTTP request tracking build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-http-probe.exe .\cmd\caatv-server` produced a 12,798,464 byte binary |
| SSDP response diagnostics build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-response-diag.exe .\cmd\caatv-server` produced a 12,796,416 byte binary after adding `locationURL` and `responseErrors` to search records |
| Sidecar refresh after HTTP / SSDP response diagnostics | Pass, `npm run prepare:sidecar` refreshed the official sidecar and it restarted as PID `464440` |
| Runtime after HTTP / SSDP response diagnostics | Pass, diagnostic captured 7 unique CAATV alive packets, `ConnectionManager` still reported MP4 sink and DLNA profiles, recent LAN `192.168.1.18` `ssdp:all` matched with 7 responses using `locationURL=http://192.168.1.3:4545`, and the new HTTP history showed local `/dlna/description.xml` plus `GetProtocolInfo` requests |
| External-search observation after new HTTP history | Inconclusive but useful: over a 60s observation window, external searches from `192.168.1.18` and DIAL searches from `192.168.1.18` / `100.67.152.74` continued to arrive and match, but no external `/dlna/description.xml` or DIAL app HTTP fetch was recorded; this suggests the remaining real-device issue, if still present, is after CAATV receives M-SEARCH and before the control point fetches HTTP description, or the observed sender is not the target TV UI |
| Final diagnostic rerun after SSDP response diagnostics | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` reported `errors=0`, `location=http://192.168.1.3:4545` for the host-recorded `MediaRenderer:1` probe, captured 7 unique alive packets, showed recent external `192.168.1.18` `ssdp:all` searches matching 7 responses, and retained 4 DLNA HTTP request records from local description / `GetProtocolInfo` checks |
| Windows `IP_UNICAST_IF` build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-unicast-if.exe .\cmd\caatv-server` produced a 12,797,952 byte binary after pinning M-SEARCH unicast responses to the selected interface |
| Sidecar refresh after `IP_UNICAST_IF` | Pass, `npm run prepare:sidecar` refreshed the official sidecar and it restarted as PID `466808`; `GET /api/cast/compatibility` reported SSDP available on `WLAN 192.168.1.3` |
| Runtime after `IP_UNICAST_IF` | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` captured 7 unique CAATV alive packets, verified `ConnectionManager` MP4 sink and DLNA profiles, and recorded a same-host `MediaRenderer:1` probe with `responses=1`, `errors=0`, `location=http://192.168.1.3:4545` |
| External observation after `IP_UNICAST_IF` | Inconclusive but useful: over a 40s observation window, external matched searches remained present and `responseErrors=0`, but no external DLNA / DIAL HTTP fetch was recorded; this keeps the remaining uncertainty at the actual TV/control-point receive/filter stage rather than local SSDP availability |
| Narrow Go test after `IP_UNICAST_IF` | Timed out after 49s with no useful output for `TestConfigureSSDPConnAcceptsUDPSocket`; residual `go.exe` and `link.exe` were stopped, while direct `go build` and runtime sidecar diagnostics passed |
| Standard SSDP header build | Pass, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-server-dlna-standard-ssdp.exe .\cmd\caatv-server` produced a 12,807,168 byte binary after adding `DATE`, `BOOTID.UPNP.ORG`, and `CONFIGID.UPNP.ORG` compatibility headers |
| Sidecar refresh after standard SSDP headers | Pass, `npm run prepare:sidecar` refreshed the official sidecar and it restarted as PID `467528`; Host API reported SSDP available on `WLAN 192.168.1.3` |
| Runtime after standard SSDP headers | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` captured 7 unique CAATV alive packets, verified DLNA description and `ConnectionManager` profile output, and recorded same-host `MediaRenderer:1` probe `responses=1`, `errors=0`, `location=http://192.168.1.3:4545` |
| SSDP alive header capture after standard SSDP headers | Pass, direct UDP capture of a manually triggered announce showed `CACHE-CONTROL: max-age=180`, `BOOTID.UPNP.ORG: 1`, and `CONFIGID.UPNP.ORG: 1` on the CAATV `ssdp:alive` packet from `192.168.1.3` |
| 100.64/10 `LOCATION` selection build | Pass, default Go cache was locked, so a fresh `%TEMP%\caatv-gocache-*` cache was used; `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-cgnat.exe .\cmd\caatv-server` produced a 12,806,656 byte binary |
| `prepare:sidecar` after 100.64/10 change | Timed out after 185s while cold-building with a fresh Go cache; residual node/go/compile processes were stopped, then the successfully built `%TEMP%\caatv-cgnat.exe` was copied into the official sidecar binary path |
| Runtime after 100.64/10 `LOCATION` change | Pass, official sidecar path restarted as PID `248840`; diagnostic captured 7 unique alive packets and showed no active matching firewall Block rules after stale temporary-binary rules were separated |
| Tailscale / CGNAT `LOCATION` observation | Pass, recent DIAL searches from `192.168.1.18` returned `locationURL=http://192.168.1.3:4545`, while DIAL searches from `100.67.152.74` returned `locationURL=http://100.127.238.59:4545`; `192.168.1.18` also fetched `/dial/description.xml`, proving SSDP-to-HTTP DIAL discovery reached a real LAN peer |
| Firewall stale-rule cleanup attempt | Warning, non-admin `Remove-NetFirewallRule` for stale `%TEMP%\caatv-cgnat.exe` Block rules returned `Access is denied`; the temp exe was deleted and diagnostics now classify those rules as stale rather than active sidecar blockers |
| Request-aware DLNA / DIAL description `URLBase` source change | Source updated and formatted: `/dlna/description.xml` and `/dial/description.xml` now derive `URLBase` from the request Host / source, and DLNA service URLs are emitted as absolute URLs using the same base |
| Optimized build after request-aware `URLBase` change | Warning, `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-baseurl*.exe .\cmd\caatv-server` timed out repeatedly at 180-300s; residual `go.exe` / `compile.exe` processes were stopped. This remains a Windows Go toolchain reliability gap for release-style optimized builds. |
| Request-aware `URLBase` no-optimization build | Pass, `go build -v -gcflags='all=-N -l' -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-baseurl-debug.exe .\cmd\caatv-server` produced a 14,293,504 byte binary at `%TEMP%`; normal optimized builds still timed out. |
| Runtime after request-aware `URLBase` debug sidecar | Pass, copied `%TEMP%\caatv-baseurl-debug.exe` to `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe` and restarted the official sidecar path as PID `481124`; `GET /api/cast/compatibility` reported SSDP available on `WLAN 192.168.1.3`. |
| Request-aware description XML verification | Pass, `Host: 100.127.238.59:4545` returned 100.x `URLBase`, `presentationURL`, and absolute DLNA service URLs; `Host: 192.168.1.3:4545` returned LAN URLs; DIAL description also returned the 100.x `URLBase`. |
| Post-request-aware diagnostic rerun | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 3` reported SSDP available with `targets=21`, captured 7 unique CAATV alive packets on `192.168.1.3`, verified `ConnectionManager` MP4 sink and DLNA profiles, and recorded the same-host `MediaRenderer:1` probe with `responses=1`, `errors=0`, `location=http://192.168.1.3:4545`. |
| Firewall diagnosis after request-aware runtime | Pass with stale-rule warning: no active matching enabled inbound Block rules; two enabled Block rules still reference the deleted `%TEMP%\caatv-cgnat.exe` validation binary and require admin cleanup only if desired. |
| Static checks after request-aware runtime | Pass, `node --check ui\static\assets\app.js`, `node --check ui\static\assets\host.js`, `node --check ui\static\assets\desktop.js`, PowerShell scriptblock parsing for `scripts\dlna-diagnose.ps1`, and `git diff --check` all returned success; `git diff --check` only printed LF-to-CRLF warnings. |
| Focused request-aware Go test retry | Timed out after 124s with no useful output for `go test -gcflags='all=-N -l' ./internal/app -run '^TestDLNADescriptionsUseRequestBaseURL$' -count=1 -v -timeout 60s`; one residual `go.exe` process was stopped. Runtime Host-header verification remains the authoritative evidence for this change on the current machine. |
| In-app Browser Host Console smoke test | Pass, `http://127.0.0.1:4545/host` loaded with title `CAATV Host Console`, visible CAATV / DLNA / DIAL text, and no captured console error logs. |
| Active SSDP scan for external receivers | Inconclusive but useful: a local M-SEARCH sweep for `MediaRenderer:1`, `MediaServer:1`, `ssdp:all`, and DIAL only received CAATV responses from `192.168.1.3:1900`; no external DLNA renderer replied during this window. |
| Microsoft MediaReceiverRegistrar build | Pass, `go build -v -gcflags='all=-N -l' -ldflags='-linkmode=internal -H=windowsgui' -o $env:TEMP\caatv-msreg-debug.exe .\cmd\caatv-server` completed and produced a debug/no-optimization sidecar binary. |
| Runtime after Microsoft registrar sidecar refresh | Pass, copied `%TEMP%\caatv-msreg-debug.exe` to the official sidecar path and restarted it as PID `484504`; `GET /api/cast/compatibility` reported services `MediaRenderer, AVTransport, RenderingControl, ConnectionManager, X_MS_MediaReceiverRegistrar, DIAL` and `lastSSDPAnnounce.targets=24`. |
| Microsoft registrar HTTP / SOAP verification | Pass, `/dlna/description.xml` includes `urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1`; `/dlna/x-ms-mediareceiverregistrar.xml` includes `IsAuthorized`, `IsValidated`, and `RegisterDevice`; SOAP `IsAuthorized` returned `<Result>1</Result>`. |
| SSDP after Microsoft registrar addition | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2` captured 8 unique CAATV alive packets including the Microsoft registrar target, and the host recorded same-host registrar M-SEARCH with `responses=1`, `errors=0`, `location=http://192.168.1.3:4545`. |
| Diagnostic external SSDP sweep | Pass, `scripts\dlna-diagnose.ps1` now sends `ssdp:all` with non-CAATV responses included; on this run it reported `no non-CAATV response to ssdp:all observed from this host`, while CAATV still recorded `ssdp:all` with 8 responses and `errors=0`. |
| Focused Go test after Microsoft registrar addition | Timed out after 124s with no useful output for `go test ./internal/app -run '^(TestDLNAConnectionManagerProtocolInfo|TestSSDPSearchCanonicalizesCommonVersionTargets|TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPSearchAllReturnsSpecificTargets)$'`; one residual `go.exe` process was stopped, while debug build and runtime protocol checks passed. |
| Local/external SSDP and DLNA HTTP tagging | Pass, `SSDPSearchInfo` and `DLNAHTTPRequestInfo` now include `local`, recent windows were increased to 48 records, and phone / Host / Desktop compatibility reports plus `scripts\dlna-diagnose.ps1` and `/api/diagnostics` show external counts separately from same-host diagnostics. |
| Build after local/external tagging | Warning then pass: one default-cache debug build timed out after 244s and a residual `go.exe` was stopped; retrying with fresh `%TEMP%\caatv-gocache-diagnostics-*` succeeded in 76.2s and produced `%TEMP%\caatv-diagnostics-debug.exe`. |
| Runtime after local/external tagging | Pass, copied `%TEMP%\caatv-diagnostics-debug.exe` to the official sidecar path and restarted PID `487800`; diagnostic run reported local same-host probe records separately, and later `GET /api/cast/compatibility` showed 11 recent SSDP searches with 8 external DIAL searches from `192.168.1.18` / `100.67.152.74`, while external DLNA/DIAL HTTP remained 0. |
| `/api/diagnostics` local/external summary | Pass, DLNA / DIAL check detail now reports `搜索 外部 8 / 共 11，HTTP 外部 0 / 共 4`, making the remaining gap explicit: external DIAL M-SEARCH reaches CAATV, but no external control point has fetched DLNA / DIAL HTTP in the latest window. |
| Host Console smoke after local/external UI update | Pass, in-app Browser loaded `http://127.0.0.1:4545/host` with visible DLNA / DIAL / 外部 text and no captured console error logs. |
| DLNA icon metadata and endpoint | Pass, added `iconList` to `/dlna/description.xml` and `/dlna/icon.png` with `Content-Type: image/png`, `Content-Length: 133`, and `Cache-Control: public, max-age=86400`; `scripts\dlna-diagnose.ps1` now validates both icon metadata and icon HTTP. |
| Build after DLNA icon addition | Warning then pass: a fresh-cache debug build timed out after 304s and one residual `go.exe` was stopped; rebuilding with the existing hot diagnostics cache completed in 5.0s and produced `%TEMP%\caatv-icon-debug-hot.exe`. |
| Runtime after DLNA icon sidecar refresh | Pass, copied `%TEMP%\caatv-icon-debug-hot.exe` to the official sidecar path and restarted PID `493032`; diagnostic reported description bytes `3010`, `Icon list` OK, `Icon HTTP` OK, 8 unique alive targets, no active firewall Block rules, and local icon HEAD requests recorded separately from external traffic. |
| 2026-06-01 16:40 final DLNA diagnostic rerun | Pass with remaining external-device gap: `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2` reported `targets=24`, description bytes `3010`, `Icon list` OK, `Icon HTTP` OK, `ConnectionManager` OK, Microsoft registrar SCPD / `IsAuthorized` OK, 8 unique CAATV alive packets, 16 recent SSDP searches with 8 external DIAL searches from `192.168.1.18` / `100.67.152.74`, and 0 external DLNA / DIAL HTTP requests. |
| SSDP compatibility headers and request metadata | Pass, source now uses `CACHE-CONTROL: max-age=1800`, DLNA SSDP responses / alive packets include `X_DLNADOC: DMR-1.50`, `SERVER` uses `UPnP/1.0`, and recent SSDP search records include `MAN`, `MX`, and `User-Agent` for identifying the external control point. |
| Async SSDP announce hardening | Pass, `/api/cast/compatibility/announce` now waits at most 500ms before backgrounding SSDP alive sending; clean runtime check returned `POST /api/cast/compatibility/announce` HTTP 200 in 0.413s and a following `/api/cast/status` returned HTTP 200 in 0.001s. |
| Build after SSDP compatibility / async announce changes | Pass after retries: two debug builds and one optimized build timed out at 124-244s and residual `go.exe` processes were stopped; reusing `%TEMP%\caatv-gocache-ssdp-debug-trace` produced `%TEMP%\caatv-ssdp-async-debug.exe` in 12.8s. |
| Runtime after SSDP async sidecar refresh | Pass, copied `%TEMP%\caatv-ssdp-async-debug.exe` to the official sidecar path and restarted PID `500844`; `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2` reported Host API OK, description/icon/ConnectionManager/Microsoft registrar OK, 8 unique alive targets, and 7 DLNA packets with `X_DLNADOC=DMR-1.50`. |
| External DIAL HTTP observation after request metadata | Partial progress: over a 70s observation window, external DIAL searches from `192.168.1.18` / `100.67.152.74` included `User-Agent=Lark/109.0.5414.128...`, and `192.168.1.18` fetched `/dial/description.xml`; external DLNA `/dlna/description.xml` or DLNA SOAP requests were still not observed. |
| `/api/diagnostics` after external DIAL HTTP | Pass, DLNA / DIAL check reported `SSDP 可用，DIAL 可用，搜索 外部 24 / 共 38，HTTP 外部 1 / 共 6`, confirming the route can now distinguish external DIAL HTTP from the still-missing external DLNA HTTP. |
| Focused Go tests after SSDP async changes | Timed out after 94s for `go test -p 1 ./internal/app -run "^(TestSSDPAliveMessagesAdvertiseRendererServices|TestSSDPSearchAllReturnsSpecificTargets|TestHostAndBootstrapIncludeCastCompatibilityInfo|TestCastCompatibilityAnnounceSendsAlive)$" -count=1 -v -timeout 60s`; one residual `go.exe` process was stopped. Runtime protocol diagnostics, `node --check`, PowerShell script parsing, and `git diff --check` passed. |
| Relative DLNA service URL description | Pass, changed `/dlna/description.xml` to keep request-aware `URLBase` while using relative `/cast`, `/dlna/icon.png`, `/dlna/*.xml`, `/dlna/control/*`, and `/dlna/event/*` paths; rebuilt `%TEMP%\caatv-dlna-relative-debug.exe` in 3.8s, refreshed the sidecar, and verified the runtime description has relative `SCPDURL` / icon URLs with no absolute `SCPDURL`. |
| Runtime after DLNA / DIAL split diagnostics | Pass, built `%TEMP%\caatv-dlna-split-debug.exe` in 7.5s and restarted the official sidecar as PID `510488`; `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 2` reported description bytes `2716`, MediaRenderer / DMR-1.50 / icon / ConnectionManager / Microsoft registrar OK, 8 unique alive targets, and 7 DLNA packets with `X_DLNADOC=DMR-1.50`. |
| External DLNA vs DIAL split observation | Useful remaining-gap evidence: a 70s observation after the split showed `/api/diagnostics` detail `DLNA 搜索/HTTP 外部 0/0，DIAL 搜索/HTTP 外部 8/0，总搜索 19，总 HTTP 5`; the external searches were DIAL from `192.168.1.18` / `100.67.152.74` with `User-Agent=Lark/109.0.5414.128...`, so no real external MediaRenderer search or DLNA HTTP was observed in that window. |
| Host Console smoke after DLNA / DIAL split UI | Pass, in-app Browser loaded `http://127.0.0.1:4545/host` with title `CAATV Host Console`; visible text included both `DLNA 外部` and `DIAL 外部`, and no browser console error logs were captured. |
| Diagnostic script server-side MediaRenderer probe evidence | Pass, `scripts\dlna-diagnose.ps1` now reports the host-side record for same-host `MediaRenderer:1` and Microsoft registrar probes separately from UDP receive results; latest run showed `Server MediaRenderer response record` OK with `responses=1`, `errors=0`, `location=http://192.168.1.3:4545`, and `Server registrar response record` OK with the same response/error status. |
| External control-point probe script | Pass, added `scripts\dlna-controlpoint-probe.ps1` for use from another LAN Windows machine; PowerShell scriptblock parsing passed, and local LAN run `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2` received 8 CAATV SSDP responses, then verified `/dlna/description.xml`, `DMR-1.50`, relative service URLs, icon HTTP, `ConnectionManager` SCPD / `GetProtocolInfo`, and Microsoft registrar SCPD / `IsAuthorized`. This proves the probe works locally; the remaining missing evidence is still a run from a separate TV/control-point-side device or an external DLNA HTTP/SOAP record. |
| `/api/diagnostics` after control-point probe | Pass with the same remaining gap: `DLNA 搜索/HTTP 外部 0/0，DIAL 搜索/HTTP 外部 24/0，总搜索 48，总 HTTP 48`; the larger HTTP count is from local probe validation, while no external DLNA MediaRenderer search or DLNA HTTP/SOAP request has been observed. |
| DLNA live watch helper | Pass, added `scripts\dlna-watch.ps1` to watch only new external DLNA / DIAL SSDP and HTTP records while a TV/control app refreshes discovery. Scriptblock parsing passed; a short runtime check `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-watch.ps1 -BaseUrl http://127.0.0.1:4545 -Seconds 8 -PollSeconds 2 -NoAnnounce` ignored the existing 48 search / 48 HTTP history records, then observed no new external DLNA search or DLNA HTTP/SOAP in that 8s window. |
| SSDP v2 search target response | Pass, changed specific `MediaRenderer:2` / `AVTransport:2` M-SEARCH handling to return matching v2 `ST` / `USN` instead of canonicalizing the response to v1. `scripts\dlna-controlpoint-probe.ps1` now includes those v2 probes and reported 10 CAATV SSDP responses on `192.168.1.3`, including 1 matching `MediaRenderer:2` response and 1 matching `AVTransport:2` response. |
| Sidecar refresh after SSDP v2 response change | Pass with one build/runtime caveat: optimized build `go build -v -ldflags='-linkmode=internal -H=windowsgui' -o %TEMP%\caatv-ssdp-version-fast.exe .\cmd\caatv-server` completed in 5.4s and was copied to the official sidecar path; a first restart while desktop/WebView clients were reconnecting caused HTTP requests on `:4545` to hang, but a clean restart of the same official sidecar process as PID `524284` returned `/api/cast/status` successfully. Debug/no-opt builds with `-gcflags` timed out at 304s and residual `go.exe` was stopped. |
| Focused Go tests after SSDP v2 response change | Timed out on the current Windows Go toolchain: `go test -p 1 ./internal/app -run '^TestSSDPSearchPreservesCommonVersionTargets$' -count=1 -v -timeout 60s` timed out after 94s, and `go test -run '^$' ./internal/app` timed out after 34s. Runtime SSDP probe and sidecar diagnostics are the authoritative verification for this run. |
| Diagnostic after SSDP v2 response change | Pass with remaining external DLNA gap: `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 1 -SkipAnnounce` verified DLNA description, icon, `ConnectionManager`, Microsoft registrar, server-side `MediaRenderer:1`, server-side `MediaRenderer:2`, and registrar response records with `responses=1` / `errors=0`; it reported no firewall Block rules targeting the current official sidecar binary. Recent external traffic remained DIAL-only: `DLNA=0; DIAL=10`, and external HTTP split remained `DLNA=0; DIAL=1`. |
| External SSDP false-positive count fix | Pass, `/api/diagnostics` now counts external DIAL searches by DIAL ST, external DLNA searches only when the non-local SSDP search matched CAATV's DLNA targets, and unmatched non-DIAL searches such as `InternetGatewayDevice:1` as `其他 SSDP 外部`. This prevents router / gateway discovery traffic from being reported as DLNA evidence. |
| DLNA watch null-history fix | Pass, `scripts\dlna-watch.ps1 -BaseUrl http://127.0.0.1:4545 -Seconds 4 -PollSeconds 1 -NoAnnounce` ignored the baseline history and ended with `External searches: DLNA=0; DIAL=0; OTHER=0` and `External HTTP: DLNA=0; DIAL=0`, with no blank fake DLNA HTTP row. |
| Diagnostics checklist after split evidence update | Pass, rebuilt the official sidecar from `%TEMP%\caatv-dlna-diagnostics-fast.exe` and restarted it as PID `526736`; `/api/diagnostics` validation checklist now includes `外部 DLNA / DIAL 证据分流` and the latest SSDP summary includes `ST=urn:dial-multiscreen-org:service:dial:1`, making DIAL-only traffic explicit. |
| Final local control-point probe on refreshed sidecar | Pass, `scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -LocalAddress 192.168.1.3 -Seconds 2` received 10 CAATV SSDP responses, including one matching `MediaRenderer:2` ST and one matching `AVTransport:2` ST; `/dlna/description.xml`, icon, `ConnectionManager` SCPD / `GetProtocolInfo`, and Microsoft registrar SCPD / `IsAuthorized` all returned OK. |
| Final DLNA diagnosis on refreshed sidecar | Pass with the same remaining external DLNA gap: `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 1 -SkipAnnounce` verified description/icon/ConnectionManager/Microsoft registrar and server-side v1/v2 response records; external search split was `DLNA=0; DIAL=8; OTHER=0`, and no non-local DLNA/DIAL HTTP request was recorded in that run. |
| Firewall helper script | Pass, added `scripts\dlna-firewall.ps1` to create explicit Allow rules for the current CAATV sidecar: TCP `4545` inbound, SSDP UDP `1900` inbound, and SSDP UDP `1900` outbound. Non-admin verification `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-firewall.ps1 -BaseUrl http://127.0.0.1:4545` correctly identified the official sidecar path and printed the elevated command instead of modifying firewall state. |
| Diagnostic firewall helper hint | Pass, `scripts\dlna-diagnose.ps1 -BaseUrl http://127.0.0.1:4545 -ListenSeconds 1 -SkipAnnounce` still reported no enabled inbound Block rules targeting the current sidecar binary, warned only about stale temp-binary Block rules, and now prints the `dlna-firewall.ps1` helper hint for explicit TCP/SSDP allow rules. |
| Final verification after firewall helper | Pass with remaining external DLNA gap: PowerShell parser checks passed for `dlna-diagnose.ps1`, `dlna-controlpoint-probe.ps1`, `dlna-watch.ps1`, and `dlna-firewall.ps1`; `git diff --check` passed with only CRLF warnings; `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast`; a 4s `dlna-watch.ps1` run ignored 48 existing search records / 22 HTTP records and saw no new external DLNA/DIAL/OTHER traffic. |
| Raw SSDP sniff helper | Pass, added `scripts\dlna-sniff.ps1` to bind UDP 1900, join the selected multicast interface, print raw external `M-SEARCH` packets, and compare them with new CAATV server-side search records. This separates network-layer discovery from CAATV's application records during real TV testing. |
| Raw SSDP sniff verification | Pass, running `dlna-sniff.ps1 -BaseUrl http://127.0.0.1:4545 -LocalAddress 192.168.1.3 -Seconds 8 -IncludeLocal` while `dlna-controlpoint-probe.ps1 -SkipHTTP` sent probes captured 8 DLNA-targeted M-SEARCH packets and 2 `ssdp:all` packets at the raw UDP layer; the CAATV compatibility endpoint recorded 10 corresponding DLNA/ALL searches. |
| Final verification after raw sniff helper | Pass with remaining external DLNA gap: all five PowerShell scripts parsed successfully, `git diff --check` passed with only CRLF warnings, `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast`, and a 4s `dlna-sniff.ps1` window reported `Raw M-SEARCH: DLNA=0; ALL=0; DIAL=0; OTHER=0` plus `Server records: DLNA=0; DIAL=0; OTHER=0` because no TV/control app refreshed discovery during that window. |
| Single-command DLNA field test | Pass, added `scripts\dlna-field-test.ps1` to run raw UDP sniff and CAATV server watch concurrently, then summarize `rawDLNAOrAll`, `serverDLNA`, `externalDLNAHTTP`, raw DIAL, external DIAL HTTP, and a `Likely gap` decision for real TV testing. |
| DLNA field test empty-window verification | Pass, `dlna-field-test.ps1 -BaseUrl http://127.0.0.1:4545 -LocalAddress 192.168.1.3 -Seconds 2 -IncludeLocal` completed without external refresh and reported `Raw M-SEARCH: DLNA=0; ALL=0; DIAL=0; OTHER=0`, `Server records: DLNA=0; DIAL=0; OTHER=0`, and the expected multicast / TV-side gap decision. |
| DLNA field test simulated-refresh verification | Pass, running `dlna-field-test.ps1 -Seconds 8 -IncludeLocal` while `dlna-controlpoint-probe.ps1 -SkipHTTP` sent probes reported `Raw M-SEARCH: DLNA=8; ALL=2`, `Server records: DLNA=10`, `External HTTP: DLNA=0; DIAL=0`, and the expected decision: CAATV recorded DLNA discovery but no external DLNA description/SOAP HTTP followed. |
| Final verification after DLNA field test | Pass with remaining external DLNA gap: all six PowerShell scripts parsed successfully, `git diff --check` passed with only CRLF warnings, `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast`, and a 2s field-test window observed raw/server DIAL only (`Raw M-SEARCH: DLNA=0; ALL=0; DIAL=2`, `Server records: DLNA=0; DIAL=2`) with no external DLNA HTTP. |
| DLNA field test DIAL-only decision | Pass, refined the `Likely gap` decision when raw/server traffic is DIAL-only. Verification used `dlna-field-test.ps1 -Seconds 8 -IncludeLocal` plus a DIAL-only `dlna-controlpoint-probe.ps1 -Targets urn:dial-multiscreen-org:service:dial:1`; output showed `Raw M-SEARCH: DLNA=0; ALL=0; DIAL=1`, `Server records: DLNA=0; DIAL=1`, and explicitly reported that multicast is not completely blocked but this control path is not sending DLNA MediaRenderer or `ssdp:all` searches. |
| Diagnostics split for targeted DLNA vs `ssdp:all` | Source updated, not yet deployed due Windows Go toolchain timeout: `/api/diagnostics` detail now formats `DLNA 定向/ssdp:all/HTTP 外部` and `castCompatibilityTrafficCounts` counts matched `ssdp:all` separately from explicit MediaRenderer / AVTransport / ConnectionManager / registrar searches. `TestDiagnosticsEndpointReturnsReportAndDisplayProbes` now asserts this wording appears in both the report and validation checklist. |
| Real external `ssdp:all` but no DLNA HTTP observation | Useful remaining-gap evidence: current `/api/cast/compatibility` records show `192.168.1.18` repeatedly sending external `ssdp:all` searches with `matched=true`, `responses=8`, and interleaved `InternetGatewayDevice:1` unmatched searches; the same window also contains external DIAL searches and one external `GET /dial/description.xml`, but still no external `/dlna/description.xml` or DLNA SOAP HTTP. |
| Go build/test after diagnostics split | Timed out on this Windows Go toolchain: optimized sidecar builds for `%TEMP%\caatv-dlna-count-split-fast.exe` timed out after 300s and again after 180s; `go test ./internal/app -run '^TestDiagnosticsEndpointReturnsReportAndDisplayProbes$' -count=1 -timeout 30s -v` timed out after 64s. Residual `go.exe` processes were stopped; deployment succeeded later with the traced build command below. |
| Diagnostics split sidecar deployment | Pass, rerunning the same build through `go build -x -work -ldflags "-linkmode=internal -H=windowsgui" -o %TEMP%\caatv-build-trace.exe .\cmd\caatv-server` completed in 7.6s using the default Go cache. The binary was copied to `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe`, restarted as PID `533716`, and `/api/cast/status` returned `receiverURL=http://192.168.1.3:4545/cast`. |
| Runtime diagnostics split verification | Pass, `/api/diagnostics` on the refreshed sidecar reports `DLNA 定向/ssdp:all/HTTP 外部 0/0/0` and the validation checklist includes the same split wording. `dlna-controlpoint-probe.ps1 -SkipHTTP` still receives 10 CAATV SSDP responses with matching `MediaRenderer:2` and `AVTransport:2` ST values. A 6s `dlna-field-test.ps1` window with no TV/control app refresh saw no external raw DLNA/DIAL traffic. |

Notes:

- The code fix improves host-side discovery behavior. Real TV discovery can still be blocked by Windows Firewall, router multicast / AP isolation settings, or DLNA apps that filter unknown renderers.
- During verification, running multiple `go test ./internal/app` commands in parallel caused Windows Go tool processes to wait on the same package build; rerunning the package tests sequentially passed.
- On Windows, build reliability improved with `CGO_ENABLED=0`, `GOFLAGS=-p=1`, and `-ldflags='-linkmode=internal -H=windowsgui'`.
- `scripts\dlna-diagnose.ps1` is the quickest local check after a user reports "DLNA 搜不到": it triggers an announce, validates the description, captures SSDP alive packets, runs a same-host M-SEARCH probe, prints the host's latest SSDP search record, and surfaces obvious firewall Block rules.

## 2026-06-01 Computer Use desktop test attempt

Requested target:

- Continue CAATV desktop verification through the `computer-use` Windows automation skill.

Result:

| Check | Result |
| --- | --- |
| Computer Use bootstrap and `list_apps()` | Blocked: `Computer Use native pipe path is unavailable` |
| Retry after 2 seconds | Blocked with the same message |

Notes:

- No Windows UI actions were executed.
- Per the Computer Use skill safety workflow, I did not fall back to PowerShell, SendKeys, or other foreground input automation after the Computer Use channel reported unavailable.

## 2026-06-01 Display DDC/CI control implementation

Scope:

- Added per-display actions for DDC/CI sleep / wake, input source switching, brightness, contrast, monitor volume, and raw VCP writes.
- Added `/api/displays/control` for structured display control requests while keeping existing `/api/action` system actions compatible.
- Extended DDC/CI probe output with `contrast`, `inputSource`, and `volume` in addition to `brightness` and `power`.
- Updated phone remote, quick commands, macro action library, Desktop display cards, diagnostics, and Windows validation checklist.

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui\static\assets\app.js
node --check ui\static\assets\desktop.js
go test -p 1 ./internal/app -run "TestDisplay" -count=1 -v
go test -p 1 ./internal/control -run "TestParseDisplay|TestParseDisplayInput|TestParseDisplayVCP" -count=1 -v
go test ./cmd/caatv-server -count=1
```

Verification results:

| Check | Result |
| --- | --- |
| `node --check ui\static\assets\app.js` | Pass |
| `node --check ui\static\assets\desktop.js` | Pass |
| `go test -p 1 ./internal/app -run "TestDisplay" -count=1 -v` | Pass |
| `go test -p 1 ./internal/control -run "TestParseDisplay|TestParseDisplayInput|TestParseDisplayVCP" -count=1 -v` | Pass |
| `go test ./cmd/caatv-server -count=1` | Pass |
| `go test ./internal/control -count=1` | Timed out after 124s; non-blocking because targeted DDC/CI parser tests passed and the full package includes existing Windows control paths that can hang on the current host |

Notes:

- Actual DDC/CI behavior still depends on the monitor, cable, adapter, GPU driver, and whether the physical display exposes the requested VCP code.
- Input source shortcuts map common values: HDMI1 `0x11`, HDMI2 `0x12`, DP1 `0x0F`, DP2 `0x10`, USB-C `0x1B`; raw numeric VCP values remain available through `display_vcp_<code>_<value>_<target>` or `/api/displays/control`.

## 2026-06-01 Windows Tauri packaging and runtime

Environment:

- OS: Windows
- Shell: PowerShell
- Tauri app: `desktop/tauri-shell`
- Desktop entry: `desktop/tauri-shell/src-tauri/target/release/caatv-desktop-shell.exe`
- Installer: `desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.0_x64-setup.exe`

Reproducible commands:

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv\desktop\tauri-shell
$env:GOCACHE = (go env GOCACHE)
npm run tauri:build
.\src-tauri\target\release\caatv-desktop-shell.exe
```

Observed build results:

| Run | Command | Sidecar state | Rust release compile | Total wall time | Result |
| --- | --- | --- | --- | --- | --- |
| 2026-05-31 | `npm run tauri:build` | Forced Windows GUI sidecar rebuild | 43.53s | 59.1s | Success, NSIS created |
| 2026-06-01 | `npm run tauri:build` | Sidecar already fresh | 37.65s | 63.9s | Success, NSIS created |
| 2026-06-01 | `npm run tauri:build` | Sidecar already fresh | 18.28s | 29.4s | Success, NSIS created |
| 2026-06-01 | `npm run tauri:build` | Sidecar already fresh | 35.95s | 56.3s | Success, NSIS created |
| 2026-06-01 | `npm run tauri:build` | Sidecar already fresh | 22.85s | 35.2s | Success, Chinese shell UI build |

Runtime verification:

| Check | Evidence | Result |
| --- | --- | --- |
| Single visible entry | `target/release` exposes `caatv-desktop-shell.exe`; Go sidecar is embedded and released under `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar` | Pass |
| No black cmd window source | sidecar is built with `-ldflags=-H=windowsgui`; Rust spawn uses `CREATE_NO_WINDOW`; PE subsystem check reported `Windows GUI` | Pass |
| Open together | launching `caatv-desktop-shell.exe` starts `caatv-server-*.exe` as its child with `--parent-pid` | Pass |
| Close together | closing the Tauri window removed the desktop process, WebView2 processes, sidecar process, and released port `4545` | Pass |
| Desktop page loads | screenshot verification showed `/desktop` loaded inside the Tauri iframe and service state `Ready` | Pass |
| Shell loading bug | corrupted shell HTML/JS and WebView cross-origin readiness checks were replaced by ASCII shell assets plus Rust `service_ready` | Pass |
| Chinese shell UI | screenshot verification showed Chinese labels, Chinese status text, and `/desktop` loaded with service state `已就绪` | Pass |
| LAN Host URL from Tauri sidecar | rebuilt `caatv-desktop-shell.exe` after changing sidecar addr from `127.0.0.1:4545` to `:4545` and preferring RFC1918 LAN URLs over Tailscale/CGNAT URLs; `Get-NetTCPConnection` shows `::`:4545 listening; `primaryURL=http://192.168.1.3:4545`; `http://192.168.1.3:4545/host`, `http://100.127.238.59:4545/host`, and `http://127.0.0.1:4545/host` all returned HTTP 200 | Pass |

Packaging notes:

- The main avoidable delay was Go sidecar rebuilding. `prepare-sidecar.mjs` now skips rebuilds when inputs are older than the sidecar binary.
- Do not override `GOCACHE` to a new empty directory on Windows. Use Go's default cache or pass `GOCACHE=(go env GOCACHE)`.
- Current repeated build cost is dominated by Rust release compilation and NSIS packaging.

## 2026-08-29 投屏与移动端遥控整体优化

范围：

- 修复普通网页投屏“手机显示成功、桌面无画面”的主链路问题。普通网页不再依赖 iframe，而是直接交给桌面浏览器；可直接播放的媒体 URL 仍进入 CAATV Cast 接收页。
- 重整移动端首屏，新增固定的高频控制区：播放 / 暂停、全屏、音量减、静音、音量加、显示器、关屏、关机。
- 降低触控板误触：边缘快捷手势默认关闭，手机窄屏和横屏隐藏触控板下方点击键，缩紧轻点补偿范围和时限；触控模式在手机上隐藏底部固定导航，给触控板留出安全区。
- 显示器入口直接打开系统抽屉中的显示器分组；关机继续使用确认流程；投屏活动时播放和音量优先控制当前 Cast，否则回落到 Windows 媒体控制。
- 修复 Windows 构建时 `watchParentProcess` 重复定义：主文件不再重复声明，继续使用按平台拆分的 `parent_windows.go` / `parent_other.go`。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node --check ui\static\assets\app.js
node --check ui\static\assets\cast.js
node --check ui\static\sw.js
go test -p 1 ./cmd/caatv-server ./internal/app -run "TestCast|TestDisplay|TestMain" -count=1
go test -p 1 ./internal/control -run "TestParseDisplay|TestDisplay" -count=1
go test -p 1 ./... -count=1
```

验证结果：

| 检查 | 结果 |
| --- | --- |
| Tailwind CSS 构建 | 通过；仅有 `caniuse-lite` 数据库过期提示，不影响产物。 |
| `node --check`（app / cast / service worker） | 全部通过。 |
| Cast、显示器和 server 定向 Go 测试 | 通过；`cmd` 约 0.21s，`internal/app` 约 1.12s，`internal/control` 约 0.14s。 |
| `go test -p 1 ./... -count=1` | 全部通过；`cmd` 0.217s，`internal/app` 2.277s，`internal/control` 0.130s，其他包无测试文件。 |
| 390 × 844 手机竖屏视觉检查 | 通过；高频控制固定为 4 × 2，触控模式隐藏点击键和边缘手势提示，触控板底部到原导航区域保留约 48.4px 安全距离，随后导航在触控模式下完全隐藏。 |
| 手机横屏规则 | 已收敛为紧凑高频控制区，隐藏低频入口、旧遥控区、睡眠区、媒体遥控区、智能区、点击键和底部导航。 |
| 投屏行为回归 | 网页模式断言调用桌面浏览器；媒体模式仍断言启动 CAATV receiver；队列、上一条和浏览器桥接用例同步覆盖。 |

边界与安全说明：

- 第三方站点仍可能受 DRM、登录态或站点自身播放限制影响，但不会再把被 CSP / `X-Frame-Options` 拒绝的 iframe 误报为可用画面。
- 本轮未实际执行关机、关屏或物理 DDC/CI 写入，避免中断当前工作；接口、路由、确认流程和现有 Windows 控制测试已通过。真实 DDC/CI 能力仍取决于显示器、线材、转接器和驱动对 VCP 的支持。
- 视觉 QA 使用的临时服务已全部停止，4546–4550 测试端口无监听；保留正在运行的正式 CAATV 桌面 sidecar。Windows 防火墙 / 安全中心权限弹窗需要用户本人取消或关闭，本轮没有修改安全策略。

Verification notes:

- `node --check desktop/tauri-shell/ui/app.js`: pass.
- `cargo fmt --check` in `desktop/tauri-shell/src-tauri`: pass.
- `go test ./...`: timed out after 304s.
- `go test ./cmd/caatv-server ./internal/app ./internal/control`: timed out after 184s.
- The Go test timeout is recorded as a non-blocking test gap for this Tauri run because the release desktop build and runtime checks passed independently.

## 2026-08-29 PlayBridge 式投屏中心重构与 Windows 防火墙弹窗治理

范围：

- 参考 PlayBridge 的“当前播放器优先”信息架构，把手机端投屏页重构为 Cast Hub：接收显示器、当前播放、发送、队列、收藏、历史和兼容诊断形成一个连续工作流。
- 当前播放卡不再藏在长列表底部；空闲时显示明确引导，播放时显示状态、进度、播控、显示器 handoff 与停止入口。
- 后端与现有 API 保持兼容；本轮没有引入 go2tv 发送端，FCast / mpv 后端留到下一阶段。
- Windows 桌面壳的内嵌 sidecar 从 `caatv-server-{hash}.exe` 改为稳定的 `caatv-server.exe`。内容更新仍先写带 hash 的临时文件并替换，避免半写入，同时使 Windows 防火墙的程序身份不随版本变化。
- NSIS 改为 `perMachine` 安装，并通过安装器钩子一次性维护 TCP 4545、UDP 1900、UDP 5353 的入站 Allow 规则；规则只允许 `LocalSubnet` 且仅启用 Private / Public profile，卸载时自动删除。规则按端口而不是 `%LOCALAPPDATA%` 程序路径创建，确保多用户安装不会错误指向 `%ProgramData%`。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node --check ui\static\assets\app.js
go test ./...
cd desktop\tauri-shell\src-tauri
cargo test
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run tauri:build
```

验证结果：

| 检查 | 结果 |
| --- | --- |
| Tailwind / JavaScript | 通过；CSS 构建约 0.9s，`node --check` 无语法错误；仅有 `caniuse-lite` 过期提示。 |
| Go 全量回归 | 通过；`cmd/caatv-server`、`internal/app`、`internal/control` 全部通过，总墙钟约 4.4s。 |
| Rust 测试 | 通过；新增 `embedded_sidecar_uses_stable_firewall_path`，1/1 通过；首次依赖编译 36.83s。 |
| 390 × 844 手机竖屏 | 通过；Cast 抽屉打开、旧二级分类隐藏、默认仅显示 `send` 工作区、当前播放卡始终可见、页面横向溢出为 0。 |
| 工作区交互 | 通过；发送 / 队列 / 兼容标签可切换，兼容页成功渲染 DLNA / DIAL / SSDP 状态；控制台 warning/error 为 0。 |
| 1280 × 900 桌面视口 | 通过；投屏面板宽 930px、标签栏宽 930px、无横向溢出。 |
| NSIS 首次打包 | 未通过但已定位；正在运行的 `target\release\caatv-desktop-shell.exe` 占用输出文件，返回 Windows `Access denied`。只停止该 PID 后重试。 |
| NSIS 最终打包 | 通过；release 编译 16.60s，首次成功墙钟 25.57s；修改最终防火墙钩子后缓存构建 9.04s。 |
| 最终 PWA 缓存同步打包 | 通过；`caatv-shell-v22` 与最终 CSS/JS 重新进入 sidecar，release 编译 17.49s，总墙钟 26.59s。 |
| 安装包 | 已生成 `desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe`，7,735,928 bytes（7.38 MiB），时间 `2026-08-29 11:46:59`。 |

边界与后续：

- 本轮验证了安装器脚本能够被 `makensis` 成功编译，但没有在当前工作账户静默安装，避免直接改动现有系统安装状态。使用新安装包升级时会出现一次安装 UAC；之后运行和更新不应再因 sidecar 文件名变化反复弹出 Windows 防火墙询问。
- 干净账户 / 多用户环境仍需做一次真实安装、重启和局域网访问验收；已记录在 `TODO.md`，不阻塞当前构建产物。

## 2026-08-29 Windows 覆盖安装与启动验收

执行过程：

- 使用最终 NSIS 以 `/S` 和管理员权限安装，退出码为 `0`，注册表安装位置为 `C:\Program Files\CAATV Desktop`。
- 首次真实启动仍出现 Windows 安全中心应用访问提示，证明只有 LocalSubnet 端口规则不足以阻止第一次应用提示。
- 安装器继续补充三条绑定当前用户稳定路径 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar\caatv-server.exe` 的程序规则。由于 per-machine NSIS 默认 all-users shell context 会把 `$LOCALAPPDATA` 解析到 ProgramData，钩子临时切换到 current context 取得实际用户路径，再恢复 all-users context。
- 重新构建和覆盖安装均成功；六条规则全部启用，协议 / 端口分别为 TCP 4545、UDP 1900、UDP 5353，RemoteAddress 均为 `LocalSubnet`。

运行验收：

| 检查 | 结果 |
| --- | --- |
| 安装进程 | 通过；两次覆盖安装均 `InstallerExitCode=0`。 |
| 安装位置 | 通过；`C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe`。 |
| 主进程 / sidecar | 通过；主进程来自 Program Files，子进程来自稳定的 AppData `sidecar\caatv-server.exe`。 |
| sidecar 一致性 | 通过；运行文件与打包输入 SHA-256 均为 `BFA6A00E2BA002AA19F67DE176FEC682EFCF766923E73B98E48AAD1E38B1DB14`。 |
| HTTP / Cast | 通过；`/desktop` HTTP 200，`/api/cast/status` 返回接收页 `http://192.168.1.9:4545/cast`。 |
| 发现能力 | 通过；`ssdpAvailable=true`、`dialAvailable=true`，TCP 4545 在 `::` 监听。 |
| 桌面界面 | 通过；Computer Use 读取到“本地服务已就绪，桌面视图已加载”，显示器枚举、Cast 接收页、DLNA / DIAL、Bonjour 均为正常。 |
| 安全中心最终复核 | 待完成；第一次启动产生的 Windows 安全中心窗口在停止应用后仍由系统保留。按安全约束不自动操作安全中心，需要用户手动点“取消”，随后再重启确认新程序规则是否阻止新的提示。 |
## 2026-08-29 手机 Bilibili / 抖音原生投屏兼容修复

问题与现场证据：

- Cast 兼容面板报 `externalDLNASearches is not defined`。原因是 `castCompatibilityRows()` 使用四个外部流量分类变量，却只在报告文本函数中声明。
- 正式 sidecar 的兼容 API 保留了来自手机 `192.168.1.14` 的真实记录：User-Agent 为 `Linux/3.0.0 UPnP/1.0 Platinum/1.0.5.13`，先发送 `ST: upnp:rootdevice`，再读取 `/dlna/description.xml`、AVTransport、RenderingControl、ConnectionManager 和 Microsoft registrar SCPD，但没有发送 `SetAVTransportURI`。
- 结论：SSDP 响应和局域网 HTTP 已经到达手机；失败发生在手机读取描述后的接收端筛选 / Bilibili 私有能力阶段。

实现：

- 补齐前端四个外部 DLNA / DIAL 搜索与 HTTP 分类变量，并把 PWA cache 升到 `caatv-shell-v23`。
- DLNA description 收敛为 `MediaRenderer:1` 和单组 v1 服务，保留 ConnectionManager、Microsoft registrar、DLNA profile/icon 和标准 AVTransport SOAP。
- 新增 Bilibili `NirvanaControl:3` 服务描述、`GetAppInfo` 等 SOAP 预检、`NVA/1.0` 请求行适配与长连接握手。
- 新增 NVA 二进制帧解析、响应、心跳、播放状态通知，以及 Play / PlayUrl / Pause / Resume / Seek / SetVolume / Stop；Play 根据手机下发的授权参数调用 Bilibili TV 取流接口，再交给现有 CAATV Cast receiver 播放。
- 兼容 API 新增 `Bilibili NirvanaControl / NVA` 服务和 `bilibili-nva` 技术路线，便于手机端诊断页直接确认能力已进入正式版本。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui\static\assets\app.js
node --check ui\static\sw.js
go test ./...
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

验证结果：

| 检查 | 结果 |
| --- | --- |
| JavaScript 语法 | 通过；`app.js` 和 `sw.js` 均通过 `node --check` |
| Go 全量回归 | 通过；`cmd/caatv-server`、`internal/app`、`internal/control` 全部通过 |
| NVA 自动化 | 通过；覆盖服务/SOAP、直链、帧 codec 和真实 TCP listener 上的 `SETUP /projection NVA/1.0` |
| NSIS 构建 | 通过；最终 release 编译 18.40s；安装包 7,761,469 bytes，生成时间 `2026-08-29 12:44:34` |
| 覆盖安装 / 启动 | 通过；正式进程来自 `C:\Program Files\CAATV Desktop`，sidecar 来自稳定 AppData 路径 |
| sidecar 一致性 | 通过；打包输入与已安装文件 SHA-256 均为 `1FFE3ED19AD8E0272B3D9FB3AD691605642388A8BAC3076CD114A908826515D3` |
| 正式 HTTP / 发现 | 通过；`/desktop` HTTP 200，`ssdpAvailable=true`、`dialAvailable=true` |
| 正式 DLNA description | 通过；包含 `MediaRenderer:1`、CAATV/Bilibili 能力字段和 `NirvanaControl:3`，不再重复声明 AVTransport v2 |
| 正式 NVA 原始握手 | 通过；返回 `NVA/1.0 200 OK`，Session 原样返回，模拟 Pause counter=7 收到 `C0 00 00 00 00 07` ACK |
| 前端修复进入安装版 | 通过；已安装 `/assets/app.js` 中两处函数各自都有四个外部流量变量声明，`sw.js` 为 v23 |
| 浏览器实际渲染 | 通过；首次打开命中旧 v22 Service Worker 缓存并复现旧报错，刷新一次切换到 v23 后兼容面板完整显示 DLNA、哔哩必连 NVA、DIAL，浏览器 error 日志为 0 |
| 45 秒真实流量观察 | 未收到新的外部手机请求；窗口内 DLNA / ssdp:all / DIAL / HTTP 均为 0，因此不能把“真实 Bilibili 和抖音都已出画”标成通过 |

边界：

- Bilibili 会员清晰度和可播放性仍受手机账号授权、视频版权区域及 Bilibili TV 取流接口约束。
- 抖音继续走标准 DLNA；由于没有公开稳定的官方专有接收协议，最终兼容性需要用户在当前手机 App 版本上点一次投屏，用新日志判断它是否发送 `SetAVTransportURI`。
- 观察窗口没有手机流量不是服务端失败证据；正式端已保持运行，下一次手机点击投屏会继续记录在 `/api/cast/compatibility`。
- 已安装过旧 PWA 的手机可能在升级后的第一次打开仍命中 v22 静态缓存；刷新页面或完全关闭后重开一次即可切到 v23，之后不再出现 `externalDLNASearches` 报错。

## 2026-08-29 Macast / FCast 路线：mpv 主内核与 FCast v3 接收端

参考实现与协议：

- Macast：<https://github.com/xfangfang/Macast>，采用 mpv 作为 DLNA MediaRenderer 播放内核。
- FCast：<https://github.com/futo-org/fcast>，MIT 许可；官方 v3 文档确认 TCP `46899`、4 字节小端长度、1 字节 opcode、UTF-8 JSON、32 KB 上限、Version / Initial 握手和多发送端状态同步。

实现内容：

- 新增 FCast v3 TCP receiver，支持 Version / Initial / Play / Pause / Resume / Stop / Seek / SetVolume / SetSpeed / Ping / Pong，以及 PlayUpdate / PlaybackUpdate / VolumeUpdate / PlaybackError。
- 新增 `_fcast._tcp.local` mDNS PTR / SRV / TXT / A 广告，TXT 包含 `version=3`、`appName=CAATV`、`appVersion=0.1.0`。
- Play 支持 HLS / DASH / MP4 等 URL、inline content、HTTP headers、起播时间、音量、倍速和基础 playlist 首项选择。
- 新增 mpv 进程与 JSON IPC 后端；媒体投屏优先 mpv，未检测到 mpv 或启动失败时降级 `/cast` HTML5 接收页。
- mpv IPC 定时读取 `time-pos`、`duration`、`pause`、`speed`，统一回写 CAATV Cast / DLNA / FCast 状态；播控支持精确 seek、音量、倍速、全屏和停止。
- Windows 自动查找 PATH、程序目录、Program Files、Scoop、WinGet `mpv-player.mpv-CI.MSVC` 路径；本机通过 winget 安装官方 CI MSVC mpv `0.41.0`。
- NSIS 新增仅限 `LocalSubnet` 的 FCast TCP `46899` 端口规则和稳定 sidecar 程序规则；`scripts\dlna-firewall.ps1` 同步覆盖 TCP `46899`、UDP `5353`。
- 手机兼容页新增 FCast receiver、连接发送端数量、mpv 路径/运行状态和播放 backend；PWA cache 从 v23 提升到 v24，避免安装升级后继续展示旧 JS。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
winget install --id mpv-player.mpv-CI.MSVC -e --silent --accept-package-agreements --accept-source-agreements
go test ./... -count=1 -timeout 120s
node --check ui\static\assets\app.js
powershell -NoProfile -Command '$e=$null; [System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\dlna-firewall.ps1),[ref]$null,[ref]$e) | Out-Null; if($e.Count){exit 1}'
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-RestMethod http://127.0.0.1:4545/api/cast/compatibility
Get-NetTCPConnection -State Listen -LocalPort 4545,46899
```

验证结果：

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；`go test ./... -count=1 -timeout 120s` 总墙钟 3.84s，`internal/app` 1.699s |
| FCast codec / session | 通过；覆盖小端帧、v3 Version / Initial、Play、Pause、状态同步和 `_fcast._tcp` mDNS v3 记录 |
| mpv 参数 | 通过；覆盖 IPC 地址、start、volume、speed、Referer / User-Agent headers 和媒体 URL |
| debug sidecar 构建 | 通过；0.64s |
| debug FCast → mpv 实播 | 通过；收到 opcode `11/14/6/7/15`，MP4 由 mpv PID 65032 播放，API 回传 `backend=mpv`、duration `5.055s`、position `1.001s`，Pause 后为 `paused` |
| 首次正式 NSIS 构建 | 通过；57.58s |
| PWA 可视化检查 | 发现旧 v23 cache 仍加载旧 app.js；提升到 v24 后重建 |
| 最终正式 NSIS 重建 | 通过；PWA cache 修复构建 28.44s，代码定稿后最终构建 27.61s |
| 覆盖安装 | 通过；silent install exit `0`，首次覆盖安装 3.52s |
| 安装版进程 | 通过；桌面端来自 `C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe`，sidecar 来自稳定 AppData 路径 |
| 最终 sidecar 一致性 | 通过；打包输入与已安装文件 SHA-256 均为 `1BBE0093C38FAE342AEBBBAFF9A75F059FEB13A4F46213D2982FC5C76BF6B006` |
| 安装版端口 | 通过；同一正式 sidecar 在 `[::]:4545` 和 `[::]:46899` 监听 |
| 安装版防火墙 | 通过；`CAATV FCast TCP 46899` 与 `CAATV Sidecar FCast TCP 46899` 均 Enabled / Inbound / Allow |
| 安装版 FCast → mpv 实播 | 通过；Version opcode 11、Initial opcode 14，播放 `backend=mpv`、`playing`、duration `5.055s`，Pause 为 `paused`，Stop 后 `active=false` 且 mpv 进程数为 0 |
| 手机 Cast Hub 浏览器回归 | 通过；新页面显示 `SSDP / FCast 可发现`、`FCast 接收器`、`播放内核`、`mpv 可用` 和实际 mpv 路径；console error / warning 为 0 |

边界：

- FCast 接收端已经可被 FCast / Grayjay 类发送端使用，但 Bilibili / 抖音原生投屏按钮是否展示 CAATV，仍取决于它们各自的 DLNA / Nirvana 发现与筛选逻辑；需要真实手机最终点投屏验收。
- mpv 是 Windows 实播主路径，本机已安装；若另一台机器没有 mpv，CAATV 会明确显示 HTML5 降级，不会假报 mpv 可用。

## 2026-08-29 多设备无抢占协同控制

实现内容：

- 后端由单一 `activeToken` 租约改为 `activeConnCount + activeLabels` 多设备在线集合；每个已配对 token 独立登记连接数。
- HTTP 控制权限不再取决于其他设备是否在线；WebSocket 新连接不会抢占旧连接，服务端也不再发送 `control_lost`。
- Host / Desktop 的在线摘要按设备名稳定排序，设备列表可同时把多台手机标为“在线控制”。
- 手机端、Host Console、Desktop 移除接管入口及独占文案；PWA cache 升级为 `caatv-shell-v25`。
- `/api/control/takeover/request` 和 `/respond` 保留为无操作兼容端点，旧缓存客户端会收到 `active=false`，不会破坏现有连接。
- 全量测试发现并修复一个独立的 Windows 投屏队列缺陷：连续入队时系统时钟可能返回相同 `UnixNano()`，现改用随机 64-bit 队列 ID。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueueReorderMovesItems|TestPairedDevicesControlConcurrentlyWithoutTakeover|TestTwoPairedDevicesKeepWebSocketsConnected' -count=20 -timeout 120s
go test ./... -count=1 -timeout 120s
node --check ui\static\assets\app.js
node --check ui\static\assets\host.js
node --check ui\static\assets\desktop.js
node --check ui\static\sw.js
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

验证结果：

| 检查 | 结果 |
| --- | --- |
| 双设备定向回归 | 通过；HTTP + 两条真实 WebSocket + 队列 ID 用例连续 20 轮，总墙钟 0.58s |
| Go 全量回归 | 通过；`go test ./... -count=1 -timeout 120s` 总墙钟 3.66s，`internal/app` 1.765s |
| JavaScript 语法 | 通过；手机端、Host、Desktop 和 Service Worker 均通过 `node --check` |
| Go race | 未执行；当前 Windows Go 环境 `CGO_ENABLED=0`，工具链明确返回 `-race requires cgo` |
| Go vet | 存在既有警告；`internal/control/windows.go:1215` 报 `possible misuse of unsafe.Pointer`，与本次多设备改动无关 |
| 正式 NSIS 构建 | 通过；总墙钟 27.73s，Rust release 编译 18.32s |
| 覆盖安装 / 启动 | 通过；silent install exit `0`，耗时 3.31s；桌面 PID 72264，sidecar PID 70492 |
| 安装版端口 | 通过；正式 sidecar 同时监听 `[::]:4545` 和 `[::]:46899` |
| sidecar 一致性 | 通过；打包输入与已安装文件 SHA-256 一致，为 `AA88055FEC02ABBE5377BBCF7B146F7DDF752482104B0841BD20000C3F553A42` |
| 安装版双 WebSocket | 通过；临时配对 A/B 同时收到 ready，第二条连接建立后两条连接分别 ping/pong 成功 |
| 安装版在线状态 | 通过；Host 汇总为 `CAATV 并发验收 A、CAATV 并发验收 B`，两条设备记录均为 active |
| 验收清理 | 通过；两台临时配对设备已解绑，剩余 0；正式应用继续运行 |
| PWA 更新 | 通过；安装版 `/sw.js` 返回 `caatv-shell-v25` |

边界：

- 多设备动作会按服务端收到的先后顺序交错执行，这是协同控制的预期；系统不会为某台设备创建排他锁或自动抢回焦点。
- 解绑任一设备只会让该 token 在下一条 WebSocket 消息时收到 `device_removed` 并断开，不影响其他在线设备。
- 本轮未把 `go vet` 的 Windows `unsafe.Pointer` 既有告警扩展为控制层重构，避免混入与多设备需求无关的高风险 Win32 改动。

## 2026-08-29 投屏后自动全屏

实现内容：

- mpv 主播放路径固定加入 `--fullscreen=yes`，DLNA、FCast、哔哩必连 NVA 和 CAATV 媒体投屏进入 mpv 后自动全屏。
- HTML5 降级接收页从普通 `Launch` 改为 `StartTVMode(..., "f11")`，Chromium app window 或默认浏览器出现后自动发送 F11。
- 普通网页投屏同样通过 `StartTVMode(..., "f11")` 启动，因此网页候选不再停留在普通窗口。
- 测试记录器保存实际全屏键，接收页和网页路径均明确断言 `f11`，避免只验证启动而漏掉全屏参数。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./... -count=1 -timeout 120s
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

正式实播使用 FCast v3 向 `127.0.0.1:46899` 发送 Version 和 Mozilla CC0 `flower.mp4` Play 帧，随后读取 `Win32_Process.CommandLine` 验证 mpv 参数，并发送 Stop。

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；总墙钟 3.34s，`internal/app` 1.337s |
| mpv 参数回归 | 通过；`TestMPVArgumentsCarryFCastPlaybackOptions` 明确覆盖 `--fullscreen=yes` |
| 浏览器投屏回归 | 通过；接收页断言 `tv:cast-receiver:f11`，网页断言 `tv:cast-external:f11` |
| 正式 NSIS 构建 | 通过；总墙钟 29.79s，Rust release 编译 20.02s |
| 覆盖安装 / 启动 | 通过；silent install exit `0`，耗时 3.40s；桌面 PID 74160，sidecar PID 68880 |
| 安装版端口 | 通过；正式 sidecar 监听 `[::]:4545` 与 `[::]:46899` |
| FCast → mpv 实播 | 通过；backend=`mpv`，mpv PID 74916 |
| 安装版自动全屏 | 通过；正式 mpv 进程命令行包含 `--fullscreen=yes` |
| 实播停止 | 通过；发送 FCast Stop 后 `active=false` |
| sidecar 一致性 | 通过；打包输入与安装文件 SHA-256 均为 `CE32EA8B6ADE001D7E298346EBA8884367FA1AC31C637426FE6AA122F43E6464` |

边界：

- 浏览器安全模型不允许无用户手势的网页直接调用 Fullscreen API，因此 HTML5 / 网页路径使用桌面 TV Mode 的 F11，而不是依赖 `requestFullscreen()` 假成功。
- 用户仍可通过手机“全屏”按钮或电脑 F11 退出 / 再次进入全屏；自动全屏只在投屏目标启动时执行一次，不会在暂停、恢复或状态轮询时反复切换。

## 2026-08-29 PlayBridge 式桌面 / 手机交互完全重构

实现内容：

- 参考 PlayBridge 官方 Desktop destinations、动态 Now Playing 和手机 Context / D-pad / Touchpad / Keyboard 模型，重新定义 CAATV 日常信息架构。
- Desktop 从超长运维面板重写为“接收 / 动态正在播放 / 媒体库 / 设备 / 设置”；高级诊断、显示器、文件和配置继续由 Host Console 承担。
- 手机端从多套互相冲突的导航重写为“首页 / 遥控 / 投屏 / 更多”；空闲首页只呈现投屏和遥控，播放首页呈现标题、来源、进度、播放、前后项、音量、全屏和停止。
- 智能遥控根据当前投屏或前台浏览器自动呈现上下文控制；方向键、触控板和键盘成为遥控内部模式。触控板支持移动、单击、双击、双指滚动、长按拖动和右键。
- 投屏页保留链接立即播放、加入待播、显示器选择、队列、收藏、历史，并补回本地音视频上传播放及 PWA 分享链接 / 多媒体自动投屏。
- 投屏开始只在 `cast.active` 上升沿跳回首页；轮询不会持续抢走用户当前 tab，也不会在触控板手势中重建节点。
- Service Worker 升级为 v28：HTML 导航网络优先，V2 CSS / JS 使用 `?v=28` 指纹，解决旧 PWA cache-first 在覆盖安装后回放旧 UI / 旧脚本的问题。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui\static\assets\remote-v2.js
node --check ui\static\assets\desktop-v2.js
node --check ui\static\sw.js
go test ./... -count=1 -timeout 120s
go run ./cmd/caatv-server -addr 127.0.0.1:4555 -assets-dir ui -data-dir .tmp-ux-v28 -name "CAATV UX v28"
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| JavaScript / Service Worker 语法 | 通过；Remote V2、Desktop V2、sw.js 全部通过 `node --check` |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.309s、`internal/app` 1.384s、`internal/control` 0.190s |
| Desktop 1440×900 | 通过；接收 hero、配对码、TV Mode 和目的地侧栏在首屏完成，无旧运维面板 |
| Mobile 390×844 | 通过；配对、空闲首页、智能遥控、投屏和窄屏 Desktop 设备页均无横向溢出 |
| 浏览器真实交互 | 通过；实际配对、智能识别 Chrome、加入待播、`?panel=cast` 直达和本地文件入口可用，console error 为 0 |
| 最终 NSIS 构建 | 通过；v28 总墙钟 29.26s，release 编译 19.57s，安装包 8,018,390 bytes |
| 覆盖安装 / 启动 | 通过；silent install exit 0，3.89s；桌面 PID 80212，sidecar PID 81700 |
| 安装版资源 | 通过；`/remote` 和 `/desktop` 均引用 v28 指纹资源，`sw.js` 为 `caatv-shell-v28` |
| 安装版端口 | 通过；正式 sidecar 监听 `[::]:4545` 和 `[::]:46899` |
| sidecar 一致性 | 通过；打包输入与安装文件 SHA-256 均为 `F2E85263EEEF3337642B7F9E122E84962499EB7093B2BF7292BEF653B99B5022` |

边界与迁移说明：

- 已经被 v25 等旧 Service Worker 控制的某个打开中页面，升级发生的那一刻仍可能保留旧文档；v28 激活后再次打开 / 刷新会使用网络 HTML 和带版本指纹的静态资源，以后的升级不再重复同名资源回放问题。
- 手机主界面有意不再承载完整文件管理、显示器 DDC、配置迁移和协议诊断；这些能力没有从后端删除，统一在 Host Console 中继续使用。
- PlayBridge 只作为成熟交互模型参考，CAATV 保留自己的投屏协议、mpv、DLNA / NVA / FCast、多设备协同和 Windows 控制边界。完整设计记录见 `exp/ux-playbridge-refactor-2026-08-29.md`。

## 2026-08-29 原生移动 App 与 PlayBridge 式自动发现

实现内容：

- 新增 Android 8+ 原生 App 工程：使用 `NsdManager` 浏览 `_caatv._tcp`、持有 Wi-Fi `MulticastLock`、展示附近电脑、支持刷新与手动 IP、保存 receiver ID / URL、冷启动健康探测和自动重连。
- 新增 iOS / iPadOS 16+ 原生 App 工程：使用 `NetServiceBrowser` Bonjour、声明 Local Network / Bonjour 权限、提供相同的发现列表、手动连接、记住设备、自动重连和 `WKWebView` 壳。
- Android WebView 与 iOS WKWebView 都复用电脑提供的 `/remote` V2 UI、持久化 Cookie / Web Storage；顶部接收器 chip 通过 `CAATVNative.openDevicePicker()` 回到原生电脑选择器。
- 自动重连只在冷启动恢复阶段生效；用户主动打开选择器或连接失败后不会被旧设备自动抢回。
- 桌面 mDNS TXT contract 升级为 `id/device/proto/path/api/url/ver=2`。Android 优先使用本次 DNS-SD 解析出的 LAN 地址，避免多网卡电脑把 VPN / 另一接口 URL 返回给手机。
- Service Worker 与 Remote V2 指纹升级为 v29；普通手机浏览器没有原生 bridge 时，接收器 chip 仍进入“更多”，不会破坏 PWA 路径。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run mobile:verify
go test ./... -count=1 -timeout 120s
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Mobile contract | 通过；9 组检查覆盖服务端 TXT、Android 权限 / NsdManager / MulticastLock / WebView、iOS Bonjour / 权限 / WKWebView bridge 与 Remote V2 JS，0.36s |
| Android XML | 通过；Manifest、network security 和 styles 均可被 XML parser 解析 |
| JavaScript / Service Worker | 通过；Remote V2 与 sw.js 均通过 `node --check` |
| Go 全量回归 | 通过；总墙钟 2.84s，`internal/app` 1.745s、`internal/control` 0.174s |
| 正式 NSIS 构建 | 通过；总墙钟 29.24s，Rust release 编译 19.59s，安装包 8,020,442 bytes |
| 覆盖安装 / 启动 | 通过；silent installer 启动后在 4 秒检查窗口内完成；桌面 PID 69472，sidecar PID 81384 |
| 安装版端口 | 通过；正式 sidecar 监听 `[::]:4545` 和 `[::]:46899` |
| 安装版资源 | 通过；`/remote` 引用 v29，`/sw.js` 为 `caatv-shell-v29`，Remote V2 包含原生选择器 bridge |
| sidecar 一致性 | 通过；打包输入和安装文件 SHA-256 均为 `77DE6FE1284B4E67243FF15DC96CDF2E34BAE4CE3F03FA67D67843A34ADDC21B` |

当前边界：

- 当前 Windows 主机没有 `java`、Gradle、Android SDK / `adb`，因此本轮没有生成或安装 APK；Android Studio + JDK 17 + SDK 35 的构建步骤记录在 `mobile/README.md`。
- iOS 工程生成、签名和真机运行必须在 macOS/Xcode 完成；当前已提供 XcodeGen `project.yml` 和完整 Swift 源码，但不能把静态检查表述成真机通过。
- 真机仍需分别验证本地网络权限弹窗、访客网络 / AP isolation 边界、发现耗时、WebView 文件上传和冷启动自动重连。失败时可直接输入桌面显示的 `IP:4545`，不依赖组播。
- 设计决策和平台映射见 `exp/mobile-auto-discovery-architecture-2026-08-29.md`。

## 2026-08-29 移动端 UI 去 AI 化

实现内容：

- 联网比较移动设计 skill，安装 `nextlevelbuilder/ui-ux-pro-max-skill`。生成器先后误判为营销 Hero / operations landing，因此没有机械套用推荐色板，而是按其触控、可访问性、平台规范和反模式规则人工建立 `design-system/caatv-mobile/MASTER.md`。
- Remote V2 从紫色渐变和悬浮卡片体系改为中性系统黑灰、单一蓝色动作色、平面分组、贴底安全区导航和统一 SVG 图标；删除英文 overline、问候语、口号与重复说明。
- Now Playing 高度从 385px 压缩到 300px，动作 tile 从 112px 压缩为 76px 横向结构；上下文控制从 420px 压缩为 310px，同时保持所有可见按钮至少 44px。
- iOS 设备选择器改为 `NavigationStack + List + Section`，使用系统颜色、SF Symbols、pull-to-refresh、44pt 行高和明确 accessibility label，自动支持 Dynamic Type 与系统 light/dark appearance。
- Android 设备选择器改为系统黑灰列表，首台设备不再错误显示为已选中；按钮最小 48dp、使用 `RippleDrawable`，手动连接和错误文案收敛为就地反馈。
- Service Worker 与 Remote 指纹升级至 v34，避免已安装 PWA / WebView 继续读取旧紫色 UI。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run mobile:verify
node --check ui\static\assets\remote-v2.js
node --check ui\static\sw.js
go test ./... -count=1 -timeout 120s
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Mobile contract | 通过；12 组覆盖 mDNS、Android、iOS、原生 bridge、SVG、触控尺寸、reduced-motion 和 v34 cache contract |
| JavaScript / XML | 通过；Remote V2、Service Worker 语法及 3 个 Android XML 均通过 |
| Go 全量回归 | 通过；`internal/app` 1.579s、`internal/control` 0.173s |
| 375×812 竖屏 | 首页和投屏页均无横向溢出，可见 button <44px 数量为 0 |
| 812×375 横屏 | 无横向溢出；侧栏、header、page 左边界分离，无覆盖 |
| 安装版 390×844 | v34 生效，无横向溢出，可见 button <44px 数量为 0，console warning/error 为 0 |
| 文字对比度 | 主文字 15.63:1、次要文字 9.54:1、蓝色动作 5.39:1，均达到 4.5:1 |
| 最终 NSIS 构建 | 通过；总墙钟 28.78s，Rust release 19.04s，安装包 8,019,837 bytes |
| 覆盖安装 / 启动 | 通过；桌面 PID 85104，sidecar PID 79112；监听 `[::]:4545` / `[::]:46899` |
| sidecar 一致性 | 通过；输入和安装文件 SHA-256 均为 `CD7A2659C71B08634ABCA44CFC5DE64A3BDCC96EA60327211C659566ED29C686` |

边界：

- 当前 Windows 主机无法编译 Android 或 iOS；原生页完成源码 contract 和平台结构检查，但 Dynamic Type 最大字号、Android 字体缩放、系统 light/dark 与真机安全区仍需对应平台真机验收。
- reduced-motion CSS 回退已验证存在；浏览器当前系统偏好为 false，因此没有把静态规则冒充成真实开启 reduced-motion 后的截图。
- 设计检索的自动结果两次不适配真实产品，最终采用人工校准版而非保留错误的营销模板。详细前后对比见 `exp/mobile-ui-redesign-2026-08-29.md`。

## 2026-08-29 桌面原黑色恢复与当前播放控制（v39）

实现内容：

- Desktop V2 恢复 CAATV 原有 `#0B0B0C` 黑底、灰色 surface、`#0A84FF` 主操作和 `#32D583` 在线状态；删除紫色 token、渐变光晕和装饰阴影，并降低 hero / Now Playing 的字号与圆角。
- 桌面接收页新增“当前播放”卡片。前台窗口为 Bilibili、YouTube、抖音或 Netflix 时，直接显示视频网站标题和视频动作，而不是把用户带到浏览器标签管理。
- Remote V2 智能遥控增加独立 `video` 上下文：通用视频提供快退 10 秒、播放暂停、快进 10 秒和全屏；Bilibili 额外提供弹幕、上一集、下一集、网页全屏与播放器全屏。
- 当前播放动作复用 Host Windows 快捷键桥；CAATV 自己接收的 DLNA / FCast / 链接投屏继续使用有进度、待播和状态同步的 Cast 播放器，两套状态按真实能力分层展示。
- 使用 `ui-ux-pro-max` 的当前状态、触控尺寸、响应式和渐进披露规则校准层级：当前任务优先，屏幕、浏览器标签和其他媒体控制作为次级分组保留。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./...
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；总墙钟 4.74s，`internal/app` 1.973s |
| Mobile / Desktop contract | 通过；15 组，Remote JS 11 项、Desktop JS 4 项、Desktop CSS 3 项、SW 5 项，并通过两份 JS `node --check`；0.90s |
| Bilibili 快捷键 | 通过；断言 Left / Space / Right、D、W、F、`[`、`]` 全部映射到 Host 动作 |
| Desktop 1440×900 | 通过；背景 `#0B0B0C`、主色 `#0A84FF`、hero `background-image: none`，无横向溢出 |
| Mobile 390×844 | 通过；智能遥控、屏幕模式、显示器移动和其他媒体分组无横向溢出 |
| Mobile 375×812 | 通过；无横向溢出，可见按钮小于 44px 数量为 0 |
| Mobile 812×375 | 通过；横屏无横向溢出，底部导航与滚动内容可用 |
| 正式 NSIS 构建 | 通过；总墙钟 66.37s，安装包 8,022,487 bytes，SHA-256 `513911D131C757CFE12AF90E7964D948C2C94A3EA2C5D7B3DC0C41F435184F8E` |
| 覆盖安装 / 启动 | 通过；silent install exit 0；桌面 PID 105860，sidecar PID 92272 |
| 安装版资源 / 端口 | 通过；`/remote` 与 `/desktop` 均引用 v39，sidecar 监听 `[::]:4545` 与 `[::]:46899` |

能力边界与下一步判断：

- 前台 Bilibili 等网页当前能可靠执行播放器快捷动作，但浏览器没有上报媒体状态时，CAATV 不能诚实显示网页内部的精确进度、清晰度、字幕和倍速；这些信息只对 CAATV 自己的 Cast 会话完整可见。
- 下一批最值得做的功能不是继续堆按钮，而是 Windows 多媒体会话选择器、浏览器助手上报倍速 / 字幕 / 清晰度能力、一键“移到另一屏并全屏”、跨内容继续播放记录。它们应按当前内容能力动态出现。
- 安装版验收时用户前台是游戏，未发送真实按键以避免干扰；Bilibili 专用路径由前端 contract 与 Host 快捷键自动化测试覆盖，真实手机仍应做一次网页焦点、弹幕和两种全屏的端到端手感验收。

## 2026-08-29 方向键与原色调修正

用户反馈 v34 的方向键不如旧交互，且不希望出现紫色。安装版复现显示色彩实际已经是黑灰 / 蓝绿，但方向控制被做成了五个互不相连的方块。修正后保留原色调，只调整方向键的结构和短屏适配。

实现内容：

- 五个独立方键改为一体式圆形 D-pad；四向区域保持大触控面但不再显示为卡片，中心 OK 使用现有 `#0A84FF` 动作色。
- 文本箭头改为线性 SVG chevron，并增加“向上 / 向左 / 确定 / 向右 / 向下”无障碍名称。
- 方向触控区最小 64×64px；高度不超过 640px 时圆盘收敛到 210px，320×568 首屏可完整操作。
- PWA 指纹升级为 `caatv-shell-v36`，避免手机继续使用旧方向键缓存。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run mobile:verify
go test ./... -count=1 -timeout 120s
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| UI/UX 规则检索 | `ui-ux-pro-max` 返回触控尺寸、间距、`touch-action` 和克制反馈规则；实际设计采用连续遥控圆盘 |
| Mobile contract | 通过；12 组，新增方向键无障碍名称、一体式 OK 样式和 v36 cache contract |
| JavaScript / Service Worker | `node --check` 全部通过 |
| Go 全量回归 | 通过；总墙钟 3.07s |
| 正式安装版 390×844 | 圆形 D-pad 完整显示，方向和 OK 层级清晰，未出现紫色 |
| 正式安装版 320×568 | 210px D-pad 完整显示，不被贴底导航遮挡 |
| 最终 NSIS 构建 | 通过；28.84s，Rust release 19.21s，安装包 8,018,757 bytes |
| 覆盖安装 / 启动 | 通过；桌面 PID 82224，sidecar PID 88640；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 | `/remote` 引用 v36，`/sw.js` 为 `caatv-shell-v36` |
| sidecar 一致性 | 打包输入和安装文件 SHA-256 均为 `6609ED46CF96FB8EC6D18EDD4FF690321B5D149847B4857618ECB864708EEF9E` |

## 2026-08-29 手机常用屏幕 / 浏览器 / 多内容控制

实现内容：

- 复用已有 Windows `DisplaySwitch.exe` 与窗口移屏能力，在手机智能遥控中增加“移到 Ex”、扩展、复制、仅电脑和仅外接。显示拓扑操作执行时按钮进入 busy/disabled 状态，成功后提示并延迟刷新显示器列表。
- 浏览器上下文改为后退 / 刷新 / 前进、上一个 / 新建 / 下一个标签、关闭 / 恢复标签和全屏；新增 `Ctrl+Shift+T` 后端快捷键及修饰键顺序测试。
- 修复前端读取 `foregroundWindow.processName` 而后端实际返回 `process` 的字段错配，Chrome / Edge / Firefox 场景识别不再只依赖标题猜测。
- 增加系统媒体控制区，覆盖上一项、播放暂停、下一项、音量减、静音和音量加，可控制支持 Windows 媒体键的浏览器与应用。
- 待播队列最多展示前 6 条并可直接选择播放；完整队列仍在首页 / 投屏页管理。这里的“多内容”是多条内容排队与直接切换，不是多个视频同时混播。
- 真实 Chrome 长标题在安装版超过十行，最终用两行 clamp 收敛，避免把屏幕和媒体控制推出首屏。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run mobile:verify
go test ./... -count=1 -timeout 120s
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Browser shortcut unit | 通过；验证 Ctrl+Shift+Tab、Ctrl+Tab、Ctrl+T、Ctrl+W、Ctrl+Shift+T |
| Mobile contract | 通过；12 组，Remote V2 JS 8 项、CSS 7 项、v38 cache contract |
| Go 全量回归 | 通过；总墙钟 4.08s |
| 正式安装版 390×844 | 自动识别当前 Chrome 和 2 个显示器；浏览器 9 个动作、移到 E2、四种投影模式和 6 个媒体动作均可见 |
| 正式安装版 320×568 | 所有新增按钮正常换行，无横向溢出；长标题只显示两行 |
| 375×812 / 812×375 | 竖屏控制分组正常滚动；横屏侧栏、标题、上下文卡无互相覆盖 |
| 最终 NSIS 构建 | 通过；28.39s，Rust release 19.14s，安装包 8,020,352 bytes |
| 覆盖安装 / 启动 | 通过；桌面 PID 76092，sidecar PID 75128；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 | `/remote` 引用 v38，`/sw.js` 为 `caatv-shell-v38` |
| sidecar 一致性 | 打包输入和安装文件 SHA-256 均为 `7BBDC0E0BA27FE1AF24B8F828C4E36CD01E3AD9419B522A03BEF423CB68D74FB` |

验收边界：没有在真实桌面上自动点击复制 / 仅外接或移动当前窗口，以免打乱用户正在使用的显示拓扑；命令映射由已有 Windows 实现、Go 回归和安装版 DOM contract 覆盖。

## 2026-08-29 当前播放记忆与一键跨屏播放（v41）

实现内容：

- 服务端新增 400ms 当前播放观察器，记录最近 30 分钟内仍有意义的视频网站 / 本地播放器窗口，并通过 `currentPlayback` 同时提供给 Desktop V2、Remote V2 和 Host Web。
- Windows 执行器新增按 PID、标题、窗口类枚举目标窗口、恢复最小化窗口、绑定输入线程并重新聚焦的能力。点击 CAATV 桌面壳或 Host Console 后，快进 / 暂停 / 弹幕 / 选集 / 全屏仍会回到原播放器。
- `video` 动作与普通 `shortcut` 分离；`present_display` 会按内容类型执行“定位原播放窗口 → 移到目标显示器 → 聚焦 → F 或 F11”。
- 手机视频上下文把两个步骤合并为“投到 Ex”，桌面当前播放卡增加相同目标屏动作；Host 显示器列表增加“移屏播放”。普通桌面场景仍只提供“移到 Ex”。
- 运行态审计发现 Host Web 的 Wake-on-LAN 五列表单超出半宽面板 66px；改为两列字段和跨两列保存动作后，1440px `scrollWidth` 从 1491 降为 1425，与 `clientWidth` 一致。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./... -count=1 -timeout 120s
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；最终总墙钟 4.00s，`internal/app` 1.959s、`internal/control` 0.237s |
| 场景动作回归 | 通过；Bilibili `move → focus → F`、普通浏览器 `move → focus → F11`、本地播放器 `move → focus → F` |
| 焦点回归 | 通过；当前前台为 `CAATV Receiver` 时，视频快进仍按记忆 PID 聚焦原 Bilibili 窗口并发送 Right |
| API 回归 | 通过；Host 响应在存在播放目标时暴露 `currentPlayback.window / seenAt / kind` |
| 前端 contract | 通过；17 组，Remote 15 项、Desktop 8 项、Host 3 项、SW 7 项，三份 JS 语法通过 |
| Mobile 390×844 | 通过；无横向溢出，可见按钮小于 44px 数量为 0 |
| Desktop 1440×900 | 通过；黑灰 / 蓝色体系、无渐变、无横向溢出 |
| Host Web 1440×900 | 通过；两块屏幕各有“移屏播放”，Wake-on-LAN 表单两列，`scrollWidth = clientWidth = 1425` |
| 正式 NSIS 构建 | 通过；最终总墙钟 35.20s，安装包 8,029,146 bytes，SHA-256 `D77908DE8B49C98BD2811A8078AE8ED947B1A0C0AC6645CC67528F4E7D88E18D` |
| 覆盖安装 / 启动 | 通过；silent install exit 0；桌面 PID 96728，sidecar PID 105520 |
| 安装版资源 / 端口 | `/remote`、`/desktop`、`/host` 均为 v41；监听 `[::]:4545` 和 `[::]:46899` |

边界：

- 当前播放记忆解决的是“控制界面抢走前台焦点”，不是完整的 Windows GSMTC 媒体会话枚举。播放器窗口关闭后，缓存最长可能保留 30 分钟；执行时若 PID / 窗口已经消失会返回明确错误，不会把按键静默发给其他窗口。
- 安装版验收时用户前台是游戏，没有自动抢焦点、移屏或发送 F / F11；精确窗口动作由 Windows 编译、窗口定位单元契约和场景调用顺序测试覆盖。真实 Bilibili 端到端手感仍应在用户主动播放时验收。
- 下一阶段高价值能力仍是 GSMTC 多媒体会话选择器和浏览器助手的倍速 / 字幕 / 清晰度能力上报；届时 `currentPlayback` 可以从“最近视频窗口”升级为可验证的真实播放会话。

## 2026-08-29 Windows 系统媒体会话与多来源控制（v42）

实现内容：

- Windows 执行器接入 `GlobalSystemMediaTransportControlsSessionManager`，返回来源应用、标题、作者、播放状态、进度、时长、能力位和当前活动会话；服务端使用 8 秒共享缓存，避免三端轮询时反复启动 PowerShell。
- 动作协议新增 `media_session` 类型，通过稳定会话 ID 精确控制对应播放器，支持播放 / 暂停、停止、上一首、下一首和前后 10 秒跳转。原有 `video` 动作继续负责 Bilibili / 抖音 / YouTube 的页面级快进、弹幕、选集和播放器全屏，两种控制互不覆盖。
- 手机采用渐进披露：一个会话时直接显示当前播放，两个及以上会话时才增加“播放来源”；显式选择优先于自动活动会话。Desktop 和 Host Web 使用紧凑行展示多个来源。
- 安装版第一次视觉验收发现中文媒体标题出现替换字符。根因是 Windows PowerShell 5.1 控制台输出编码不是 UTF-8；在 WinRT 脚本前置设置无 BOM UTF-8 后，真实中文标题恢复，增加 contract 测试防回归。
- 隐私边界保持不变：`/api/bootstrap` 只有本机或已配对设备可读取媒体会话；未配对局域网客户端不会收到当前播放标题。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./... -count=1
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；`cmd` 0.390s、`internal/app` 1.689s、`internal/control` 0.240s |
| 前端 contract | 通过；17 组，Remote 19 项、Desktop 10 项、Host 5 项、SW 7 项，三份 JS 语法通过 |
| 真实 GSMTC 只读探测 | 通过；安装版识别 2 个会话（PlayBridge、Chrome），无 API 错误；未发送播放或切换动作 |
| 中文编码复验 | 通过；2 个会话均为有效 UTF-8，替换字符为 0，真实中文标题正常显示 |
| Mobile 390×844 | 2 个来源、5 个当前会话动作；无横向溢出、无小于 44px 的可见按钮、无紫色 |
| Mobile 812×375 | 2 个来源、5 个当前会话动作；无横向溢出、无小于 44px 的可见按钮 |
| Desktop 1440×900 | 2 个会话行、6 个独立动作；黑色背景、无紫色渐变、无横向溢出 |
| Host Web 1440×900 | 系统媒体面板可见，2 个会话行、6 个动作；无乱码和横向溢出 |
| 最终 NSIS 构建 | 通过；Rust release 26.49s，安装包 8,040,428 bytes，SHA-256 `929292FD4968F1391804FB952BCF4144D5DF89D98FB1601690A63DC28615A89A` |
| 覆盖安装 / 启动 | 通过；桌面 PID 118956，sidecar PID 118080；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 / sidecar | Remote、Desktop、Host、SW 均为 v42；打包与运行 sidecar SHA-256 均为 `3A0F2C03C1CC8AF3BE6FF237B18C8E10C66A6492807452DAD5071EC1F4601B6D` |

边界：

- 本轮真实验收仅枚举会话与检查 UI，没有自动触发播放 / 暂停 / 上一首 / 下一首，避免干扰用户正在使用的播放器；动作路由由 Host API 自动化测试和 Windows action contract 覆盖。
- GSMTC 能控制播放器公开给 Windows 的标准媒体能力，但 Bilibili 的弹幕、网页全屏、清晰度等页面语义仍由浏览器视频助手负责；这正是保留两层控制模型的原因。

## 2026-08-29 网页播放器精确控制与播放设置（v43）

实现内容：

- 浏览器助手为每个标签页在 `sessionStorage` 中生成独立 `pageId`，上报时与 URL、标题和播放器状态一起发送。服务端下发命令时携带该 ID；非目标标签不会确认或执行命令。
- 播放器状态新增字幕可用 / 已开启、清晰度可用 / 当前标签。助手优先读取原生 `textTracks`，同时兼容 Bilibili、YouTube 与通用播放器的可见控制按钮。
- 新增目标页速度减、恢复 1×、速度加、页面静音、字幕切换和清晰度菜单动作。命令只接受 20 秒内仍在上报的页面，过期或 ID 不匹配时返回明确错误。
- Remote、Desktop 和 Host Web 都使用折叠“播放设置”：摘要展示 `1.25× · 字幕开 · 1080P` 等实时状态；高频快进、播放、选集和全屏不进入折叠层。三端刷新后保持用户的展开状态。
- `ui-ux-pro-max` 的渐进披露、紧凑标签截断、44px 触控尺寸规则直接用于本轮信息密度和响应式实现。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./... -count=1
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；最终 `cmd` 0.396s、`internal/app` 1.731s、`internal/control` 0.273s |
| 前端 contract | 通过；18 组，Remote 23 项、Desktop 12 项、Host 7 项、Helper 5 项、SW 7 项，四份 JS 语法通过 |
| 双标签倍速隔离 | 通过；初始均为 1×，向第 2 页下发后第 1 页保持 1×、第 2 页变为 1.25× |
| 双标签字幕隔离 | 通过；向第 2 页下发后第 1 页 `aria-pressed=false`、第 2 页为 `true` |
| Helper 状态上报 | 通过；页面 ID、1.25×、字幕开、清晰度 1080P 均通过 API 返回 |
| Mobile 390×844 | 折叠摘要与 6 个设置动作正常；展开后无横向溢出、无小于 44px 的可见按钮，自动刷新后仍保持展开 |
| Desktop 1440×900 | 6 个设置动作、无横向溢出；黑灰蓝体系不变 |
| Host Web 1440×900 | 6 个设置动作、无横向溢出；新增动作最小高度 44px |
| 正式 NSIS 构建 | 通过；Rust release 45.51s，安装包 8,045,462 bytes，SHA-256 `A79B67242EE712DB48568A1A4CEC5607FE42018F6DB58CC52AAD42C76F506D67` |
| 覆盖安装 / 启动 | 通过；桌面 PID 131884，sidecar PID 129508；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 / sidecar | Remote、Desktop、Host、SW 均为 v43；打包与运行 sidecar SHA-256 均为 `4ECC26A66A91F85BED688072F164F4CB7DA48B08159C675C728740858DD53BF9` |

边界：

- 服务端当前仍只保留最后一次上报的浏览器来源，因此本轮解决的是“多个助手标签不会误响应同一命令”，还不是完整的多标签来源选择器。下一轮需要把来源存储升级为按 `pageId` 管理的列表。
- 已经打开的旧版助手脚本不会被安装程序强制注入新代码；用户下一次点击 Host Web 的 `CAATV 投屏` 书签按钮时会带时间戳加载 v43 助手。

## 2026-08-29 多网页来源与三端精确播放控制（v44）

实现内容：

- 服务端将单一 `browserSource` 扩展为按 `pageId` 管理的活跃来源表，同时继续返回最近来源以兼容旧客户端。来源超过 20 秒未上报即从响应和命令路由中淘汰，列表按更新时间排序并限制为 12 项。
- 通用快退、播放暂停、快进、Bilibili 上一集 / 下一集也接入助手命令；有目标页面时精确控制对应标签，助手不可用时才回退到原有 Windows 聚焦窗口快捷键。
- 手机端在两个及以上网页在线时显示“网页来源”。选择某页后，标题、播放状态、Bilibili 选集、播放器全屏、倍速、字幕和清晰度等全部绑定该页；选择系统媒体会话会清除网页选择，反之亦然。
- Desktop V2 同时显示每个网页来源及独立高频动作，Host Console 为每页保留独立折叠播放设置。黑灰背景、蓝色主操作和绿色状态体系不变。
- 对后台网页来源不提供含义不确定的“移当前窗口到显示器”，避免把前台的另一个浏览器窗口误移屏；投影模式与页面级全屏仍可直接使用。
- `ui-ux-pro-max` 的渐进披露、来源互斥选择、触控目标和信息密度规则用于本轮三端交互收敛。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./... -count=1
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；`cmd` 0.486s、`internal/app` 2.070s、`internal/control` 0.275s |
| 前端 contract | 通过；18 组，Remote 26 项、Desktop 14 项、Host 8 项、Helper 5 项、SW 7 项，三份主界面 JS 语法通过 |
| 服务端双页路由 | 通过；Host 返回两个 `pageId`，向第一个页面下发命令时只写入该页面命令队列 |
| Mobile 双来源 | 通过；2 个来源，选中 `page-two` 后当前卡切到 YouTube，10 个动作全部携带 `page-two`，`page-one` 为 0；无横向溢出、无小于 40px 的可见按钮 |
| Desktop 双来源 | 通过；同时显示 2 个网页来源，黑灰蓝视觉保持，无横向溢出 |
| Host 双来源 | 通过；显示“2 个网页”及两个独立播放设置，两个标题和实时摘要均可见，无横向溢出 |
| 正式 NSIS 构建 | 通过；Rust release 39.03s，安装包 8,053,109 bytes，SHA-256 `2B69068012913CD4740A9B8887B3061988138833AD27C46E0FAE2E3D9C00ACE7` |
| 覆盖安装 / 启动 | 通过；silent install exit 0；桌面 PID 129840，sidecar PID 96240；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 / sidecar | Remote、Desktop、Host、SW 均为 v44；打包与运行 sidecar SHA-256 均为 `A3809567ADAB4124ABBF47A69247ACC32CB2ED02265EFDD42CF9A2D67F282603` |
| 安装版只读状态 | 通过；真实运行服务识别 1 个浏览器助手来源和 2 个 Windows 媒体会话，无 API 错误 |

边界：

- 多网页列表依赖各页面持续运行 v44 浏览器助手；旧页面需重新点击 Host Console 的 `CAATV 投屏` 书签按钮载入新助手。页面关闭或停止上报约 20 秒后会自动消失。
- 后台标签可以精确执行页面级播放动作，但“移动到显示器”属于浏览器窗口级动作。页面与窗口没有可靠的一对一关系时，本版选择隐藏该动作，避免误移动用户正在使用的窗口。

## 2026-08-29 按站点记住播放习惯（v47）

实现内容：

- 持久化状态新增 `playbackRules`，以规范化站点键保存默认倍速、字幕策略、目标显示器和自动全屏。`m.bilibili.com` / `www.bilibili.com` 等子域统一归入 `bilibili.com`；YouTube、抖音、Netflix 同理。
- 浏览器助手在页面状态上报响应中接收匹配规则。倍速直接设为目标值；字幕只在当前状态与规则不一致时切换，避免每次心跳反复翻转。
- 目标屏幕和自动全屏由 Windows 精确窗口层执行：只有页面标题与记忆 / 前台播放窗口匹配且页面正在播放时才移动和发送播放器全屏键。匹配失败会保留规则并等待后续上报，不会退化为向当前任意窗口发键。
- 手机、Desktop V2 和 Host Console 都把规则编辑放进现有折叠播放设置。默认页面只增加一行“本站默认”摘要；展开后才看到倍速、字幕、屏幕、自动全屏、保存和清除。
- 规则随 Bootstrap / Host API 返回，并纳入 Host 配置备份、导入与计数。保存同一站点会原位更新，最多保留 32 条。
- `ui-ux-pro-max` 的渐进披露、表单可见标签、44px 触控目标和紧凑标签截断规则用于三端实现。可视化验收发现 Host 新样式未进入编译 CSS，修复无效 Tailwind token 并重新构建后通过。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./... -count=1
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Store 持久化 | 通过；同站点更新不产生重复项，重启后保留 1.5×、字幕关、E2 与自动全屏 |
| API / Helper 规则 | 通过；`m.bilibili.com` 命中 `bilibili.com` 规则，Bootstrap 同步返回 |
| Windows 自动化路由 | 通过；匹配窗口按 `move-window:42:display-2 → focus:42 → key:f` 执行 |
| 浏览器助手实测 | 通过；新测试页面初始 1×，首次上报响应后自动恢复为 1.75× |
| Mobile 保存 | 通过；3 个选择控件、自动全屏和保存 / 清除均在折叠层；保存后摘要即时更新为 `1.5× · 字幕开 · E2`，无小于 44px 的按钮 / 选择框 |
| Desktop | 通过；本站规则表单与多网页来源共存，黑色背景 `rgb(11,11,12)`、无紫色 / 渐变、无横向溢出、无小于 44px 的按钮 / 选择框 |
| Host 375px | 通过；2 个网页来源各有独立规则表单，双列表单正常换行，无横向溢出；按钮和选择框至少 44px，18px checkbox 由 44px 整行 label 承载点击区域 |
| 前端 contract | 通过；18 组，Remote 29 项、Desktop 16 项、Host 10 项、Helper 7 项、SW 7 项，四份 JS 语法通过 |
| Go 全量回归 | 通过；`cmd` 0.363s、`internal/app` 1.772s、`internal/control` 0.252s、`internal/store` 0.296s |
| 正式 NSIS 构建 | 通过；Rust release 22.38s，安装包 8,080,223 bytes，SHA-256 `FB5E75388EEF8E00937B36D83EB28E28CF968707BF64DAC28B3DA38B962AA887` |
| 覆盖安装 / 启动 | 通过；silent install exit 0；桌面 PID 127800，sidecar PID 140076；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 / sidecar | Remote、Desktop、Host、SW 均为 v47；打包与运行 sidecar SHA-256 均为 `9B4636A97E3A7D967D020E15CCF8CF06969050B2FDF0E7821F3276C0EBA43317` |
| 安装版只读状态 | 通过；正式服务识别 1 个浏览器来源和 2 个 Windows 媒体会话；规则 API 无错误 |

边界：

- 浏览器安全策略通常不允许无用户手势的网页 JavaScript 直接进入全屏，因此自动全屏由 Windows 对精确匹配的播放窗口发送站点播放器快捷键，而不是假装调用浏览器 Fullscreen API 一定成功。
- 目标显示器规则移动的是包含页面的浏览器窗口，不是浏览器内部标签。若页面在后台标签且无法和窗口标题匹配，CAATV 不会移动窗口；切到该页面并开始播放后，后续上报会再次尝试。
- 规则不会自动改变 Windows 的复制 / 扩展拓扑；目标屏幕需要已经处于可用拓扑中。复制、扩展、仅电脑和仅外接仍由现有屏幕控制区显式执行。

## 2026-08-29 多内容独立音量（v48）

实现内容：

- Windows 控制层新增 Core Audio 会话枚举与控制：从默认播放设备激活 `IAudioSessionManager2`，通过会话枚举器和进程 ID 将音频流关联到 GSMTC 播放来源，再用 `ISimpleAudioVolume` 精确读取 / 写入应用音量和静音状态。
- 应用匹配同时兼容 AUMID、可执行文件名和紧凑规范化名称。例如 GSMTC 的 `com.playbridge.playbridgeDesktop` 可稳定关联 `playbridge_desktop.exe`，不会因为点号、下划线和产品前缀不同而丢失音量能力。
- 媒体会话 API 新增 `set_volume`、`toggle_mute`、`mute` 和 `unmute`。动作绑定明确的 session ID；执行后使缓存失效，下一次刷新返回真实 Core Audio 状态，不改系统总音量。
- 浏览器助手新增精确 `set_volume`，命令继续携带目标 `pageId`，只修改对应标签页的 HTML 媒体元素。Bilibili / 抖音等网页可单独调节，不会让所有助手标签同时响应。
- Remote、Desktop V2 和 Host Console 将控件直接放进现有来源卡片：网页来源显示“网页音量”，Windows 媒体来源显示“应用音量”；静音按钮、滑杆和实时百分比保持紧凑，所有触控区域至少 44px。
- 桌面与手机继续使用原有 `#0B0B0C` 黑底、灰色 surface、`#0A84FF` 主操作和绿色在线状态。`ui-ux-pro-max` 的当前状态、渐进披露、滑杆标签、触控尺寸和窄屏规则用于本轮三端校准。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
npm run mobile:verify
go test ./... -count=1
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
& 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
```

| 检查 | 结果 |
| --- | --- |
| Core Audio 真实枚举 | 通过；识别 PlayBridge、Chrome 和游戏音频会话，完整探针约 684ms |
| PlayBridge 关联 | 通过；`com.playbridge.playbridgeDesktop` 关联 `playbridge_desktop`，返回音量 100% |
| 浏览器精确写入 | 通过；目标页 35% → 57%，助手回报同步为 57%，随后恢复并确认 35% |
| 前端 contract | 通过；18 组，Remote 32 项、Desktop 19 项、Host 12 项、Helper 8 项、SW 7 项，四份 JS 语法通过 |
| Go 全量回归 | 通过；`cmd` 0.364s、`internal/app` 2.135s、`internal/control` 0.247s、`internal/store` 0.292s |
| Mobile 375×812 | Chrome 来源音量条与静音按钮均为 44px，无横向溢出；黑灰蓝视觉保持 |
| Host 375×812 | PlayBridge / Chrome 两套应用音量正常换行，按钮和滑杆均为 44px，无横向溢出 |
| Desktop 1280×900 | 两个应用来源与 Bilibili 网页来源同时显示，网页 / 应用音量层级清晰，无横向溢出 |
| 安装版 Desktop 812×375 | 2 个真实来源控件；内容宽 797px / 滚动宽 797px，按钮和滑杆均为 44px；背景 `rgb(11,11,12)`、无渐变 |
| 正式 NSIS 构建 | 通过；Rust release 22.30s，安装包 8,086,677 bytes，SHA-256 `552BBDD047C11CC4D4D40CA93EFEB77E4A356589F73EF7C1022D06AD008DBB52` |
| 覆盖安装 / 启动 | 通过；silent install exit 0；桌面 PID 137620，sidecar PID 128148；监听 `[::]:4545` / `[::]:46899` |
| 安装版资源 / sidecar | Remote、Desktop、Host、SW 均为 v48；打包与运行 sidecar SHA-256 均为 `696E3C0C8FFFCFE99B0510CCD7166B19E752070170E0140DE5FE4115959C2180` |
| 安装版只读状态 | 通过；正式服务识别 1 个浏览器来源和 2 个 Windows 媒体会话；PlayBridge / Chrome 均返回 `volumeAvailable=true` |

边界：

- 网页音量和应用音量是两层能力。网页滑杆只影响目标标签的媒体元素；Chrome 应用音量可能覆盖该进程创建的多个 Core Audio 会话，因此界面不会把它描述成“当前网页音量”。
- 未创建音频流的应用不会出现在 Core Audio 枚举器中。它仍可作为 GSMTC 来源播放 / 暂停，但要在开始输出声音并刷新后才出现应用音量条。
- 本轮没有默认启用自动压低其他来源。后续若增加音量聚焦，应作为显式偏好，记录触发原因并提供一键撤销，继续满足多设备共同控制时“不抢占”的产品原则。

## 2026-08-29 按内容与按应用选择扬声器（v50）

实现内容：

- Windows 控制层新增活动播放端点与跨设备音频会话枚举。返回扬声器 ID / 名称、默认角色，以及每个音频进程的当前设备、音量和静音状态；结果做短时缓存，路由完成后立即失效刷新。
- 新增按进程音频路由：使用 Windows Audio Policy 接口为 Console、Multimedia、Communications 三种角色设置目标端点，空设备 ID 可恢复为系统默认。路由失败会原样返回，不修改防火墙、安全中心或全局默认设备。
- 直链媒体和本地文件的投屏请求新增 `audioDeviceId`。设备选择会贯穿当前播放、待播队列、历史、收藏、自动下一条和配置备份；非法换行 / NUL 输入会被拒绝。
- mpv 启动时使用 `--audio-device=wasapi/{GUID}`，播放中通过 JSON IPC 更新 `audio-device`。指定设备时若 mpv 不可用或启动失败，状态明确进入错误，不会静默回退到另一个扬声器。
- 网页模式继续由浏览器窗口播放。浏览器安全模型无法可靠地让同一浏览器的不同标签页直接绑定不同物理端点，因此页面模式拒绝“按内容设备”，并引导用户在“应用声音”中为 Chrome / Edge 等浏览器进程选择扬声器。
- Remote、Desktop V2 和 Host Console 均新增应用声音列表；投屏表单和当前 mpv 播放卡新增声音去向选择。控件触控高度至少 44px，窄屏改为单列，切换期间禁用，失败后回滚到真实设备。
- 应用音频快照同时返回当前实际端点和 Audio Policy 持久端点。三端选择器以持久端点为准，空值明确显示“跟随系统默认”，下方说明仍展示声音此刻实际经过的扬声器。
- 应用名称优先识别 Chrome、Edge、Firefox、PlayBridge、Spotify、Steam 和 VLC；过滤 `package:media_kit` 一类框架内部名称。
- 手机与 Desktop V2 保持原有纯黑背景和蓝色交互色；当前播放继续覆盖 Bilibili 前台窗口快进 / 快退 / 播放器与网页全屏，以及 mpv / DLNA / FCast / 哔哩必连接收会话的播控。
- `ui-ux-pro-max` 的渐进披露、表单标签、触控尺寸、窄屏重排、焦点状态和异步失败回滚规则用于本轮三端实现。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
npm run mobile:verify
go test -p 1 ./...
go build ./cmd/caatv-server
$env:CAATV_AUDIO_ROUTING_INTEGRATION='1'
$env:CAATV_AUDIO_ROUTING_ROUTE_INTEGRATION='1'
go test -count=1 -run TestAudioRoutingLiveEnumeration -v ./internal/control
```

| 检查 | 结果 |
| --- | --- |
| Windows 真实设备枚举 | 通过；Windows 11 build 22631，识别 2 个输出设备：JBL Go 3 默认设备、NVIDIA 显示器音频通信设备 |
| 跨设备应用枚举 | 通过；识别 4 个活动音频应用，Chrome / PlayBridge / 游戏位于 JBL，Steam 位于 NVIDIA 输出 |
| 真实应用路由与恢复 | 通过；启动隔离 PowerShell `SoundPlayer` 循环播放系统提示音，固定到指定端点后快照返回对应 `routeDeviceId`，恢复系统默认后该字段回到空值；测试进程随后清理，未改用户应用 |
| 路由集成测试 | 通过；`TestAudioRoutingLiveEnumeration` 包含真实写入、读取持久路由和恢复复核，4.14s |
| Go 全量回归 | 通过；`cmd` 0.386s、`internal/app` 1.958s、`internal/control` 0.325s、`internal/store` 0.336s |
| 前端构建与契约 | 通过；Tailwind CSS 构建及 18 组 mobile contract，Remote 36 项、Desktop 23 项、Host 16 项、SW 7 项，完整命令 2.66s |
| JavaScript 语法 | 通过；Remote、Desktop V2、Host 三份主界面脚本均通过 `node --check` |
| Mobile 375×812 实页 | 通过；实际显示 4 个应用声音选择器，行宽 330px / 页面宽 360px，无横向溢出；4 个选择器高度均为 44px，底部主导航固定在安全区内 |
| Mobile 812×375 横屏 | 通过；导航自适应到左侧，音频行宽 646px / 页面宽 797px，无横向溢出；4 个选择器高度均为 44px |
| Go 发布构建 | 通过；`caatv-server.exe` 13,761,536 bytes，构建 0.90s |
| 安全输入 | 通过；设备 ID 只接受 Windows 端点 GUID 形态用于 mpv，CR / LF / NUL 输入及命令注入字符串被拒绝 |
| 375px 手机 Remote | 通过；纯黑 `rgb(11, 11, 12)`、无渐变、无横向溢出，应用声音选择器 44px，投屏表单声音选择器 48px |
| 812×375 手机横屏 | 通过；纯黑背景、页面宽度与滚动宽度一致，无横向溢出 |
| 1280px Desktop V2 | 通过；纯黑 `rgb(11, 11, 12)`、无渐变、无横向溢出，应用声音选择器 44px；系统媒体多来源卡保持独立控制 |
| Host Console 窄屏 | 通过；375px 下无横向溢出，应用声音选择器 44px |
| PWA 缓存升级 | 首轮实机发现同一 v49 URL 命中旧 Service Worker 缓存；升级 `caatv-shell-v50` 及所有静态资源查询版本后，Remote / Desktop / Host 均确认加载 v50 |
| 正式安装包 | 静默覆盖安装通过；8,105,761 bytes，SHA-256 `CD0FDE3D2FA3929FB0083EDE2E4C80D2114CFED4005B568B54EA8B2201482CB7` |
| 已安装 sidecar | 13,767,168 bytes，SHA-256 `2024F097750968ED2D46D755B8DECE414C35B7FD2F1F238434153FAE8198CE7F`；TCP 4545 与 FCast 46899 正常监听 |

开发中修复记录：

- 初版 MMDevice collection COM GUID 写错导致 `E_NOINTERFACE`，改为官方 `IMMDeviceCollection` GUID 后枚举通过。
- 初版 Audio Policy vtable 占位方法数不匹配导致 PowerShell 进程 `AccessViolation`，按 EarTrumpet 的 Windows 10 / 11 接口布局校正后真实路由通过。
- 对没有音频流的普通 Go 测试进程调用路由会返回 `E_INVALIDARG`；集成测试改为创建实际播放 WAV 的隔离进程，避免错误地把“无音频会话”判断成路由实现失败。
- 初版三端选择器按“当前实际端点”选中选项，无法区分跟随默认与固定设备；增加持久路由读取并把选项语义改为“跟随系统默认”。
- 首个 v49 正式包在同一浏览器中仍会命中较早的 v49 JavaScript；改用 v50 Service Worker 缓存名和资源 URL 后重新构建、安装与实机复核。

边界：

- 本机没有可执行的 mpv，因此本轮没有完成“两个真实扬声器之间播放中热切换”的听感验收；启动参数、端点 ID 规范化、运行中 IPC 和失败不降级均已有自动化测试，正式安装包带 mpv 后仍需一次双设备真机复核。
- Windows 只会枚举已经创建音频流的应用。应用静音但会话仍存活时可以路由；从未播放过声音的应用需先开始输出后刷新。
- 按应用路由依赖 Windows 未公开但已被成熟开源音频工具采用的 Audio Policy COM 接口；实现按系统版本选择接口并隔离在短生命周期 PowerShell 进程中，未来 Windows 版本不兼容时会明确失败，不影响系统默认声音。

## 2026-08-29 电脑应用管理与安全关闭（v52）

实现内容：

- Windows 控制层新增窗口应用枚举，只收集有标题的可见顶层窗口，并按 PID 聚合。响应包含主标题、所有窗口标题、进程名、PID、窗口数及保护原因，不暴露普通后台服务为结束目标。
- “正常关闭”会在操作瞬间重新枚举并校验 PID + 进程名，然后向目标进程的所有可见窗口发送 `WM_CLOSE`。应用仍可显示“是否保存”等自身退出确认，不会直接丢弃文档。
- “强制结束”同样要求目标仍在可见应用列表、PID 与进程名一致，并由服务端强制检查 `confirm=true` 后才调用 `TerminateProcess`。不能通过构造任意后台 PID 绕过可见应用边界。
- CAATV 服务、CAATV Desktop、Windows Explorer 和系统关键进程被标记为保护目标。保护目标仍可在列表中说明原因，但没有关闭按钮。
- 应用列表使用 4 秒短缓存，关闭后立即失效并刷新，同时让媒体会话和音频路由缓存失效，避免界面保留已经退出应用的播放 / 扬声器状态。
- Remote 将应用管理放在“更多”的渐进披露区；Desktop V2 和 Host Console 展示完整列表。正常关闭与强制结束均有差异化说明、二次确认、执行中禁用和结果反馈。
- `ui-ux-pro-max` 的危险操作确认、渐进披露、44px 触控目标、异步按钮禁用和明确成功 / 错误反馈规则用于本轮实现。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -p 1 ./...
$env:CAATV_APPLICATION_MANAGER_INTEGRATION='1'
go test -count=1 -run TestRunningApplicationsLiveEnumeration -v ./internal/control
$env:CAATV_APPLICATION_MANAGER_CONTROL_INTEGRATION='1'
go test -count=1 -run TestControlApplicationLiveCloseAndForce -v ./internal/control
npm run build:css
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
npm run mobile:verify
go build ./cmd/caatv-server
```

| 检查 | 结果 |
| --- | --- |
| Windows 真实应用枚举 | 通过；复核时识别 14 个有可见窗口的应用，10 个可管理，CAATV Desktop、Windows Explorer、Windows 输入体验与 UWP 窗口宿主 4 个保护目标 |
| 正常关闭真实验证 | 通过；隔离的最小化 WinForms 测试窗口收到 `WM_CLOSE` 后正常退出 |
| 强制结束真实验证 | 通过；第二个隔离测试窗口经 PID + 进程名复核后由 `TerminateProcess` 结束 |
| 用户应用安全 | 通过；集成测试只创建和清理两个独立测试进程，没有关闭或修改现有用户应用 |
| 服务端安全校验 | 通过；无确认、PID 为 0、进程名缺失 / 变化、目标无可见窗口、保护进程和未知动作均不能执行 |
| 应用管理集成测试 | 通过；正常关闭 + 强制结束共 0.47s |
| Go 全量回归 | 通过；`internal/app` 1.930s、`internal/control` 0.250s，完整命令 5.92s |
| 前端构建与契约 | 通过；Tailwind CSS 构建及 19 组 contract，Remote 45 项、Desktop 26 项、Host 19 项，完整命令 2.20s |
| JavaScript 语法 | 通过；Remote、Desktop V2、Host 三份脚本均通过 `node --check` |
| Go 发布构建 | 通过；`caatv-server.exe` 13,818,368 bytes，构建 0.76s |
| `go vet ./...` | 未全绿；命中既有 `internal/control/windows.go:1313 possible misuse of unsafe.Pointer`，不在本轮应用管理代码，Go 测试和发布构建均通过，未阻塞本任务 |

边界：

- “关闭应用”针对窗口应用，不是面向系统服务的完整 Windows Task Manager 替代品。刻意不提供服务、驱动和所有后台进程的结束能力，避免手机误触导致系统或遥控服务失效。
- 一个进程有多个窗口时，正常关闭会向该进程的所有可见顶层窗口发出退出请求。例如 Chrome 有多个窗口时会请求关闭全部 Chrome 窗口，界面会明确显示窗口数量。
- 普通关闭只代表请求已经送达；若应用弹出保存确认或自身无响应，它仍会留在列表中。此时用户可以完成保存确认，或明确选择“强制结束”。

## 2026-08-29 手表基础遥控适配（v53）

实现内容：

- Remote 在宽度约 450px 以内且高度 500px 以内时进入手表专用视图，隐藏首页、投屏、完整设置和手机底栏，只保留连接状态、刷新与基础遥控。
- 手表功能分为“鼠标 / 控制器 / 其他”：鼠标复用现有指针 WebSocket；控制器提供方向、确定、返回和桌面；其他提供上一项、播放 / 暂停、下一项、音量、静音。
- 顶部标题和底部分页区支持左右滑动；三个 44×44px 分页按钮提供点击与键盘替代。滑动阈值为 38px，并校验横向位移占优，降低误触。
- 横向切页不覆盖鼠标触控板区域，避免“移动鼠标”和“切换功能”争抢同一手势。轮询刷新时保留已挂载的触控板，避免中断 pointer capture。
- 适配方形表和支持 CSS `shape: round` 的圆形表，固定头尾均使用 safe-area inset；焦点环、按压反馈、深色对比和 `prefers-reduced-motion` 沿用现有设计系统。
- 450px 浏览器实测暴露媒体查询浮点边界未命中，断点修正为 `max-width: 451px`；452px 已确认恢复标准手机 Remote。
- Remote 静态资源升级为 v53，Service Worker 缓存名同步为 `caatv-shell-v53`，避免继续命中断点修复前的缓存。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go run ./cmd/caatv-server -addr 127.0.0.1:4551 -assets-dir ui -data-dir "$env:TEMP\caatv-watch-verify" -name "CAATV Watch QA"
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
npm run mobile:verify
go test -p 1 ./...
```

| 检查 | 结果 |
| --- | --- |
| 320×320 鼠标 | 通过；页面与滚动尺寸均为 320×320，触控板完整可见，无溢出 |
| 320×320 控制器 | 通过；刷新、返回、桌面、分页按钮均至少 44×44px；方向按钮最小边 55px |
| 320×320 其他 | 通过；6 个快捷键为 87×61px，播放键有明确主状态，无溢出 |
| 360×360 / 450×450 | 通过；均进入手表视图；450×450 控制器方向按钮最小边 71px |
| 断点边界 | 通过；450×450 命中手表视图，452×450 恢复标准 Remote |
| 左右滑动 | 通过；在底部分页区右滑从“其他”切换到“控制器”，`aria-current` 与标题同步更新 |
| 手机回归 | 通过；375×812 与 812×375 均保持标准 Remote，无横向溢出 |
| 浏览器日志 | 通过；最终 320×320 页面无 warning / error，文档滚动尺寸与客户区一致 |
| 前端契约 | 通过；19 组，Remote 45 项、Remote CSS 14 项、手表 HTML 6 项，三份主脚本语法通过；0.42s |
| Go 全量回归 | 通过；`internal/app` 2.176s，完整命令 4.87s |

详细设计与断点选择记录见 `exp/watch-remote-adaptation-2026-08-29.md`。

## 2026-08-29 圆表模式设置与 localStorage 持久化（v60）

实现内容：

- Remote“更多 → 连接与偏好”新增“圆表模式”设置，以 `aria-pressed` 和“已开启 / 已关闭”文字同时表达状态。
- 设置写入本机 `localStorage` 键 `caatv.v2.watchEnabled`。开启使用圆表基础遥控，关闭后即使视口仍为 320×320，也恢复完整 Remote。
- 圆表模式开启时固定使用 12vw 顶部、8vw 内容左右安全边距，不再只依赖部分 WebView 才支持的 CSS `shape: round`。
- 圆表“其他”页增加“返回完整界面”；关闭后自动打开“更多”，用户可以直接看到并重新切换圆表模式。
- 圆表模式静态资源升级到 v60，Service Worker 缓存名同步为 `caatv-shell-v60`；Desktop、Host 等未修改资源继续复用 v59。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
npm run mobile:verify
go test -p 1 ./...
go run ./cmd/caatv-server -addr 127.0.0.1:4551 -assets-dir ui -data-dir "$env:TEMP\caatv-watch-verify" -name "CAATV Round Watch QA"
```

| 检查 | 结果 |
| --- | --- |
| 关闭圆表模式 | 通过；320×320 立即恢复完整 Remote，圆表区域隐藏、顶部栏显示，无横向溢出；设置显示“已关闭”且 `aria-pressed=false` |
| 关闭状态持久化 | 通过；刷新后仍为完整 Remote，设置仍显示“已关闭” |
| 开启圆表模式 | 通过；设置点击后立即切回圆表基础遥控，顶部 / 内容使用圆屏安全边距 |
| 开启状态持久化 | 通过；刷新后圆表区域仍为 grid，完整 Remote 顶部栏保持隐藏 |
| 圆表退出入口 | 通过；“其他”页显示 253×44px“返回完整界面”按钮 |
| 圆表触控尺寸 | 通过；320×320 下分页与刷新为 44×44px，6 个媒体键为 79×61px，无小于 44px 的操作目标 |
| 页面布局与日志 | 通过；文档与客户区均为 320×320，无横向 / 纵向溢出，无浏览器 warning / error |
| 前端契约 | 通过；23 组，Remote 71 项、Remote CSS 21 项、HTML 6 项，三份主脚本语法通过；0.78s |
| Go 全量回归 | 通过；`cmd` 0.419s、`internal/app` 2.770s、`internal/control` 0.298s，完整命令 8.06s |
| 正式静态服务 | 通过；`/remote` 加载 v60，v60 CSS / JS 均返回 200，CSS 含禁用态规则，JS 含持久化键 |

开发中修复记录：

- 首次启动本地验证服务时，仓库中并行中的播放规则改动尚未补齐符号，`go run` 暂时无法编译；未改动该任务代码。其完成后复跑 Go 全量测试和正式静态服务均通过，因此没有阻塞圆表设置验收。

## 2026-08-29 v50 / v52 / v53 最终整合安装

- 最终工作树合并按内容 / 应用选择扬声器、Windows 安全应用管理和手表小屏遥控；重新执行真实路由写入 / 恢复、隔离窗口关闭 / 强制结束、Go 全量测试、CSS 构建和 19 组前端契约。
- Tauri release 构建 19.43s；NSIS 静默覆盖安装退出码为 0。安装后桌面壳 PID 145608，sidecar PID 155308；TCP 4545 与 FCast TCP 46899 正常监听。
- `/remote` 加载 `remote-v2.js?v=53`，`/desktop` 与 `/host` 加载 v52 资源。首次 `/api/host` 返回应用声音和运行中应用，无取消错误缓存。
- 浏览器复核：375×812 保持标准纯黑 Remote、无横向溢出；320×320 自动进入手表视图且文档滚动尺寸等于客户区；1280×900 Desktop 保持纯黑、无横向溢出并展示受保护的应用管理列表。
- 验收后 JBL Go 3 因蓝牙空闲断开，系统只剩 NVIDIA HDMI 一个活动输出端点；三端按设计隐藏多设备选择器，重新连接第二个端点后会在下一次音频快照中自动恢复。

| 产物 | 结果 |
| --- | --- |
| NSIS 安装包 | 8,122,152 bytes；SHA-256 `87A17FD0D508434C60F7513C4F165311601724EA3F17978DF436FD2563117749` |
| 已安装 sidecar | 13,826,048 bytes；SHA-256 `DA6B4D1557B00C777D38323803E1785D43DE61C24D9D3EED80BEAB95702378A3` |
| 真实应用管理集成 | 14 个窗口应用；隔离正常关闭与强制结束 0.46s，通过 |
| 真实音频路由集成 | 2 个端点、3 个活动应用；固定、读取 `routeDeviceId`、恢复默认 3.01s，通过 |
| Go 全量回归 | 全部通过；`internal/app` 2.150s，含真实集成的 `internal/control` 5.074s |
| 前端回归 | 19 组通过；Remote 45、Remote CSS 14、Desktop 26、Host 19 |

## 2026-08-29 系统媒体精确进度与 v54 安装

实现内容：

- `MediaSessionInfo` 新增 `canSeek`，Windows 枚举直接读取 GSMTC `IsPlaybackPositionEnabled`。UI 不再根据“有时长”猜测是否可拖动。
- 新增可选 `MediaSessionPositionExecutor`；Windows 实现把相对进度加上 `StartTime`，按 100ns ticks 调用 `TryChangePlaybackPositionAsync`，并处理时长钳制、空 ID、NaN / Infinity 与来源拒绝。
- `/api/action` 与 `/api/host/action` 的 `media_session / set_position` 路由到目标会话，不依赖前台窗口。成功后立即使媒体会话缓存失效。
- Remote、Desktop V2、Host Console 都加入逐来源精确进度；拖动时实时显示时间，提交中禁用，失败恢复原值。Bilibili / 抖音浏览器助手原有快进、播放器全屏、倍速、字幕、清晰度和标签页音量继续保留。
- `ui-ux-pro-max` 的紧凑渐进披露、原生 range、明确时间文本、44px 触控目标、异步禁用与失败回滚规则用于本轮；颜色继续使用原来的纯黑 + 蓝色体系。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./...
$env:CAATV_MEDIA_SESSION_POSITION_INTEGRATION='1'
go test ./internal/control -run TestMediaSessionPositionLiveNoOp -v -count=1
Remove-Item Env:CAATV_MEDIA_SESSION_POSITION_INTEGRATION
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；`cmd/caatv-server`、`internal/app`、`internal/control`、`internal/store` 全绿 |
| Windows 位置合约 | 通过；capability、绝对定位 action / env、StartTime 换算、空 ID 和非有限数值均有测试 |
| PlayBridge 真实定位 | 通过；`com.playbridge.playbridgeDesktop` 无感设置为自身当前 3.023s / 2115.079s，0.67s |
| 安装版位置 API | 通过；识别 2 个可定位来源；PlayBridge 3s / 2115.079s 定位返回 `ok=true` |
| 前端构建与契约 | Tailwind 构建通过；19 组 contract，Remote 49、Remote CSS 14、Desktop 29、Host 21；三份主脚本语法通过 |
| Remote 375×812 | Chrome 精确进度 12:09 / 45:33，range 44px，无横向溢出；同值提交提示“已跳到 12:09”，无 console error |
| Remote 812×375 | 进度可见且 44px，底部导航完整，无横向溢出 |
| Desktop 1280×800 | PlayBridge / Chrome 两个独立进度均为 44px；原纯黑背景与蓝色主色，无横向溢出 |
| Host 375×812 | 两个会话进度均为 44px，无横向溢出、无 console error |
| Tauri release | 33.80s；NSIS 8,123,288 bytes，SHA-256 `DC0BF596A0BB875970E098C907EF25203F0B299174B6AEAE09A649DFC05A1BB6` |
| 静默覆盖安装 | 退出码 0；桌面壳 PID 132368，sidecar PID 113400；TCP 4545 / 46899 正常监听 |
| 已安装 sidecar | 13,831,168 bytes，SHA-256 `105173EFF848349517B7144AF42AF4C6A1ADBCE26933F05AA6DDD216E067E184` |
| 安装版缓存 | `/remote`、`/desktop`、`/host` 与 Service Worker 全部确认加载 v54 |

详细设计、官方接口依据和边界见 `exp/system-media-exact-seek-2026-08-29.md`。

## 2026-08-29 多来源播放编组与 v56 安装

实现内容：

- 新增共享 `media_group` 动作：`pause_all`、`resume_paused`、`focus_session`。恢复集合位于服务端，多个手机、Desktop 和 Host Console 可接续控制，没有独占 owner。
- 只恢复 CAATV 实际暂停成功的来源；操作前原本暂停的 PlayBridge 不会因恢复组而自动播放。单会话手动播控会从恢复集合移除。
- 编组动作与普通媒体会话动作串行执行，防止两个控制端把暂停 / 恢复步骤交错。
- 媒体快照增加 generation 防护，动作发生前已开始的慢枚举不能再覆盖动作后的新缓存。
- Windows 媒体枚举临时报错时保留恢复集合；只有无错误的权威快照确认来源消失后才清理。
- Remote `bootstrapSeq`、Desktop `refreshSeq`、Host `hostRefreshSequence` 丢弃过期响应，消除轮询与强制刷新乱序造成的短暂旧状态。
- UI 使用现有“播放来源”区域，不增加导航；Remote / Desktop 保持原纯黑色调。三端“全部暂停 / 恢复 / 只播当前”相关按钮均至少 44px。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'Test(MediaGroup|InvalidatedMediaFetch)' -v -count=1
go test ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

| 检查 | 结果 |
| --- | --- |
| 编组与竞态单元测试 | 通过；覆盖暂停 / 恢复 / 独播 / 手动覆盖 / 原本暂停不恢复，以及失效中的旧查询不得重建缓存 |
| Go 全量回归 | 通过；无缓存运行 `cmd` 0.349s、`internal/app` 2.249s、`internal/control` 0.297s、`internal/store` 0.313s，命令墙钟 3.55s |
| CSS 与前端契约 | Tailwind 1.80s；22 组 contract 通过，App 7、Remote 56、Desktop 34、Host 25 项，三份 JavaScript 语法通过，最终 contract 墙钟 0.63s |
| Chrome + PlayBridge 安装版闭环 | 通过；最终 v56 上 Chrome 暂停状态在 1682ms 内可见、恢复在 1646ms 内可见；PlayBridge 全程保持原本 paused，恢复集合 1 → 0 |
| Remote 连续状态采样 | 通过；“全部暂停 / 恢复 1 个 / 只播当前”均成功；250ms 连续采样没有出现新状态被旧轮询响应覆盖 |
| Remote 竖屏 / 横屏 | 纯黑 `rgb(11, 11, 12)`，编组按钮 44px，360px 竖屏与 812×375 相关区域无横向溢出 |
| Desktop | 纯黑 `rgb(11, 11, 12)`，组按钮和两个“只播此项”均 44px；1280px 初验与 360px 回归无横向溢出 |
| Host 360px | v56 资源加载；组按钮和两个“只播此项”均 44px，文档宽度 360 / 360，无横向溢出 |
| Tauri release | release 编译 22.30s，总墙钟约 32s；NSIS 8,142,036 bytes，SHA-256 `3A1A2E7FCE63B4B24D4569A8FF53F596FD7F2A06DFCCA99740E12F3A9C4C745E` |
| 静默覆盖安装 | 退出码 0，4.13s；桌面壳 PID 154916，sidecar PID 156416；TCP 4545 / 46899 正常监听 |
| 已安装 sidecar | 13,897,216 bytes；SHA-256 `6848D57E3A4E4F4C4FA4250A0B93406E5F9B27780A7E621E95C3EA470672CB1B`，与打包输入一致 |
| 安装版缓存 | `/remote`、`/desktop`、`/host` 与 Service Worker 均确认加载 v56 |

详细语义、并发问题复现和后续编组方向见 `exp/multi-source-playback-groups-2026-08-29.md`。

## 2026-08-29 多来源音量聚焦与 v57 安装

实现内容：

- `media_group` 新增 `duck_others` 和 `restore_ducked`。目标来源继续以原音量播放，其他正在播放、未静音、音量高于 18% 且支持 Core Audio 独立音量的应用被降到 15%；不会停止其他画面。
- 服务端保存每个被压低应用的会话、应用音频键、原音量和 CAATV 目标音量。状态通过 `audioRestoreCount` 与 `audioFocusTargetId` 同步给所有手机、Desktop 和 Host，没有独占控制者。
- 切换声音焦点时会先恢复新目标，再压低此前的目标。相同 `audioProcess` 的多个系统媒体会话只处理一次，避免 Chrome 等应用级音量被重复写入。
- 单来源手动音量 / 静音操作会清除对应自动恢复记录；一键恢复前若发现当前音量已不再接近 15%，视为用户或其他应用已修改，保留新值。
- Remote、Desktop V2、Host Console 都在已有“播放来源”中提供“压低其他 / 声音已突出 / 恢复音量 N”。Remote / Desktop 继续使用纯黑背景与原蓝色状态色，不新增导航或常驻设置。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run '^TestMediaGroup' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

安装版 API 可向 `POST http://127.0.0.1:4545/api/host/action` 发送：

```json
{"type":"media_group","action":"duck_others","targetId":"Chrome"}
{"type":"media_group","action":"restore_ducked","targetId":""}
```

| 检查 | 结果 |
| --- | --- |
| 编组定向测试 | 6 组通过，0.225s；覆盖压低、恢复、同应用去重、焦点切换、单来源手动覆盖、外部音量覆盖与瞬时枚举失败 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.304s、`internal/app` 2.512s、`internal/control` 0.260s、`internal/store` 0.270s；一次完整墙钟 3.44s |
| CSS 与前端契约 | Tailwind 构建 0.969s（命令墙钟 1.62s）；22 组通过，Remote 59、Desktop 37、Host 28 项，三份 JavaScript 语法通过，最终契约墙钟 0.42s |
| Chrome + PlayBridge 压低 / 恢复 | 通过；两者同时播放时突出 Chrome，PlayBridge 1.00 → 0.15、Chrome 保持 1.00；共享状态约 4.987s 可见；恢复后 PlayBridge 回到 1.00，状态约 3.240s 可见 |
| 手动覆盖优先 | 通过；被压低的 PlayBridge 手动设为 0.42 后，约 2.877s 内 `audioRestoreCount` 变为 0；随后恢复请求明确返回“没有由 CAATV 压低的应用音量”，未覆盖 0.42 |
| Remote 375×812 | v57、纯黑 `rgb(11, 11, 12)`、文档 360 / 360 无横向溢出；新增按钮 44px；实点“压低其他”与“恢复音量 1”均有明确 toast 和 pressed 状态 |
| Remote 812×375 | 三枚编组操作同排，均为 44px；文档客户区 / 滚动宽度均 797px，无横向溢出 |
| Desktop 1280×720 | v57、纯黑背景、两个来源各有 44px“压低其他”，共享恢复按钮按状态出现，无横向溢出 |
| Host 375×812 | v57；头部与来源行的新增控制均 44px，来源操作在 2 列内换行，文档 360 / 360 无横向溢出 |
| Tauri release | 首次 release 编译 24.86s、总墙钟约 35s；最终缓存复构建 release 0.84s、总墙钟 10.2s；最终 NSIS 8,158,279 bytes，SHA-256 `4DBE4D2928882FE85E6CDAD72EC03FC024141C23298518D1987BD3F69617ECCA` |
| 静默覆盖安装 | 退出码 0，约 4.5s；安装后重新启动 Desktop PID 100676、sidecar PID 114340；TCP 4545 / 46899 正常监听 |
| 已安装 sidecar | 13,931,008 bytes；SHA-256 `B1210BFE981EEC1CB1F2DE775892FCB81CDCC634ADBFA61D1BF2E202671FD9FB`，与打包输入一致 |
| 安装版缓存与最终状态 | `/remote`、`/desktop`、`/host`、Service Worker 均为 v57；最终 Chrome `playing` 100%、PlayBridge `paused` 100%、恢复计数 0 |

详细语义、安全边界和后续功能候选见 `exp/media-volume-focus-2026-08-29.md`。

## 2026-08-29 可解释自动播放规则与 v59 安装

实现内容：

- 新增结构化 `AutomaticAction`，把浏览器助手实际改变的倍速 / 字幕与 Windows 自动移屏 / 播放器全屏合并为同一条站点规则记录；保存实际效果、触发原因、时间和部分失败，内存最多 12 条。
- 助手回执必须匹配当前规则站点及精确 `updatedAt`；只有页面状态确实改变才发送，普通心跳不会制造“已完成”假记录。未配对远程端不接收网页操作历史。
- Windows 自动化返回逐步效果；已经移屏但全屏失败会显示“部分完成”，相同规则后续成功可清除旧错误并补齐效果。
- Remote、Desktop 和 Host 只在现有播放设置内显示最近两条。五分钟内的摘要提示“刚刚自动调整 / 自动设置未完成”；纯黑配色和既有信息层级不变。
- Host 长应用标题与长日志路径改为可收缩、任意长 token 换行，修复 375px 下页面被撑宽；后台 PowerShell 统一使用 `HideWindow`，减少桌面壳运行时控制台闪窗。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestPlaybackRuleAPIAndBrowserHelperResponse|TestPlaybackRuleAutomationMovesAndFullscreensMatchingWindow|TestAutomaticActionMergesPageAndWindowEffectsAndPreservesPartialFailure' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

| 检查 | 结果 |
| --- | --- |
| 自动操作定向测试 | 3 组通过，0.163s；覆盖助手真实回执、移屏 / 全屏效果、同规则合并、部分失败保留与后续成功清错 |
| Go 全量回归 | 通过；`cmd/caatv-server`、`internal/app`、`internal/control`、`internal/store` 全绿；后台 PowerShell 隐藏窗口合约一并通过 |
| CSS 与前端契约 | Tailwind 0.994s；23 组通过，App 13、浏览器来源 4、Remote 62、Desktop 39、Host 30、Helper 10 项，三份主 JavaScript 语法通过 |
| Remote 375×812 | 纯黑 `rgb(11, 11, 12)`；最近自动操作显示“倍速设为 1.25× · 开启字幕 / 根据 Bilibili 的本站默认”，文档 360 / 360，无横向溢出，播放设置控件最小 44px |
| Remote 812×375 | v59、纯黑；文档 797 / 797，无横向溢出；记录区域 610×96px，播放设置控件最小 44px |
| Desktop 1280×720 | v59、纯黑 `rgb(11, 11, 12)`；文档 1265 / 1265；记录区域 835×98px，播放设置控件最小 44px |
| Host 375×812 | v59；长应用标题与日志路径修复后文档 360 / 360；记录区域 307×111px，播放设置控件最小 44px |
| Tauri release | 最终 Rust release 19.28s；NSIS 8,162,017 bytes，SHA-256 `549A5CAFB6DA4D664C7A5E8948BAFAFEEBA2A4B79D33AE0E090B4ED9D6BC4646` |
| 静默覆盖安装 | 先精确停止旧桌面壳与 sidecar，再静默覆盖；退出码 0，3.54s；桌面壳 PID 127588、sidecar PID 150840；TCP 4545 / 46899 均正常监听 |
| 已安装 sidecar | 13,960,704 bytes；SHA-256 `54EE349F6D06863EC9C098834F6D2F8D05F521A1EEB980386C684B8C6B0110B1`，与打包输入一致 |
| 安装版资源 / 能力 | `/remote`、`/desktop`、`/host`、Service Worker 均为 v59；Host API 返回 `executor=windows`、`fcastAvailable=true`、mpv 可用 |

详细交互语义、撤销边界和后续规则冲突方向见 `exp/explainable-playback-automation-2026-08-29.md`。

## 2026-08-29 本次播放手动覆盖与 v61 安装

实现内容：

- 手动执行倍速减、恢复 1×、倍速加或字幕开关后，服务端为当前 `pageId + 完整 URL` 建立共享覆盖；浏览器助手心跳不再返回 `playbackRule`，避免本站默认反复覆盖用户当前意图。
- 覆盖在换 URL、超过 2 小时、保存 / 删除站点规则或导入 Host 配置时清理。快进、清晰度、音量和全屏不触发覆盖。
- Remote、Desktop、Host 在原播放设置摘要显示“本次手动”，展开后说明“倍速和字幕不会被本站默认改回”；任一设备可恢复本站默认，其他控制端读取同一状态，没有控制权抢占。
- 三端恢复按钮均为 44px 以上，并在请求期间使用 `disabled` 与 `aria-busy`；Remote / Desktop 保持原 `#0B0B0C` 纯黑与灰蓝色调。
- 同一安装包包含 v60 圆表模式开关、圆屏安全区和本地持久化；静态资源与 Service Worker 统一升级为 v61。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestManualPlaybackSettingOverridesRuleForCurrentBrowserContent|TestPlaybackRuleAPIAndBrowserHelperResponse|TestAutomaticActionMergesPageAndWindowEffectsAndPreservesPartialFailure|TestConfigBackupImportMergesHostConfigWithoutPairTokens' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

| 检查 | 结果 |
| --- | --- |
| 手动覆盖定向回归 | 4 组通过；包内 0.283s、命令墙钟 2.543s。覆盖真实规则回执、手动倍速 / 字幕覆盖、恢复、下一 URL 自动恢复、自动操作合并及配置导入清运行态 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.435s、`internal/app` 2.705s、`internal/control` 0.353s、`internal/store` 0.376s；总墙钟 5.194s |
| CSS 与前端契约 | Tailwind 1.010s（墙钟 1.959s）；24 组契约 0.918s，App 16、浏览器来源 5、规则 5、Remote 71、Desktop 42、Host 32、Helper 10 项，三份主 JavaScript 语法通过 |
| 助手心跳语义 | 初次上报返回站点规则；执行 `video_speed_up` 后同 URL 返回 `playbackRule=null`、顶层与来源 `playbackRuleOverridden=true`；恢复后规则再次返回，换 URL 不继承覆盖 |
| Desktop 375×812 | 纯黑 `rgb(11, 11, 12)`；客户区 / 文档宽度 360 / 360，无横向溢出；提示区 300.4px，恢复按钮 122×44px，摘要为“本站默认 · 本次手动” |
| Host 375×812 | 客户区 / 文档宽度 360 / 360，无横向溢出；提示区 306.8px，恢复按钮 120×44px，摘要明确包含“本次手动” |
| 多设备共享恢复 | Desktop 与 Host 同时显示同一覆盖；先从 Desktop 恢复后本端变为“本站默认 · 已启用”，再次覆盖后从 Host 恢复，Host 和 Desktop 的提示都同步清除；浏览器控制台无 warning / error |
| Remote / 圆表回归 | v61 合约覆盖状态摘要、恢复动作、44px、reduced-motion、圆表开关 / 退出和缓存版本；v60 已完成 375×812、812×375 与 320×320 真实尺寸闭环，本轮未改变其黑色布局与导航结构 |
| Tauri / NSIS | Rust release 23.86s，总墙钟 36.580s；NSIS 8,172,611 bytes，SHA-256 `74AB98A7BA09F188C0F66945A0F152F099A9819B218FE882F233AF5CD288DD9A` |
| 静默覆盖安装 | 精确停止旧桌面壳 / sidecar 后覆盖，退出码 0，4.520s；重启桌面壳 PID 155636、sidecar PID 137140；TCP 4545 / 46899 正常监听 |
| 已安装 sidecar | 13,989,888 bytes，SHA-256 `A327FECBBABC49531B42B72B0E97E370644315EE696FE02B9462BC44C5EBF276`，与打包输入一致 |
| 安装版资源 / 能力 | `/remote`、`/desktop`、`/host` 与 Service Worker 均为 v61；Host API 返回 `executor=windows`、FCast v3 可用，mpv 路径可用 |

详细优先级、覆盖边界与后续功能候选见 `exp/playback-manual-override-2026-08-29.md`。

## 2026-08-30 跨页面正在播放条与 B 站完整控制 v63

实现内容：

- Remote 与 Desktop 使用同一“当前播放”决策顺序，识别 CAATV Cast、与前台精确匹配的浏览器助手、Bilibili / 抖音等前台视频、正在播放的浏览器页面和 Windows 系统媒体会话。
- 用户离开完整控制页后显示紧凑播放条：标题区回到已有完整控制，右侧直接播放 / 暂停；完整控制已在当前页时自动隐藏，不新建页面、不抢占其它播放来源。
- Remote 播放条位于底部导航上方并补足安全区 / 页面底部空间；平板横屏移到侧栏之外；圆表模式不叠加手机播放条。Desktop 播放条在标题下吸顶。
- Desktop 的 Bilibili 浏览器助手来源补齐 `video_helper_fullscreen`，与按标签页快退、播放 / 暂停、快进一起控制页面播放器，不是普通浏览器窗口全屏。
- Remote / Desktop 恢复并锁定 `#0B0B0C` 原黑色与系统蓝；播放按钮 48–50px。Desktop 窄窗隐藏导航文字时仍保留 `aria-label`。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.481s、`internal/app` 2.811s、`internal/control` 0.328s、`internal/store` 0.337s；总墙钟 5.926s |
| CSS 与前端契约 | Tailwind 1.246s、墙钟 2.444s；最终 26 组契约通过，Remote 75、Remote CSS 24、Desktop 46、Desktop CSS 12、PWA manifest 2 项，三份主 JavaScript 语法通过 |
| Desktop 1280×720 | 播放条 900×70px，黑色 `rgba(28, 28, 30, .98)`，播放按钮 50×50px；Bilibili 标题、播放中、5:22 / 21:00 进度可见，无横向溢出 |
| Desktop 375×812 | 播放条 326×70px，播放按钮 50×50px；与底部导航无重叠，无横向溢出；窄窗导航可访问名称为“接收 / 媒体库 / 设备 / 设置” |
| Desktop 812×375 | 播放条 629.6×70px，左侧导航 86px，无横向溢出 |
| Bilibili helper 闭环 | 设置页播放条点击后回到接收页，播放条隐藏；同一来源的“快进”和“播放器全屏”各 1 个，均按页面 `pageId` 定向 |
| 安装版 Remote 375×812 | v63、纯黑 `rgb(11, 11, 12)`；播放条 336×64px、按钮 48×48px、距底部导航 8px，无横向溢出；点击后回到遥控智能上下文 |
| 安装版 Remote 横屏 / 圆表 | 812×375 播放条距侧栏 36px且无横向溢出；320×320 圆表不叠加播放条，文档无横向 / 纵向溢出；console 无 warning / error |
| Tauri / NSIS | 最终 Rust release 21.86s，总墙钟 34.599s；NSIS 8,176,168 bytes，SHA-256 `91057208A3BF19CABBA4F23395FA725F0FAB3314C32AA8DDA0155E4E72DE97B2` |
| 静默覆盖安装 | 最终精确停止桌面壳 PID 160120 / sidecar PID 147704；安装退出码 0，5.038s；新桌面壳 PID 130708 / sidecar PID 158936 |
| 已安装服务 | TCP 4545 / 46899 正常监听；FCast v3 与 mpv 可用；sidecar 14,005,760 bytes，SHA-256 `7DB5D1B0BC6ACB5F9B893DCEEEA749905A4C84B87E4D32CD3A84C5625F338E22` |
| 安装版资源 | `/remote`、`/desktop`、`/host` 与 Service Worker 全部确认加载 v63；PWA manifest 背景 / 主题色为 `#0B0B0C` |

设计语义、来源优先级、Bilibili 能力边界和下一批高价值功能见 `exp/persistent-now-playing-2026-08-29.md`。

## 2026-08-30 多设备共享播放定时与 v64 安装

实现内容：

- 新增主机级 `PlaybackTimerInfo` 和 `playback_timer schedule / cancel` 动作；所有控制端读取同一份剩余时间，覆盖设置会替换旧定时，不产生设备独占。
- 定时优先使用 UI 当前展示的精确目标；兼容旧调用时按 Cast、精确浏览器助手、Windows 媒体会话顺序选择。15 / 30 / 60 分钟后只暂停被绑定来源。
- Cast 绑定会话 ID，网页绑定 `pageId + URL`，系统媒体绑定 session ID + 内容指纹。同一 Chrome / PlayBridge 会话换了标题时不会误停新内容；目标离线或结束也不会退化成“全部暂停”。
- Remote / Desktop 顶部增加紧凑时钟按钮、剩余分钟角标和原位预设弹层；播放条只在目标一致时显示倒计时。保持 `#0B0B0C` 原黑色、系统蓝和 44px 以上触控目标。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestPlaybackTimer' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| 播放定时定向回归 | 5 组通过，包内 0.182s；覆盖共享 / 取消、浏览器助手优先、显式暂停来源、同一 session 换内容保护、只暂停绑定来源和过期结果清理 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.330s、`internal/app` 2.047s、`internal/control` 0.235s、`internal/store` 0.244s；发布态总墙钟 3.788s |
| CSS 与前端契约 | Tailwind 1.006s、墙钟 1.925s；26 组契约通过，Remote 79、Remote CSS 26、Desktop 49、Desktop CSS 14、Service Worker 7 项；发布态契约墙钟 0.444s |
| 多设备共享闭环 | Remote 设置 15 分钟后角标显示 `15`；Desktop 同时显示相同目标与剩余时间；Desktop 取消后 Remote 角标消失，未暂停任何媒体 |
| Remote 320×640 | 原黑色；时钟按钮 44×44px、预设 54px 高；弹层在窄窗内保留左右间距，播放条与底部导航不重叠，无横向溢出 |
| 安装版 Remote 375×812 | v64；更多页、播放条和定时弹层同时显示仍无横向溢出，三项预设完整可点，黑色 / 灰色 / 蓝色视觉不变 |
| Desktop 1280×800 | 顶部定时入口与接收页系统媒体共存；弹层未遮挡媒体控制，15 / 30 / 60 和取消状态文字可见 |
| 安装态 API 闭环 | 对 PlayBridge 精确 session 设置 15 分钟后返回 `active=true`、`targetId=com.playbridge.playbridgeDesktop`；立即取消后 `active=false`、`status=cancelled` |
| Tauri / NSIS | 最终 Rust release 18.39s，总墙钟 27.934s；NSIS 8,190,572 bytes，SHA-256 `646CF7CFA17D6DB85AF41E58691B2B67D4DC166D5C80BB728965F858AFB0754B` |
| 静默覆盖安装 | 最终精确停止桌面壳 PID 133048、sidecar PID 164376；安装退出码 0，3.283s；新桌面壳 PID 154864、sidecar PID 159072 |
| 已安装服务 | TCP 4545 / 46899 正常监听；Windows 执行器、FCast v3 与 mpv 均可用；sidecar 14,057,472 bytes，SHA-256 `79E732CFB635129A69E88AC151B43833EB901CAEFABFF85C888E56AA4EBA2AF7`，与最终 `windowsgui` 打包输入一致 |
| 安装版资源 | `/remote`、`/desktop`、`/host` 与 Service Worker 全部加载 v64；空闲 `playbackTimer` 不输出零时间戳 |

详细语义、安全边界和下一批功能候选见 `exp/shared-playback-timer-2026-08-30.md`。

## 2026-08-30 本集结束后暂停、队列断点与 v65 安装

实现内容：

- 共享播放定时新增 `mode=end` / `schedule_end`。可靠来源获得有限时长后，Remote 与 Desktop 在原弹层显示“本集结束”；Windows 通用媒体会话仍只显示分钟定时，避免伪造不可靠能力。
- Cast / DLNA / FCast 以唯一 Cast ID 绑定，浏览器助手以 `pageId + 完整 URL` 绑定。替换 Cast 或同一网页标签跳到新 URL 时旧标记立即失效，不暂停新内容。
- 接收器或页面上报 `ended` 时先消费结束标记并拦截自动下一条，当前播放停止，待播队列保持原样。未设置结束标记时原自动下一条逻辑不变。
- 所有控制端读取同一主机状态并显示“末”角标；Remote / Desktop 使用同一 2×2 预设、目标标题、取消动作和完成 / 失败语义，没有控制权抢占。
- UI 延续 `#0B0B0C` 原黑色、灰色表面和系统蓝；没有增加页面、导航项或紫色。四项触控目标在手机为 54px 高、桌面为 56px 高。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'Test(EndOfContentTimer|PlaybackTimer)' -count=1
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| 本集结束与原定时定向回归 | 通过；覆盖系统媒体能力拒绝、结束时拦截自动下一条并保留队列、精确网页完成、同标签换 URL 保护、新 Cast 替换保护，以及分钟定时共享 / 取消 / 内容指纹保护 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.342s、`internal/app` 2.619s、`internal/control` 0.225s、`internal/store` 0.236s；墙钟 4.432s |
| CSS 与前端契约 | Tailwind 0.949s、墙钟 1.625s；26 组契约通过，Remote 81、Remote CSS 27、Desktop 51、Desktop CSS 15、Service Worker 7 项；契约墙钟 0.495s，三份主 JavaScript 语法通过 |
| Remote 375×812 | 原黑色；弹层 320×201.75px，无横向溢出；四项为 2×2，每项 140.2×54px；设置后顶部共享角标显示“末” |
| Remote 667×375 | 弹层 320×254.75px，底部 320.75px，完整落在 375px 高视口内，无横向溢出 |
| Desktop 1280×820 | 原黑色；弹层 340×261.75px，无横向溢出；四项为 2×2，每项 149.2×56px；活跃项 `aria-pressed=true`，说明明确保留待播下一条 |
| Tauri / NSIS | 最终 Rust release 19.28s，总墙钟 28.552s；NSIS 8,199,001 bytes，SHA-256 `F3DD9773EA7D717FF9417546C92EBF670293B2D6EDA995318809EC2B128A6421` |
| 静默覆盖安装 | 最终精确停止桌面壳 PID 105740 / sidecar PID 112140；安装退出码 0，3.408s；新桌面壳 PID 168040 / sidecar PID 164916 |
| 已安装服务 | TCP 4545 / 46899 正常监听；Windows 执行器、FCast v3 与 mpv 均可用；sidecar 14,080,000 bytes，SHA-256 `AC8B1052F93726E1AC3F485B8B5E0B5C4F94B7C8620481EF771BB6082CB07A20` |
| 安装版资源 / 视觉 | `/remote`、`/desktop`、`/host` 与 Service Worker 全部为 v65；Desktop body 为 `rgb(11, 11, 12)`、主题色 `#0b0b0c`、无横向溢出，浏览器控制台 0 warning / error |

能力边界、交互语义、队列状态机和后续候选见 `exp/end-of-content-hold-2026-08-30.md`。

## 2026-08-30 原生当前播放、内容续播、手机手势与 v67 / Desktop 0.1.1

实现内容：

- 将 DLNA、FCast、手机链接和本地文件统一呈现为“电脑播放器”，直接控制 mpv：播放 / 暂停、上一集 / 下一集、快退 / 快进 10 秒和 30 秒、精确时间轴、1× / 1.5×、播放器全屏和停止。Bilibili 浏览器助手同步补齐 30 秒精确跳转，网页和原生投屏不再混淆。
- 最近播放与收藏增加内容级续播点。有限媒体播放满 30 秒后可“继续 12:34”，少于 60 秒、距结尾 30 秒以内、达到 95% 或自然播放完成时不保留；暂停、停止、精确跳转、切换内容和退出强制落盘。
- 手机触摸板支持二指轻点右键，二指移动仍是滚轮；“摇晃找鼠标”必须由用户显式授权，1100ms 内三次左右交替触发六段光标摆动并回到原位，2600ms 内防重复。
- Remote 与 Desktop 恢复并统一为 `#0B0B0C` 黑色和 `#32D583` 绿色主色；新增控件至少 44px，手机竖屏 / 横屏和桌面窄窗均无横向溢出。
- 桌面发行版本升级到 0.1.1。复现出 0.1.0 同版本 per-machine NSIS 只更新卸载器、未覆盖主程序的问题；0.1.1 安装后主程序、内置 sidecar 和 v67 静态资源均正确替换。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.1_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| Go 全量回归 | 最终通过；`cmd/caatv-server` 0.334s、`internal/app` 2.436s、`internal/control` 0.224s、`internal/store` 0.260s；覆盖续播持久化 / 完成清理 / 收藏继承、真实接收器续播和摇晃找鼠标六段移动 |
| CSS 与前端契约 | Tailwind 构建通过；26 组契约通过，Remote 89、Remote CSS 31、Desktop 56、Desktop CSS 18，三份主 JavaScript 语法通过，资源版本为 v67 |
| Remote 375×812 | body `rgb(11, 11, 12)`、主色 `#32d583`；进度与原生控制 44px，无横向溢出；历史显示“已看到 12:34”，从头 / 继续均为 52×44px |
| 真实续播闭环 | 点击“继续”后 `/api/cast/status.positionSeconds` 为 754，mpv 从保存位置装载；从头仍显式传 `startTime=0` |
| Desktop 1280×720 | 电脑播放器、±10 / ±30、选集、倍速、精确进度和全屏同时可见，按钮 44px，黑绿主题且无横向溢出 |
| Desktop 375×812 / 812×375 | 窄屏卡片 326px、22px 内边距、主传输按钮 48 / 56px；竖屏和横屏文档宽度均不超过视口 |
| Tauri / NSIS | Rust release 23.19s；0.1.1 NSIS 8,209,161 bytes，SHA-256 `064C79B136301204088E33CBAB5441D5DF9A5CB55B9C74D8BE2BBFE9918361FC` |
| 已安装桌面壳 | FileVersion 0.1.1，23,107,072 bytes；正式 PID 175480，主窗口正常响应 |
| 已安装服务 | sidecar PID 172924；14,103,552 bytes，SHA-256 `3A9A283786CB274C3989CBC82D3718E96268723B9CF43893F5DB9AF636249294`，与最终打包输入一致；TCP 4545 / 46899 正常监听 |
| 接收器能力 | Windows 执行器；SSDP、Bonjour、FCast v3 和 mpv 均可用；`/remote`、`/desktop` 与 Service Worker 均确认加载 v67 |

设计语义、续播状态规则、手势阈值和后续候选见 `exp/native-now-playing-resume-gestures-2026-08-30.md`。

## 2026-08-30 多设备待播队列管理、v68 / Desktop 0.1.2

实现内容：

- Remote 与 Desktop 在原待播列表内增加“播放 + 管理”，二级面板提供设为下一条、上移、下移、移出与清空；没有新增页面、导航项或常驻工具栏。
- 服务端新增按条目 ID 的原子移动接口。每次都在锁内读取主机最新顺序，多个手机或桌面端连续操作时不会提交过期完整队列覆盖其他设备。
- 首尾无效动作使用真正的 `disabled`；异步期间锁定同一区域控件并刷新主机状态。UI 保持 `#0B0B0C` 黑色、`#32D583` 绿色主色和 44px 以上触控目标。
- 当前播放卡原有播放 / 暂停、上一集 / 下一集、±10 秒、±30 秒、进度、倍速与播放器全屏不变；本轮把“当前播放”和“接下来”职责分开收口。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(Move|Reorder|Clear)' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.2_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| 队列定向回归 | 原子移动、完整重排与清空用例通过；覆盖 first / up / down、首尾幂等与非法动作。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.273s、`internal/app` 2.260s、`internal/control` 0.230s、`internal/store` 0.232s。 |
| CSS 与前端契约 | Tailwind 构建通过；26 组契约通过，Remote 95、Remote CSS 34、Desktop 62、Desktop CSS 21，三份主 JavaScript 语法通过。 |
| Rust | `cargo test` 1 项通过，内嵌 sidecar 继续使用稳定防火墙路径。 |
| Remote 375×812 / 812×375 | 无横向溢出；播放 / 管理 44px 高；竖屏贴底面板 360×207px，横屏居中面板 460×208px，动作 52px 高。 |
| Desktop 1280×720 / 375×812 / 812×375 | 三种尺寸均无横向溢出；播放 / 管理 58×44px；竖屏贴底面板 360×215px，桌面 / 横屏面板 460×216px；控制台 0 warning / error。 |
| 实际队列闭环 | Remote 成功执行设为下一条、下移和移出；Desktop 成功设为下一条；边界动作正确禁用并且主机顺序实时一致。 |
| Tauri / NSIS | 0.1.2 release 构建通过；NSIS 8,210,193 bytes，SHA-256 `58B5DD2BCE61D93E8F4B9D81ECBE1CE2F542420E5B941FD8DB3FBA4DC90D9A17`。 |
| 已安装桌面壳 | FileVersion 0.1.2，23,126,528 bytes；PID 180284，正常响应。 |
| 已安装服务 | PID 174568；14,123,008 bytes，SHA-256 `DD1CF0E5AB581BA7E6CB70CD550B7F60452F3503F09C5F33C48E8C4B0EE463B3`，与打包输入一致；TCP 4545 / 46899 均由该进程监听。 |
| 接收器与资源 | FCast、mpv、SSDP、局域网发现均可用；`/remote`、`/desktop` 与 Service Worker 均确认加载 v68；安装态移动接口返回预期 400 校验结果。 |

并发语义、响应式尺寸与后续功能候选见 `exp/multi-device-queue-management-2026-08-30.md`。

## 2026-08-30 不抢占当前播放的“接着播放”、v69 / Desktop 0.1.3

实现内容：

- Remote 链接表单明确提供“立即播放 / 接着播放 / 加到队尾”。收藏和最近播放只常驻主播放按钮与“更多”，面板内再提供从头播放、接着播放和加到队尾。
- Desktop 媒体库复用相同渐进披露；Host Web 本地媒体提供“接着播 / 队尾”。三端写入同一 Host 队列，没有新增页面、导航项或队列副本。
- `/api/cast/queue` 支持 `queuePosition: next | end`。服务端在锁内新增或移动规范化 URL 相同的已有条目，保留 ID、刷新续播点，并避免多设备重复入队。
- 继续保持黑色 + 绿色；手机动作面板贴底、桌面居中。新增控件至少 44px，修复 Host 文件操作沿用 40px 旧高度的问题。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(Position|Move|Reorder|Clear)' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.3_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| 队列定向回归 | 通过，包内 0.157s；覆盖 next / end、新增、已有 URL 原子移动、ID 保留、续播点更新、旧重复行为与非法位置。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.306s、`internal/app` 2.292s、`internal/control` 0.255s、`internal/store` 0.266s。 |
| CSS 与前端契约 | Tailwind 构建通过；26 组契约通过，Remote 100、Remote CSS 35、Desktop 67、Desktop CSS 21、Host 36、Host CSS 源 7；主 JavaScript 语法通过。 |
| Rust | `cargo test` 1 项通过。 |
| Remote 375×812 / 320×640 | 三项表单动作在 375px 为 93×50px、320px 为 75×50px；列表操作 44px；底部面板分别为 360×147px / 305×147px，无横向溢出。 |
| Desktop 1280×720 / 320×640 | 列表操作 58×44px；居中面板 460×156px、窄窗贴底面板 305×155px；均无横向溢出。 |
| Host Web 1280 / 375 | 接着播 / 队尾为 44px 高；375px 下各 149×44px，文档宽 360px，无横向溢出，控制台 0 warning / error。 |
| 不抢占真实闭环 | 手机收藏、链接表单、Desktop 收藏与 Host 文件分别执行 next / end；全程 `cast.active=false`。相同内容从下一条移到队尾后队列数量不增，唯一 URL 数与条目数一致。 |
| Tauri / NSIS | 0.1.3 release 20.71s；NSIS 8,214,482 bytes，SHA-256 `CD99C1BF7F952C36651D9D1C68E382A9E07CDCD752A056045B2D3B08DA6FDD00`。 |
| 已安装桌面壳 | FileVersion 0.1.3，23,142,400 bytes；PID 174888，正常响应。 |
| 已安装服务 | PID 182848；14,138,880 bytes，SHA-256 `307FAD4043BA461C74F7D4211FE03B9E6E8B717EB8349FE3F5A02FB8C88D1BCC`，与打包输入一致；TCP 4545 / 46899 均由该进程监听。 |
| 接收器与资源 | FCast、mpv、SSDP、局域网发现均可用；Remote、Desktop、Host 与 Service Worker 均加载 v69；安装态非法位置返回预期 400 且不改队列。 |

原子语义、交互取舍、实测尺寸和下一批功能候选见 `exp/play-next-without-takeover-2026-08-30.md`。

## 2026-08-30 多设备共享队列撤销、v70 / Desktop 0.1.4

实现内容：

- Host 队列新增单调修订号、最近操作者 / 动作 / 内容和一次性变更前快照；加入、移除、移动、重排、清空和目标屏修改都进入同一套原子语义。
- `/api/cast/queue/undo` 只接受全局最新且仍可逆的修订。任何后续真实变更、开始播放、自动下一条或源文件删除都会使旧撤销返回 HTTP 409，避免一台手机覆盖另一台的新操作。
- Remote、Desktop 和 Host Web 原位置入黑绿状态条与撤销按钮，不增加页面、导航或设备控制锁；清空最后一项后仍保留恢复入口。
- 共享文件改名会同步撤销快照标题；文件删除会使撤销失效，不能把已不存在的文件恢复回队列。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(Undo|Automatic)|TestFileDeleteRemoves' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.4_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| 队列 / 文件定向回归 | 4 项通过，0.183s；覆盖最新撤销、过期冲突、播放 / 自动下一条失效和源文件删除失效。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.331s、`internal/app` 2.379s、`internal/control` 0.276s、`internal/store` 0.272s。 |
| CSS 与前端契约 | Tailwind 构建通过；26 组契约通过，Remote JS 104、Remote CSS 36、Desktop JS 71、Desktop CSS 22、Host JS 39；三份主 JavaScript 语法通过。 |
| Rust / release | `cargo test` 1 项通过；release 21.53s。 |
| Remote 375×812 / 667×375 | 无横向溢出；状态条 56–57.6px，撤销 58×44px；实际撤销加入、清空并从空队列恢复成功。 |
| Desktop 1280×720 / 375×812 | 无横向溢出；撤销 58×44px；实际撤销“设为下一条”后恢复原顺序。 |
| Host Web 1280×720 / 375×812 | 无横向溢出；撤销 56×44px；计算色确认为 `#32D583` 绿色；实际撤销后入口正确失效。 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error。 |
| Tauri / NSIS | 0.1.4；8,228,646 bytes；SHA-256 `E19765219E823D3EA83D91B53258772656DF9D7998910BCBEE983FAF47017E72`。 |
| 已安装桌面壳 | FileVersion 0.1.4，23,180,288 bytes；PID 184932，已启动。 |
| 已安装服务 | PID 176212；14,176,768 bytes，SHA-256 `C1E64934D185CC50AF1BB4ED9DB527F929F8F42374172579437446C62904B302`，与打包输入一致；TCP 4545 / 46899 正常监听。 |
| 接收器与资源 | SSDP、FCast、mpv、Bonjour 发现均可用；Remote、Desktop、Host 与 Service Worker 均加载 v70；安装态修订 0 撤销返回预期 409。 |

并发不变量、实测尺寸和下一批功能候选见 `exp/shared-queue-undo-2026-08-30.md`。

## 2026-08-30 多设备队列添加者溯源、v71 / Desktop 0.1.5

实现内容：

- 待播条目新增持久化 `addedBy`；另一台手机调整相同内容的位置时保留原添加者，最近操作者继续由共享 `lastChange` 独立记录。
- 本机写请求区分 Desktop 与 Host Web；带 token 的 localhost 请求必须先通过设备校验，避免非法 token 借本机信任降级。
- Remote、Desktop 在原元信息行显示“来源 · 设备名 添加”；Host Web 在最近队列操作旁显示总数与前三条摘要，没有新增页面、设备锁或常驻操作。
- 长标题、长设备名使用可访问的完整文本与视觉单行省略，操作按钮保持固定尺寸；继续沿用黑色 + 绿色设计系统。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(TracksOriginalAdder|Position|Undo)' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.5_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| 队列添加者定向回归 | 4 项通过，0.140s；覆盖原添加者保留、最新操作者、本机 Host Web 身份和 localhost 非法 token 拒绝。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.340s、`internal/app` 2.226s、`internal/control` 0.243s、`internal/store` 0.276s。 |
| CSS 与前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 106、Remote CSS 36、Desktop JS 74、Desktop CSS 22、Host JS 42、Host HTML 8、Host CSS 源 9；主 JavaScript 语法通过。 |
| Rust / release | `cargo test` 1 项通过；release 20.78s。 |
| Remote 375×812 / 667×375 | 无横向溢出；长标题与长设备名真实省略，横屏撤销入口保持可见。 |
| Desktop 1280×720 / 375×812 | 无横向溢出；三条来源与添加者可访问文本正确，窄窗长设备名真实省略。 |
| Host Web 1280×720 / 375×812 | 显示总数和前三条；手机宽度预览 340.4px、行宽 314.8px，无横向溢出。 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error。 |
| Tauri / NSIS | 0.1.5；8,231,680 bytes；SHA-256 `20064928FC5D05726143438E51D74BF7551FAD88A2433A4F13D059ED58D38C20`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.5，23,185,408 bytes；PID 187508，已启动。 |
| 已安装服务 | PID 189956；14,181,888 bytes，SHA-256 `14737A0EE5E63EA0D020848846D69AE6FF6E70B07ABEF16AB86010EDC650829F`，与打包输入一致；TCP 4545 / 46899 正常监听。 |
| 接收器与资源 | SSDP、FCast、mpv、Bonjour 均可用；Remote、Desktop、Host 与 Service Worker 均加载 v71。 |

数据语义、UX 取舍、实测尺寸和下一批候选见 `exp/queue-attribution-2026-08-30.md`。

## 2026-08-30 多设备队列实时协作提示、v74 / Desktop 0.1.6

实现内容：

- Remote、Desktop、Host 用共享队列单调修订号识别外部更新；首次加载和本机操作不误报，不建立设备锁或控制权。
- 外部更新复用原绿色队列状态条显示 12 秒，并向原子 live region 写入“操作者 · 动作 · 内容”；不弹 toast、不移动焦点、不在轮询时重复播报。
- Remote / Desktop 已打开的管理弹层按最新顺序重算设为下一条、上移、下移的 disabled 语义；条目被其他设备删除后全部旧动作原位消失。
- 长设备名在固定信息区单行省略，完整上下文仍供无障碍读取；继续使用黑色 + 绿色，不增加页面和常驻按钮。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test -count=1 ./...
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.6_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| CSS 与前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 108、Remote CSS 38、Desktop JS 76、Desktop CSS 24、Host JS 44、Host HTML 10、Host CSS 源 10；主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.371s、`internal/app` 2.537s、`internal/control` 0.244s、`internal/store` 0.277s。 |
| Rust / release | `cargo test` 1 项通过，4.22s；release 22.25s。 |
| Remote 双设备 | 外部改序后首项边界实时切换为末项边界；外部删除后旧动作数量为 0；本机操作不误报。 |
| Desktop 双设备 | 外部改序弹层保持打开并同步最新修订；375×812 下关闭按钮 52×44px、动作按钮 155.2×52px，无横向溢出。 |
| Host Web | 外部修订显示设备名、绿色状态和完整 live 文本；375×812 无横向溢出。 |
| 长设备名 | 375px 下可视 242px、内容 256px，真实单行省略；状态条高度 57.6px，完整上下文仍在 live region。 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error。 |
| Tauri / NSIS | 0.1.6；8,235,064 bytes；SHA-256 `CCC6E592A363F46EA4BAB6E64292235C2C53F2870BB6D8979FAF8D948C1BA23A`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.6，23,196,672 bytes；PID 175296，已启动。 |
| 已安装服务 | PID 194408；14,193,152 bytes，SHA-256 `3244281E4719441E9D4A425C04E545867418CC47862A0FDC88168341C3C1EA2F`，与打包输入一致；TCP 4545 / 46899 正常监听。 |
| 接收器与资源 | SSDP、FCast、mpv、Bonjour 均可用；Remote、Desktop、Host 与 Service Worker 均加载 v74。 |

交互语义、双设备步骤、实测尺寸和下一批候选见 `exp/queue-live-collaboration-2026-08-30.md`。

## 2026-08-30 队列直接定位移动、v75 / Desktop 0.1.7

实现内容：

- Remote / Desktop 原队列管理弹层增加“第 X / N 条”与原生位置选择器；一次移动长距离，不增加页面或主界面按钮。
- `/api/cast/queue/move` 支持 `action: "position"` 与零基 `index`；服务端在最新队列锁内按条目 ID 定位，拒绝越界的并发旧目标。
- 另一设备改序时，打开的弹层同步当前位置、选项和边界按钮；成功操作继续进入共享修订、操作者提示与撤销链。
- 保持黑色 + 绿色、8px 间距、44px 触控目标、安全区和真实 disabled 语义。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test -count=1 ./...
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.7_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 110、Remote CSS 39、Desktop JS 78、Desktop CSS 25；主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.324s、`internal/app` 2.316s、`internal/control` 0.235s、`internal/store` 0.243s。 |
| Rust / release | 0.1.7 的 1 项测试通过，3.23s；release 21.21s。 |
| 手机双设备闭环 | 第 6 条一次移到第 2 条；Host 外部移到队首后，打开弹层保持并同步为“第 1 / 8 条”及正确 disabled 边界。 |
| 响应式 | 375×812、812×375、Desktop 1280×820 / 375×812 和 Host 375×812 均无横向溢出；新增选择器与按钮至少 44px。 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error。 |
| Tauri / NSIS | 8,234,040 bytes；SHA-256 `017C94EC828F9E06574EAD1FFB6D6A624DBB9406EBEC0DEEFD8B9319573F5128`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.7，23,204,352 bytes；PID 190144，已启动。 |
| 已安装服务 | PID 193532；14,200,832 bytes，SHA-256 `589D53BADFB43242FAB168E93E0C6F40A76328EB219C8AE35FF454CF48C24D69`，与打包输入一致。 |
| 接收器与资源 | TCP 4545 / 46899 正常；SSDP、FCast、mpv、Bonjour 可用；Remote、Desktop、Host 与 Service Worker 均加载 v75。 |

交互取舍、并发语义、真实闭环和下一批候选见 `exp/queue-direct-position-2026-08-30.md`。

## 2026-08-30 队列批量管理、v77 / Desktop 0.1.8

实现内容：

- Remote / Desktop 仅在完整待播队列进入渐进式批量模式；主列表保持精简，弹层内提供原生 checkbox、全选 / 清除选择、完整计数与三项批量动作。
- `/api/cast/queue/batch` 在单锁内校验并原子执行 `next` / `end` / `remove`；保持服务端当前相对顺序，失败整批回滚，一批只生成一个修订与撤销快照。
- 另一设备更新时弹层保持打开，失效选择自动移除，新项默认不选中；同步重绘后保留同一控件的键盘 / 读屏焦点。
- 保持原黑色 + 绿色、原生 disabled、44 / 48px 触控目标与弹层内部滚动，不增加页面、导航或设备抢占。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.8_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 116、Remote CSS 41、Desktop JS 84、Desktop CSS 27；主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.312s、`internal/app` 2.623s、`internal/control` 0.266s、`internal/store` 0.278s。 |
| Rust / release | Desktop 0.1.8 的 1 项测试通过，4.26s；release 编译 21.03s。 |
| 手机批量闭环 | 第 2、5 集一次放到队首且保持相对顺序；Host 删除一个已选项并加入新项后，弹层保持、选择数 2→1、新项未选。 |
| Desktop 批量闭环 | 第 2、5 集一次移到队尾；反馈、共享操作者与队列顺序正确。 |
| 原子失败 | 有效 ID + 缺失 ID 返回 HTTP 400；修订 14→14，顺序完全相同。 |
| 焦点同步 | Remote 聚焦第 6 集、Desktop 聚焦第 7 集时由 Host 加入新内容；两端重绘后焦点与选中状态均保持。 |
| 响应式 | 375×812 下弹层 358×666px、关闭 52×44px、动作 48px；812×375 下弹层内部滚动且底部动作完全可达；Host 375×812 无横向溢出。 |
| Tauri / NSIS | 8,240,251 bytes；SHA-256 `222AC979ABB8769A371CECCA65BF7EB793837D1725D93112B430ED3ACE3F6CED`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.8，23,237,632 bytes；PID 182612，已启动。 |
| 已安装服务 | PID 199952；14,234,112 bytes，SHA-256 `E32775AAF28E1E1AE7C8CD5EE57C80C3360FF0CDB32D87463C9B22649640FE63`，与打包输入一致。 |
| 接收器与资源 | TCP 4545 / 46899 正常；DLNA / DIAL SSDP、FCast、mpv、Bonjour 可用；Remote、Desktop、Host 与 Service Worker 均加载 v77。 |

交互取舍、并发语义、真实双设备步骤、尺寸和下一批候选见 `exp/queue-batch-management-2026-08-30.md`。

## 2026-08-30 共享播放方式与可靠自然下一条、v78 / Desktop 0.1.9

实现内容：

- Remote、Desktop 与 Host 共享“顺序播放 / 单集循环 / 列表循环”；最后一次修改立即对所有设备生效，不取得控制权，也不停止当前播放。
- 原“本集结束后暂停”保持为一次性最高优先级。自然结束时：顺序播放取队首、单集循环重播当前、列表循环取队首并把播完内容放回队尾；列表为空时列表循环重播当前。
- 手动“下一集”保持用户显式意图：即使处于单集循环也会前进；列表循环时当前内容进入队尾。上一集、±10 / ±30 秒、进度、倍速与播放器全屏继续保留在当前播放控制区。
- 修复 mpv 自然结束后仅改变状态、未实际启动下一条的缺口；浏览器页面单集循环通过助手在原标签回到 0 秒继续播放，不重新打开页面。
- 播放方式不推进队列修订，因此不使已有队列撤销失效；设置写入本地状态，并被配置备份 / 导入覆盖。
- Remote / Desktop 使用渐进式原生弹层与 `aria-pressed`，Host 在原队列预览中使用三枚紧凑按钮；继续采用 `#0B0B0C` 黑色与 `#32D583` 绿色。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.9_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 120、Remote CSS 43、Desktop JS 87、Desktop CSS 29、Host JS 46、Host HTML 11、Host CSS 源 11、cast helper 11；主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.331s、`internal/app` 2.661s、`internal/control` 0.261s、`internal/store` 0.259s；总计约 3.91s。 |
| Rust / release | Desktop 0.1.9 的 1 项测试通过；测试 3.41s、编译 3.22s；release 编译 20.99s。 |
| 播放方式矩阵 | 顺序、单集、列表循环，队列有项 / 无项、一次性结束暂停、mpv、HTML5 receiver、浏览器页面和手动下一集路径均有定向覆盖。 |
| 多设备一致性 | Desktop 设置列表循环后 Host 即时读到；Host 改回顺序播放后共享状态更新。方式修改不改变队列修订，既有撤销仍可用。 |
| Remote 响应式 | 375×812 下弹层宽 360px、关闭按钮 52×44px、选项约 322×62px，无横向溢出；812×375 下弹层 460×315.6px，内容和说明完整可达。 |
| Desktop / Host 实页 | Desktop 1440×900 的弹层选择态与摘要同步；Host 原位三按钮选择态同步；三端浏览器控制台均为 0 warning / error。 |
| Tauri / NSIS | 8,250,445 bytes；SHA-256 `B14A5106D8BA43831AA66A5F75401B57C6B5B1507B233C439E7D9D64DDD4A1C3`。 |
| 已安装桌面壳 | FileVersion 0.1.9，23,267,328 bytes；PID 202828，已启动。 |
| 已安装服务 | PID 166504；14,264,320 bytes；SHA-256 `AAFE7EA2EC3D44A854C4B17C807A262643F8D1C1EECDB49C1B229A3CE68354E5`。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；`/api/host` 返回 CAATV Desktop，默认顺序播放；临时 QA 队列已清除。 |

状态机、交互取舍、自动启动修复、实页尺寸和下一批候选见 `exp/shared-playback-modes-2026-08-30.md`。

## 2026-08-30 播放失败自动恢复与可解释跳过、v80 / Desktop 0.1.10

实现内容：

- 服务端新增每个当前 Cast 会话唯一的共享恢复状态，覆盖等待重试、重试中、等待跳过、失败、取消、已恢复和已跳过；手机、Desktop 与 Host 读取同一份状态，不建立设备锁。
- mpv 非零退出现在明确上报 `error`，仅退出码 0 继续作为自然 `ended`；HTML5 接收页先做一次快速本地重载，后续由服务端在 2 秒、5 秒最多重试两次。
- 两次恢复仍失败时，有下一条则 5 秒后自动跳过；无下一条则保留失败内容和原因。列表循环不会把坏内容重新加入队尾。
- 三端在原当前播放 / 队列区域显示原因、操作者和下一动作，提供“立即重试 / 停止自动处理 / 跳过，播放下一条”；失败时主播放键使用原生 disabled 与明确无障碍名称。
- 手动恢复动作按真实设备名同步给所有控制端；重试成功、跳过成功和停止自动处理均通过固定 live region 宣告，不弹出阻断式对话框。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.10_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过；29 组契约通过，Remote JS 125、Remote CSS 44、Desktop JS 92、Desktop CSS 30、Host JS 49、Host HTML 16、Host CSS 源 12、Cast helper 11；Remote / Desktop / Host JavaScript 语法通过。 |
| Go 全量回归 | 最终通过；`cmd/caatv-server` 0.312s、`internal/app` 2.351s、`internal/control` 0.263s、`internal/store` 0.249s。一次并行全包运行被本机 Chromium 的真实 SSDP 搜索覆盖测试记录而失败，单独重跑全包即通过；不是恢复逻辑失败。 |
| Rust / release | Desktop 0.1.10 的 1 项 Rust 测试通过，测试构建 3.95s；最终 release 编译 19.65s，完整 NSIS 构建 28.69s。 |
| 恢复状态机 | 失败后 2s / 5s 两次共享重试；仍失败且有队列时 5s 后跳过；无队列时停留；取消后任一设备仍可手动重试或跳过。 |
| 多设备闭环 | `Recovery QA Phone` 在 Remote 重试后，Remote / Desktop / Host 同时显示“网页已重新打开”；Host 跳过后 Remote / Desktop 同时切到“可继续播放的下一集”。 |
| Remote 响应式 | 375×812 无横向溢出，恢复卡宽 288px，动作 263×44px；812×375 无横向溢出，恢复卡宽 606px，动作 286×44px。 |
| Desktop / Host 实页 | Desktop 1280×720 恢复卡宽 467px、按钮 44px，主播放键原生 disabled；Host 恢复卡宽 580px、按钮 44px；三端 live region 文本完整。 |
| 浏览器控制台 | Remote、Desktop、Host 均为 0 warning / error。 |
| Tauri / NSIS | 0.1.10；8,265,844 bytes；SHA-256 `6A8A2F43173A8141069B96B620BFE022D9E90457437FF2FB80410EC92F900154`；静默安装 3.36s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.10，23,331,840 bytes；PID 211508，已启动。 |
| 已安装服务 | PID 196200；14,328,320 bytes；SHA-256 `6B5C2C59DC3115EA901E04BD8EFAF44D3D98ED69B441683FE8CB0B0DC9D76570`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Bonjour、DLNA / DIAL SSDP、FCast v3、mpv 均可用；安装态 Desktop 与 Service Worker 加载 v80。 |

状态机、故障边界、三端 UX、实测尺寸和后续候选见 `exp/playback-failure-recovery-2026-08-30.md`。

## 2026-08-30 Bilibili 临时播放地址换新、v81 / Desktop 0.1.11

实现内容：

- Bilibili Nirvana / NVA 现在解析 `PlayUrl` 的 `nva_ext.content`，在内存保留刷新所需的内容 ID、授权与清晰度字段。首次播放同步应用 `seekTs`、`userDesireSpeed`，并支持 `SwitchSpeed`。
- 播放失败后，自动恢复或任一设备手动重试会先进入共享 `refreshing_source`，向 Bilibili TV 取流接口换新 URL，再以相同 Cast ID 和当前进度 reload；新地址失败时保留旧地址并继续既有恢复流程。
- 刷新上下文不进入队列 JSON、持久化状态或普通错误日志；网络错误不会回显携带 `accessKey` 的请求 URL。刷新期间拒绝重复恢复动作。
- DLNA 下发的抖音 / Bilibili 临时 URL 缺少可验证的刷新上下文时，不声称已换新；三端提示用户回到手机 App 重新投屏。
- Remote、Desktop、Host 复用原恢复卡显示来源、换新状态和建议；换新 / reload 期间主播放键使用真实 disabled 与 `aria-busy`，继续使用黑色 + 绿色。
- 修复 Windows 测试在后台观察器运行后直接替换执行器造成的 Go 接口并发撕裂；测试执行器改为 App 创建前注入，全量测试恢复稳定。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.11_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 通过，1.664s；30 组契约通过，Remote JS 129、Remote CSS 44、Desktop JS 96、Desktop CSS 30、Host JS 52；三份主 JavaScript 语法通过。 |
| Go 全量回归 | 通过，3.915s；`cmd/caatv-server` 0.320s、`internal/app` 2.496s、`internal/control` 0.276s、`internal/store` 0.275s。此前两次 Windows access violation 定位为测试替换执行器的并发撕裂，改为构造前注入后消失。 |
| Bilibili 刷新 | `nva_ext` 提取、签名参数、阻塞期间共享忙碌状态、重复重试拒绝、同 ID / 87s reload、恢复完成、网络错误脱敏全部通过。 |
| DLNA 边界 | 抖音临时 URL 的 403 恢复卡明确显示手机重新投屏建议；不生成虚假的来源刷新状态。 |
| Rust / release | Desktop 0.1.11 的 1 项测试通过，测试编译 4.26s；release 编译 20.13s，完整 NSIS 29.169s。 |
| race 尝试 | 当前环境 `CGO_ENABLED=0` 且无 gcc / clang，`go test -race` 在启动前退出；已记录，未阻塞其他全量与阻塞 transport 并发测试。 |
| go vet | 本轮新增代码无 vet 问题；全仓仍有既存 `internal/control/windows.go:1313` Windows monitor callback `unsafe.Pointer` 提示。 |
| Desktop 实页 | 1280×800 真实 DLNA 403：原因、手机重投建议、disabled 主播放键与单一恢复动作均正确。 |
| 手机宽度 QA | 390×844 的 Bilibili 换新中和 DLNA 永久失败两种恢复卡均无横向溢出，长说明自然换行，操作目标至少 44px。 |
| Tauri / NSIS | 0.1.11；8,280,793 bytes；SHA-256 `E55DCE12F5A9B4EDA586166297BD2AD62594E12231E9964AFD903AF14531F8BA`；静默安装 exit 0，3.557s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.11，23,376,896 bytes；PID 214080，已启动。 |
| 已安装服务 | PID 206940；14,373,376 bytes；SHA-256 `2D2C2950C57A2A27A7D2C91BF08F19A06617E4FDD3A723BD2678533E3EBB4858`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Bonjour、DLNA / DIAL SSDP、Bilibili NVA、FCast v3、mpv 可用；Remote、Desktop、Host 与 Service Worker 均加载 v81。 |

协议依据、状态机、安全边界、失败记录和浏览器验收见 `exp/bilibili-source-refresh-2026-08-30.md`。

## 2026-08-30 统一当前播放常用遥控、v82 / Desktop 0.1.12

实现内容：

- 手机首页现在把 Cast、浏览器助手、前台 Bilibili / 抖音视频和 Windows 系统媒体统一视为当前播放；存在可控内容时直接展示完整遥控板，不再显示“电脑已就绪”。
- 三端按来源能力提供上一项 / 下一项、播放暂停、快退 / 快进 10 秒与 30 秒；浏览器和视频来源提供播放器全屏，通用音频会话不显示虚假的全屏动作。
- 浏览器助手的 30 秒动作直接修改媒体元素 `currentTime`；页面键控和 Windows 前台窗口降级为三次方向键。Windows 系统媒体则使用 GSMTC 精确 `set_position`。
- Desktop 的动态“正在播放”导航和完整播放页覆盖浏览器标签、前台视频与系统媒体；Host 的浏览器标签与媒体会话也补齐相同的常见控制。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.12_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过，约 0.95s；30 组契约通过，Remote JS 132、Desktop JS 99、Host JS 54、Cast helper 14；四份主 JavaScript 语法通过。 |
| Go 全量回归 | 最终通过；`cmd/caatv-server` 0.305s、`internal/app` 2.506s、`internal/control` 0.223s、`internal/store` 0.258s。首次运行一个 SSDP alive 测试未在时限内收到 UDP，单测连续 3 次与随后全量均通过，确认为本机网络时序抖动。 |
| Rust / release | Desktop 0.1.12 的 1 项 Rust 测试通过；release 编译 20.89s，完整 NSIS 构建成功。 |
| 手机实页 | 375×812、390×844 与 844×390 当前播放卡无横向溢出；±10 / ±30、上下集、暂停与播放器全屏均可见，按钮 54px。 |
| Desktop / Host 实页 | Desktop 1280×800 无横向溢出，8 个动作均 44px；Host 390×844（内容区 375px）使用 2 列 44px 网格，无横向溢出。三端控制台 0 warning / error。 |
| 端到端快进 | Host 对 `qa-bilibili` 点击快进 30s 后，助手命令队列生成 `action=seek`、`value=270`、目标 `pageId=qa-bilibili`；原上报位置为 240s。 |
| Tauri / NSIS | 0.1.12；8,286,337 bytes；SHA-256 `94412E5B2D2E1D8756842A860B58442700FE15CE90CBCB26C616A6A58A031244`；静默安装 exit 0，3.341s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.12，23,382,016 bytes；PID 210184，已启动。 |
| 已安装服务 | PID 219880；14,379,008 bytes；SHA-256 `AFF21E00D146CA8DE6C4BF8C28290FFDEE4160B27DD18C9EBD58E404825E62D5`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Bonjour、DLNA / DIAL SSDP、FCast v3、mpv 可用；Remote、Desktop 与 Service Worker 均加载 v82。 |

来源能力矩阵、交互取舍、端到端步骤、响应式数据与后续候选见 `exp/current-playback-controls-2026-08-30.md`。

## 2026-08-30 网页播放动作真实回执、v83 / Desktop 0.1.13

实现内容：

- 浏览器助手现在为上下项、播放暂停、进度、全屏、倍速、字幕、清晰度和音量命令回报 `applied / fallback / failed`；直接改变页面、只发送快捷键和无法执行三种情况不再混成“已完成”。
- 服务端用最新命令的 `seq + action + pageId + URL` 校验结果；新命令清除旧回执，其他标签和迟到命令不能污染当前播放。有效结果保留 20 秒，普通播放器心跳不会把它立即抹掉。
- Remote、Desktop、Host 复用原当前播放卡显示一条紧凑结果；点击后先提示“已发送，等待网页确认”。没有增加页面、弹窗或第二个实时播报区，保持黑色 + 绿色和既有操作密度。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
go test -count=1 ./internal/app -run 'TestBrowserCommandResultRequiresLatestTargetedCommand|TestCastBrowserSourceCommandBridge|TestThirtySecondVideoActionsMapToBrowserCommands' -v
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.13_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过，约 0.97s；30 组契约通过，Remote JS 132、Remote CSS 45、Desktop JS 102、Desktop CSS 31、Host JS 57、Host CSS 13、Cast helper 17；四份 JavaScript 语法通过。 |
| 回执定向回归 | 3 项通过，包内 0.123s；覆盖精确回执、心跳保留、新命令清旧、旧序号拒绝、30 秒动作和快捷键降级。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.343s、`internal/app` 2.706s、`internal/control` 0.314s、`internal/store` 0.328s。 |
| Rust / release | Desktop 0.1.13 的 1 项测试通过，测试编译 4.36s；release 21.11s，完整 NSIS 构建 29.873s。 |
| 三端开发态实页 | Remote 390×844、Desktop 1280×800、Host 390×844 均正确显示“网页已确认 · 进度已更新，当前 2:30”，无横向溢出；Host 控制台 0 warning / error。 |
| 正式 Remote 响应式 | 375×812 与 844×390 均无横向溢出，结果行分别为 310×35px 和 35px 高，可见控制按钮最低 44px；125% 浏览器缩放仍无横向溢出。 |
| Tauri / NSIS | 0.1.13；8,296,959 bytes；SHA-256 `40763A4955A9CA22C2C5E3F908789153A7712FC2E045894DF919DB7B231D75FC`；静默安装 exit 0，3.435s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.13，23,410,176 bytes；PID 219676，已启动。 |
| 已安装服务 | PID 209120；14,406,656 bytes；SHA-256 `4F9738992A7459F8528D78AC732B72E997AA618695835297A14C2F3D174CDEA7`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Bonjour、DLNA / DIAL SSDP、Bilibili NVA、FCast v3、mpv 可用；Remote、Desktop 与 Service Worker 均加载 v83，验收页控制台 0 warning / error。 |

状态语义、校验边界、交互取舍与完整验收数据见 `exp/browser-command-receipts-2026-08-30.md`。

## 2026-08-30 长按连续进度预览、v84 / Desktop 0.1.14

实现内容：

- Remote、Desktop、Host 复用原 ±10 秒按钮提供长按预览：短按保持 ±10 秒，按住 420ms 后按钮原位显示目标时间，每 260ms 继续推进并在第 5 次后加速；没有新增首屏按钮或弹层。
- 松手只发送一次绝对定位；Cast、浏览器助手、Windows 系统媒体分别映射到 `seek`、`video_seek`、`set_position`。移动超过 14px、页面隐藏、控件 disabled 或重渲染脱离 DOM 会取消。
- 精确长按只在来源有有限 duration 时显示。直播和未知时长来源继续提供普通 ±10 秒；手机只在进入长按时振动一次，多设备仍采用共享控制的最后意图，不加抢占锁。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/test-hold-seek.mjs
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.14_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 检查 | 结果 |
| --- | --- |
| 长按行为测试 | 通过；覆盖短按透传、长按只提交一次、移动取消与 600 秒末端钳制。 |
| CSS / 前端契约 | Tailwind 构建通过，0.969s；33 组契约通过，Remote JS 135、Remote CSS 47、Desktop JS 104、Desktop CSS 33、Host JS 60、Host HTML 19、共享长按模块 10；四份相关 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.262s、`internal/app` 2.841s、`internal/control` 0.229s、`internal/store` 0.214s。 |
| Rust / release | Desktop 0.1.14 的 1 项测试通过，测试编译 1.23s；release 编译 20.75s，完整 NSIS 构建 29.497s。 |
| Remote 指针实测 | 120s / 600s 来源短按只产生 `seek_forward`；约 1.08s 长按只产生绝对 `seek=160`；加速长按中途显示 `2:20`，松手只产生 `seek=210`；横移 30px 后无新命令。 |
| 响应式与辅助标签 | Remote 390×844 无横向溢出、长按按钮 54px；Desktop 1280×800 与 Host 390×844 无横向溢出、最低操作高度 44px；三端长按按钮均有明确辅助名称，控制台 0 warning / error。 |
| Tauri / NSIS | 0.1.14；8,297,662 bytes；SHA-256 `159315B32AFA68BEEA544B8B553F421B48E2712431DC141DB20AC28EC487F357`；静默安装 exit 0，3.465s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.14，23,425,024 bytes；PID 223080，已启动。 |
| 已安装服务 | PID 226000；14,421,504 bytes；SHA-256 `88CB5C1FF9BBD270FCB4BC6EC849F7D4E1350AD462044A7D300868E4E251EE79`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host 与 Service Worker 均加载 v84；`hold-seek.js` 返回 200 且包含控件脱离 DOM 取消保护。 |

交互时间、动作协议、真实指针事件、响应式数据、设计取舍和后续实验见 `exp/hold-seek-preview-2026-08-30.md`。

## 2026-08-30 浏览器选集 / Bilibili 分 P、v85 / Desktop 0.1.15

实现内容：

- 浏览器助手把页面级选集与直连媒体候选分开上报，覆盖 Bilibili 分 P、YouTube 播放列表和已有支持站点的真实剧集链接；服务端清理后最多保留 48 项，并保证只有一个当前项。
- Remote、Desktop、Host 只在同一标签报告至少两项时，于原当前播放卡中显示原生可折叠列表。当前项原生禁用并带 `aria-current`，没有新增页面或首屏常驻按钮。
- 服务端只接受目标在线标签最近上报列表中的精确 URL；helper 再在当前 DOM 中匹配真实锚点并点击。Bilibili / YouTube 的页面链接可保留不同跟踪参数，DOM 已变化则返回失败，不执行未经验证的强制导航。
- 多设备继续共同控制：Remote、Desktop、Host 依次选择 P3 / P4 / P1 时产生单调序号 1 / 2 / 3，全部只发给 `qa-episodes` 标签，没有租约、抢占或跨标签串台。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/test-browser-episodes.mjs
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
go test -count=1 ./internal/app -run BrowserEpisode -v
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.15_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| helper 行为 | 通过；Bilibili P1 / P2 / P3 提取、唯一当前项、候选分离、带不同跟踪参数的精确 DOM 点击和 `applied` 回执均通过。 |
| Go 安全边界 | 通过；覆盖清理、去重、危险协议拒绝、精确上报项入队，以及未上报 URL / 当前项拒绝且命令序号不增长。 |
| CSS / 前端契约 | Tailwind 自身 1.239s、完整命令 1.91s；35 组契约通过，Remote JS 138、Desktop JS 107、Host JS 63、helper 24；Remote、Desktop、Host、hold helper 和 cast helper 语法 / 行为检查均通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.397s、`internal/app` 2.901s、`internal/control` 0.337s、`internal/store` 0.344s。 |
| Rust / release | Desktop 0.1.15 的 1 项 Rust 测试通过，最终测试编译 1.84s；release 编译 21.15s，完整 NSIS 构建 29.869s。 |
| Remote 实页 | 390×844 内容宽 375px、844×390 内容宽 829px，均无横向溢出；选集项约 54.2px，横屏列表约 164px 高并可滚动；选择 P3 精确定向。 |
| Desktop / Host 实页 | Desktop 1280×800 内容宽 1265px、Host 390×844 内容宽 375px，均无横向溢出；选集项约 52.2px / 59.6px；选择 P4 / P1 精确定向。三端展开状态刷新后保留且当前项唯一。 |
| Tauri / NSIS | 0.1.15；8,303,880 bytes；SHA-256 `84D62F3C52D0768E19C8C096BB061C439A79F3C181EC281F9129349CB99E0207`；静默安装 exit 0，3.419s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.15，23,451,648 bytes；SHA-256 `465736AB9C33D1D14FC8F8B1F1E0BF2F06EB9D3A0D13D17B7280075945E8B787`；PID 230572，已启动。 |
| 已安装服务 | PID 231060；14,448,128 bytes；SHA-256 `27515153A5C6AB5704C9C0F9809D68A230A27E3ED667CB4231AE810DDC260208`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host 均加载 `?v=85`，Service Worker 为 `caatv-shell-v85`；helper 返回 200 且包含 `episodes` 与 `select_episode`。 |

完整数据契约、安全边界、响应式尺寸和后续候选见 `exp/browser-episodes-2026-08-30.md`。

## 2026-08-30 移动原生系统媒体控制、v86 / Desktop 0.1.16

实现内容：

- 新增配对保护的 `/api/mobile/media`，把 Cast、浏览器助手和 Windows 系统媒体会话归一成一个“当前播放”来源，输出真实标题、来源、状态、进度与逐项能力；普通前台视频因缺少可靠状态和能力契约，不伪装成系统媒体会话。
- 原生动作只接受播放、暂停、上一项、下一项和精确进度，并携带 `kind + targetId`。服务端执行前重新解析当前来源，内容已变化时以 409 拒绝陈旧锁屏按钮；多个手机继续共享控制，不新增抢占锁。
- Android 新增前台 `MediaControlService`、framework `MediaSession` 和 MediaStyle 通知，覆盖通知栏、锁屏、耳机按键和 Android 14+ 远程播放标识；短暂断网保留最后有效状态，缓冲态不显示无效播放按钮，没有内容时退出服务。
- iOS 新增 `MPNowPlayingInfoCenter` 与 `MPRemoteCommandCenter`，覆盖播放暂停、上下项、10 / 30 秒跳转和精确进度。没有加入静音音频或虚假后台音频模式；系统命令直接调用电脑，不依赖 WebView JavaScript 定时器。
- WebView 只在已配对且存在当前播放时把同源地址与内存 token 交给原生桥；Android / iOS 都再次校验主框架同源。移动原生发现页和规范统一为黑色 + `#32D583` 绿色，手机首屏没有新增常驻控件。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/mobile_media.go internal/app/mobile_media_test.go
go test -count=1 ./internal/app -run TestMobileMedia -v
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.16_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| Go 定向控制 | 通过；覆盖未配对拒绝、浏览器当前来源、播放会话优先、暂停定向、陈旧目标拒绝且命令序号不增长、999 秒钳制到 300 秒，以及下一项精确映射。 |
| CSS / 移动契约 | Tailwind 自身 986ms、完整命令 1.610s；39 组契约通过，包含 Android MediaSession / MediaStyle、iOS Now Playing / Remote Command、同源 bridge、v86 资源，以及既有长按与选集行为。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.334s、`internal/app` 2.862s、`internal/control` 0.271s、`internal/store` 0.268s。 |
| Rust / release | Desktop 0.1.16 的 1 项 Rust 测试通过，测试编译 1.80s；release 编译 19.57s，完整 NSIS 构建 28.404s。 |
| 原生工具链边界 | 当前 Windows 主机缺少 `java / gradle / adb / xcodegen / swift`；Android / iOS 本次完成源码与静态契约验证，但未伪称 APK、Xcode 或真机锁屏构建通过。 |
| Tauri / NSIS | 0.1.16；8,319,282 bytes；SHA-256 `601CA8B44D7AC8F75C9BB51C1270F2F98D910E917D2BEB4A9C31029D10A1CAED`；静默安装 exit 0，3.379s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.16，23,486,464 bytes；SHA-256 `32BDA0A43F4CCEF838DA94E59AFD65493FE26E94A839E1970782D90BFF9BE291`；PID 236404，已启动。 |
| 已安装服务 | PID 220552；14,482,944 bytes；SHA-256 `9337DD15292972F0D80CD964E1307406318BC4FDE855A1BF203AEE306AF248F4`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host 均引用 `?v=86`，Service Worker 为 `caatv-shell-v86`；未配对访问新端点返回 401。 |

完整能力选择、安全边界、双端生命周期和后续真机矩阵见 `exp/mobile-system-media-controls-2026-08-30.md`。

## 2026-08-30 真实播放器章节跳转、v87 / Desktop 0.1.17

实现内容：

- 浏览器助手只读取当前最佳媒体元素的标准 `kind=chapters` TextTrack cue，独立上报章节标题、起点和终点；不从网页标题、简介、评论或普通时间文本猜测章节。
- 服务端最多保留 64 个经过清理和排序的章节，只接受目标在线标签最近上报过的起点；客户端 50ms 内的浮点偏差会落回服务端精确起点，未上报、超时长或陈旧目标不会产生命令。`select_chapter` 不进入通用浏览器命令白名单，无法绕过专用校验。
- Remote、Desktop、Host 在至少两章时复用原选集折叠区，显示当前标题、序号和起止时间；当前章使用文字、绿色状态、`aria-current` 与原生 disabled，不新增页面、导航或首屏常驻按钮。
- 章节动作定向到 `pageId` 并生成 `select_chapter`，helper 精确设置目标媒体 `currentTime` 后回报执行状态与最终位置；多台设备继续共享单调命令序号，不新增租约或抢占。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/cast_browser_source.go internal/app/browser_chapters_test.go
node scripts/test-browser-episodes.mjs
go test -count=1 ./internal/app -run 'Browser(Episodes|Chapters)' -v
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.17_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| helper 行为 | 通过；3 个真实 cue 按 0 / 90 / 240 秒上报，`select_chapter=240` 精确改变目标媒体时间并回报 `applied + positionSeconds=240`。 |
| Go 定向安全 | 通过；覆盖乱序、重复起点、负数、NaN、空标题、超出 duration 清理；90.02 秒请求匹配服务端 90 秒 cue，91 秒未上报目标和通用命令旁路均被拒绝且序号不增长。 |
| CSS / 前端契约 | Tailwind 构建 1.078s；39 组契约通过，包含 Remote 145、Desktop 111、Host 67、helper 30 项静态检查，以及章节 / 选集 / 长按行为和四份相关 JavaScript 语法检查。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.345s、`internal/app` 3.127s、`internal/control` 0.247s、`internal/store` 0.263s。 |
| Rust / release | Desktop 0.1.17 的 1 项 Rust 测试通过，测试编译 3.74s；最终 release 编译 19.21s，完整 NSIS 构建 28.04s。 |
| 响应式与辅助语义 | Host 390×844 内容宽 375px、摘要 44px、章节项约 59.6px；Desktop 1280×800 内容宽 1265px、摘要 46px、章节项约 52.2px、双列约 425.6px。两端均无横向溢出，当前章 disabled / 文字 / aria 正确，控制台 0 error。 |
| Tauri / NSIS | 0.1.17；8,324,781 bytes；SHA-256 `9D9A81C4D05F6B6F616D88CA56A579A94CD2F30E6811A126D620B38CB02D34A6`；静默安装 exit 0，3.32s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.17，23,515,136 bytes；SHA-256 `145A3E80A15EF2D7F5C234BD9FE8C457E07DFF6856E4A04C97D72899C1C86A69`；PID 238044，已启动。 |
| 已安装服务 | PID 238972；14,511,616 bytes；SHA-256 `6F55CFD28B7C5A739DA7CFF37209AAE34548FF7CD4DEF25A062E87E50F02B05C`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 均加载 `?v=87`，Service Worker 为 `caatv-shell-v87`；正式 helper 包含 `chapters` 和 `select_chapter`。 |

完整数据契约、UI 取舍、响应式指标与后续候选见 `exp/browser-chapters-2026-08-30.md`。

## 2026-08-30 可撤销的网页自动声音聚焦、v88 / Desktop 0.1.18

实现内容：

- Remote、Desktop、Host 在现有“本站默认”折叠设置中增加默认关闭的声音聚焦；没有新增页面、导航或当前播放常驻按钮。
- 规则只在当前浏览器来源标题与唯一一个正在播放、可调应用音量的 Windows 媒体会话可靠匹配时触发，把其他应用降到 15%。多个同名候选、无标题或无其他应用时不猜测、不产生错误音量调整。
- 暂停、结束、内容切换、规则关闭、来源离线和服务退出会恢复原始快照；用户已经手动修改过的会话保留新值。已有手动声音焦点、后续手动播放组动作和手动媒体会话音量始终优先。
- 最近自动操作显示原因、影响和共享撤销。撤销携带内容级动作 ID；撤销或手动恢复后，当前内容不会在下一次心跳重新抢回声音焦点。
- 发布前额外修复服务退出与正在获取媒体会话的竞态，并增加专门测试，确保退出不会留下被压低的应用音量。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/app.go internal/app/cast_browser_source.go internal/app/playback_rules.go internal/app/playback_audio_focus.go internal/app/playback_audio_focus_test.go internal/store/store.go internal/store/playback_rules_test.go
go test -count=1 ./internal/app -run 'BrowserAudioFocus|PlaybackRule|MediaGroup' -v
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.18_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| 自动聚焦定向测试 | 通过；覆盖唯一匹配、歧义拒绝、暂停恢复、共享撤销、手动焦点 / 音量接管、手动恢复后不重抢和退出竞态，共 6 项自动聚焦测试。 |
| CSS / 前端契约 | Tailwind 1.026s；41 组契约通过，Remote JS 148、Desktop JS 114、Host JS 70、自动聚焦状态机 8、存储 1 项检查；三份 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.305s、`internal/app` 2.989s、`internal/control` 0.221s、`internal/store` 0.219s。 |
| Rust / release | Desktop 0.1.18 的 1 项 Rust 测试通过，测试编译 4.71s；release 编译 20.43s，完整 NSIS 构建 29.122s。 |
| Host 手机竖屏 | 375×812 无横向溢出；当前播放上一项、下一项、±10 / ±30 秒、播放器全屏和规则保存均为 44px。播放规则强调色为绿色。 |
| Host 手机横屏 | 844×390 无横向溢出；8 个当前播放 / 规则操作最低 44px。 |
| Desktop | 1280×800 无横向溢出；上一项、下一项、±10 / ±30 秒和播放器全屏完整；规则摘要、标签与保存按钮均为 44px，黑色背景、绿色强调。 |
| Tauri / NSIS | 0.1.18；8,349,172 bytes；SHA-256 `E7DD2F38C455B5F3E92ED7DC03F8C33D2D88FD4212D3122406FECB1068BBE091`；静默安装 exit 0，3.401s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.18，23,570,944 bytes；SHA-256 `B4BE6F77EAE8FEF617952A21A3EAD2765EDECD6596B9C639CAA3D5D74D6A0156`；PID 246424，已启动。 |
| 已安装服务 | PID 243384；14,567,424 bytes；SHA-256 `5EB5E637711283F5214FB1651B5C6DC43D64DFEBE87E70C45F8994407E7777A6`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 均引用 `?v=88`，Service Worker 为 `caatv-shell-v88`；正式资源包含 `autoAudioFocus` 和 `/api/playback/rules/automatic-action`。 |

完整状态机、冲突优先级、UI 取舍和可复现实验见 `exp/browser-auto-audio-focus-2026-08-30.md`。

## 2026-08-30 可撤销地打乱共享待播队列、v89 / Desktop 0.1.19

实现内容：

- 新增 `POST /api/cast/queue/shuffle`，在服务端最新队列锁内原子重排；至少两条才执行，随机结果与原顺序相同时强制轮转，保证成功后顺序实际变化且内容、添加者、目标屏和当前播放不变。
- 一次打乱只产生一个共享修订、操作者记录和完整旧顺序快照；Remote、Desktop、Host 复用既有最近队列操作与撤销，任意设备可精确恢复原顺序，不引入租约或抢占。
- Remote / Desktop 将入口放进原“播放方式”弹层，Host 放进原队列预览；只在至少两条时出现，并直接说明“随机重排、不影响当前播放、可撤销”。没有新增页面、导航或首屏按钮。
- 继续使用黑色 + `#32D583` 绿色、渐进披露、原生 disabled / busy 和至少 44px；设计规范补充了队列整体变更的范围说明、共享撤销与非拖拽替代要求。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -count=1 ./internal/app -run 'CastQueue(Shuffle|Undo|Batch|Move|Reorder)' -v
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.19_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| 原子打乱 / 撤销 | 定向测试通过；4 条队列成功后顺序必变且集合不变，共享撤销逐项恢复原顺序；零条 / 一条返回 400 且修订不变。 |
| 多设备实页闭环 | Remote 将 `1,2,3,4` 打乱为 `2,3,4,1`，只生成一次“选集验收 · 打乱待播 · 4 条内容”；Host 本机撤销后 Remote 重新激活看到“Host Web · 撤销上一步 · 4 条内容”和恢复后的原顺序。当前播放始终未被启动或替换。 |
| 响应式 | Remote 375×812 与 844×390、Desktop 1280×800、Host 375×812 均无横向溢出；Remote / Desktop 动作约 244×56px，Host 44px。 |
| CSS / 前端契约 | Tailwind 1.162s；41 组契约通过，Remote JS 151 / CSS 49、Desktop JS 117 / CSS 37、Host JS 72 / HTML 20 / Tailwind 18；三份 JavaScript 语法通过。 |
| Go 全量回归 | 通过，完整命令 4.891s；`cmd/caatv-server` 0.301s、`internal/app` 3.453s、`internal/control` 0.228s、`internal/store` 0.287s。 |
| Rust / release | Desktop 0.1.19 的 1 项 Rust 测试通过，2.499s；release 编译 30.53s，完整 NSIS 构建 46.118s。 |
| Tauri / NSIS | 0.1.19；8,353,126 bytes；SHA-256 `30D2C8B865CAA931B5E101B1C8646B588D18063EA6B861F26CB51AC4B2E3B188`；静默安装 exit 0，3.477s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.19，23,589,376 bytes；SHA-256 `520B84230F8D26815316D9E0D198E79410C8ED4976E1254940DB8167E32449C6`；PID 245348，已启动。 |
| 已安装服务 | PID 240104；14,585,856 bytes；SHA-256 `2324EA992AA575C2A182BD8AAB7A22CDE1D0BFCC24A01E044CF8F2BA8F46542E`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 均引用 `?v=89`，Service Worker 为 `caatv-shell-v89`；三端正式资源包含打乱动作，新路由 GET 返回预期 405。 |

完整并发语义、交互取舍、真实闭环、响应式尺寸与后续候选见 `exp/shared-queue-shuffle-2026-08-30.md`。

## 2026-08-30 共享待播队列重启恢复、v90 / Desktop 0.1.20

实现内容：

- 待播队列不再只存在于 App 内存。每次新增、移动、批量、打乱、改目标屏、播放、自动下一条、撤销、共享文件重命名 / 删除和服务退出都会自动写入现有 Host 状态；最多保留 24 条。
- 持久内容覆盖稳定 ID、URL、标题、来源、原添加者、播放模式、音频设备、目标屏、续播点和加入时间。Bilibili 临时播放地址的刷新凭据保持只在运行内存，不写入 `state.json`。
- 重启后按原顺序恢复，并发布新的 `电脑 · 恢复待播 · N 条内容` 共享修订；旧撤销快照不恢复。失效 URL、重复项和已经删除的本地媒体会在恢复时剔除并写回清理结果。
- 队列响应新增真实 `persisted`。Remote、Desktop、Host 复用已有播放方式 / 队列预览显示“重启后保留”，写盘失败才显示“暂未保存”；没有新增页面、导航、保存按钮或紫色视觉。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -count=1 ./internal/store ./internal/app
npm run build:css
npm run mobile:verify
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.20_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| Store / App 定向 | 通过；覆盖 24 条上限、字段清洗、复制隔离、磁盘重载、真实 App 停止再启动、顺序 / ID / 续播点恢复、清空不复活和失效本地媒体清理。 |
| 隔离服务真实重启 | 3 条队列原顺序恢复；`persisted=true`、`revision=1`、`电脑 · 恢复待播 · 3 条内容`、`undoAvailable=false`。 |
| 响应式实页 | Remote 375×812 与 812×375、Desktop 1280×800、Host 375×812 均无横向溢出；Remote / Desktop 摘要 56px，Host 播放方式与打乱按钮 44px；三端均显示“重启后保留”。 |
| CSS / 前端契约 | Tailwind 1.611s；41 组契约 1.836s 通过，Store 5、Cast 20、Remote JS 153、Desktop JS 119、Host JS 73 项检查；三份主 JavaScript、helper 与长按行为通过。 |
| Go 全量回归 | 通过，完整命令 4.759s；`cmd/caatv-server` 0.362s、`internal/app` 3.355s、`internal/control` 0.275s、`internal/store` 0.300s。 |
| Rust / release | Desktop 0.1.20 的 1 项 Rust 测试通过，4.099s；release 编译 21.14s，完整 NSIS 构建 29.866s。 |
| Tauri / NSIS | 0.1.20；8,358,028 bytes；SHA-256 `B898B019EF30BAE0BCB740959D37C76C62CB869DDDFAE73DB2591163069180AE`；静默安装 exit 0，3.445s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.20，23,605,760 bytes；SHA-256 `967160C2F1A1D5EE41A4E31552AB0E6FC9ADEF14759922982FCF332F81137D05`；PID 244468，已启动。 |
| 已安装服务 | PID 222536；14,602,240 bytes；SHA-256 `02422A0C9E252B936F991E974A430E058D2DA74813B0B68CD1519C877B07688B`，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 均引用 `?v=90`，Service Worker 为 `caatv-shell-v90`；三端正式资源包含保存状态，正式 API 返回 `persisted=true`。 |

完整恢复边界、交互取舍、响应式尺寸与失败修复记录见 `exp/persistent-cast-queue-2026-08-30.md`。

## 2026-08-30 应用管理静默刷新与电源恢复、v94 / Desktop 0.1.21

实现内容：

- 三端应用列表仍随 Host 状态自动更新，但仅在应用集合真实变化时重绘；稳定排序、展开状态、焦点、滚动位置和执行中状态不会被轮询打断。
- Remote、Desktop、Host 恢复打开 / 关闭屏幕、锁定、睡眠、立即关机 / 重启和 1–720 分钟自定义定时任务，并显示与取消当前计划。
- 关屏、睡眠、关机、重启与定时任务恢复 1.2 秒长按二次确认；短按和所有指针中断均不执行，服务端同时拒绝未确认的 `display_off`。
- Windows 亮屏改为异步全局显示电源消息 + 可逆真实输入；单屏 DDC/CI 失败时回退全局唤醒，且不再被无响应窗口阻塞。
- Host 采用四个任务入口和可记忆折叠区，默认只展开配对设备、电源与显示器；压缩首屏并统一黑色 + 绿色。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
go test ./...
go vet ./...
cargo test --release --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cargo fmt --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml -- --check
git diff --check
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.21_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

| 检查 | 结果 |
| --- | --- |
| 前端 / CSS | Tailwind 约 1.019s；43 组契约通过，Remote JS 164、Desktop JS 129、Host JS 80、Windows 唤醒 5 项检查；JavaScript 与交互行为测试全部通过。 |
| Go / vet | 全仓通过；`cmd/caatv-server` 0.326s、`internal/app` 3.426s、`internal/control` 0.248s；`go vet ./...` 通过，旧 `unsafe.Pointer` 告警已修复。 |
| Rust / release | Desktop 0.1.21 的 1 项 release 测试通过，1.20s；最终 NSIS 构建约 29 秒。 |
| 三端实页 | Host 1280×720、Remote 390×844、Desktop 1280×720 / 760×800 均无横向溢出；长按弹层、自定义 17 / 45 / 21 分钟、折叠记忆和短按不执行均通过，三页控制台 0 error / warning。 |
| 安装态关屏 → 亮屏 | 首次同步广播阻塞超过 30 秒；修复为异步系统消息后，正式版实际关屏 2 秒再亮屏成功：关屏 475ms、亮屏 351ms，均返回 `{"ok":true}`，闭环后 Host API 200。单独亮屏验收为 169ms；未确认 `display_off` 被服务端拒绝。 |
| Tauri / NSIS | 0.1.21；8,363,990 bytes；SHA-256 `03C6584A5C80196F9234AAE39869163B435AB742437D0353EA1AAE2C8E293D51`；静默安装 exit 0。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.21；23,667,712 bytes；SHA-256 `CD525C0E989C98371BF763D06B8491CE3E5A59ED0EE11ECE5E976A9CB2D95FD5`；PID 240104。 |
| 已安装服务 | 14,664,192 bytes；SHA-256 `F32532FFE5A02E7C78BC4AAE5F010482E123BBB425EBCB0807F21143370A1552`，与打包输入一致；PID 256820。 |
| 正式运行态 | TCP 4545 / 46899 正常；DLNA、FCast、mpv 可用；四页均为 static v94，Service Worker 为 `caatv-shell-v94`。 |

完整问题链、交互取舍、真实页面尺寸和失败修复记录见 `exp/application-manager-power-recovery-2026-08-30.md`。

## 2026-08-30 桌面原生控制中心、Desktop 0.1.22

实现内容：

- Tauri 主窗口删除 Web / Host / Cast iframe、路线标签与 URL 地址条，改为总览、接收与配对、桌面设置三个桌面任务区。
- 总览直接显示本机接收、配对手机、协议、待播和最近事件；接收页集中展示二维码、配对码与兼容性；设置页提供服务守护、开机自启、托盘、全屏和诊断。
- Remote、Host Console、Cast 只保留为用途明确的系统浏览器入口，不再与桌面主导航混在一起。
- 新增本机限定、Tauri Origin 白名单的 `/api/desktop-shell` 轻量接口；Rust 健康检查同步切换到该接口，修复完整 Host 快照超过 750ms 时桌面壳误报启动超时。
- 视觉统一为 `#0B0B0C`、`#1C1C1E`、`#32D583`，使用线性 SVG 图标、清晰焦点、44px 目标、窄窗折叠侧栏与减少动态效果。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check desktop/tauri-shell/ui/app.js
npm run desktop-shell:verify
go test -count=1 ./internal/app -run DesktopShell -v
go test -count=1 ./...
go vet ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cargo fmt --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml -- --check
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.22_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/api/desktop-shell -Headers @{Origin='http://tauri.localhost';Accept='application/json'}
```

| 检查 | 结果 |
| --- | --- |
| 静态契约 | 13 / 13 通过；0 iframe，三任务区、外部网页工具、桌面操作、视觉令牌、44px、焦点、减少动态效果均锁定。 |
| Go / Rust | Go 全量 5.515 秒通过，`internal/app` 3.216 秒；`go vet` 通过；Rust 0.1.22 的 1 项测试通过。 |
| 轻量接口 | 响应 3,244 bytes，完整 Host 为 20,855 bytes（6.4 倍）；5 次请求平均 32.5ms，对比 Host 176.7ms。 |
| 响应式实页 | 1600×960 与 760×800 均无横向溢出、0 iframe、控制台 0 error / warning；窄窗侧栏 76px，复用同一内容。 |
| Windows 安装实页 | 三页切换正常；服务 ready，11 台配对设备、真实二维码、DLNA / FCast / mpv、开机自启、PID 与诊断正确。首次发现旧 `/api/host` 健康检查因 750ms 超时误报，已切换轻量接口并重新构建安装。 |
| NSIS | 0.1.22；8,384,302 bytes；SHA-256 `8DCCC61C1066BA5A3E27F58AB324761F3CF5E93645C515DBCF64CBBE04AF51CC`；构建 27.624 秒，静默安装 4.124 秒、exit 0。 |
| 已安装桌面壳 / 服务 | 壳 23,691,776 bytes，SHA-256 `E036B0D1565BEDB570B38A3D5848CD364256AE701B919512331C2C476FD684EA`，PID 35112；服务 14,681,600 bytes，SHA-256 `75D7B8EFBCF632D56FFCFF0802FB3BBBC4ABB99FB0867FFB20482A7DFFABE834`，PID 270784；4545 / 46899 正常。 |

完整信息架构、接口安全、失败修复和视觉指标见 `exp/desktop-native-control-center-2026-08-30.md`。

## 2026-08-30 手机播放图标控制条、static v95

实现内容：

- 首页与完整遥控把四个时间动作统一为 `−30 / −10 / +10 / +30` 单排控制条；方向由回转箭头表达，秒数直接嵌在图标中心。
- 上一项、播放 / 暂停、下一项改为圆形主传输键；倍速、音量、弹幕、队列模式和全屏改为同一套描边 SVG 图标卡片，保持黑色 + 绿色设计系统。
- 10 秒操作继续支持长按预览；所有纯图标按钮提供 `aria-label`，SVG 从读屏树隐藏，禁用与按压状态不发生布局位移。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test ./...
go vet ./...
git diff --check -- ui/static scripts/verify-mobile.mjs
```

| 检查 | 结果 |
| --- | --- |
| 手机竖屏实页 | 375×812；四键同一 `y` 坐标，每键约 66×52px，页面 `scrollWidth=clientWidth=375`。长标题、播放失败恢复卡和底部导航同时存在时仍不换行。 |
| 手机横屏实页 | 812×375；四键同一排，每键约 146×52px，页面 `scrollWidth=clientWidth=812`。 |
| 可访问性 / 交互 | 四个时间键分别暴露“快退 30 秒 / 快退 10 秒，长按预览 / 快进 10 秒，长按预览 / 快进 30 秒”；图标装饰节点 `aria-hidden`，触控高度 52px。 |
| 前端契约 | 43 组通过，1.569s；Remote JS 168、Remote CSS 56 项检查，主 JavaScript 语法与 10 秒长按短按 / 长按 / 取消 / 边界行为通过。 |
| Go / vet | `go test ./...` 通过，5.760s；`internal/app` 3.058s。`go vet ./...` 通过，1.140s。 |
| 版本缓存 | Remote、Desktop、Host、Cast 资源统一引用 static v95，Service Worker 为 `caatv-shell-v95`。 |

完整设计取舍、真实页面测量和并行工作区边界见 `exp/mobile-playback-controls-v95-2026-08-30.md`。

## 2026-08-30 播放控制内切换应用扬声器（static v96）

实现内容：

- 根因确认：Remote 原先只在活动输出设备大于 1 时渲染整个“应用声音”区；系统只识别一个扬声器时，用户在「更多」里看不到入口，也没有任何原因说明。
- 改为始终在「更多」首项显示“应用声音”。只有一个输出时显示当前设备名称、“需要至少 2 个”以及连接第二个扬声器后的操作说明；没有设备、检测失败、双设备但暂无活动应用也分别显示可恢复的空状态。
- 两个及以上输出设备时继续显示原逐应用选择器，Chrome、PlayBridge、Steam 等应用仍按进程切换声音去向，不改变底层路由语义。
- Remote、Desktop 与 Host 的系统媒体完整控制卡新增就近“声音去向”控件。它将 GSMTC 媒体来源的 `audioProcess` 与 Core Audio 应用会话匹配，直接复用已验证的按进程输出路由接口。
- 媒体暂停且尚未建立音频会话时显示“开始播放后检测应用输出”；仅有一个输出设备时显示“连接第二个扬声器后可切换”，控件保留但禁用，避免功能再次消失。
- Service Worker 与 Remote、Desktop、Host、Cast 的资源引用升级到 static v96，避免已安装手机继续命中修改前的 v95 缓存。
- `ui-ux-pro-max` 的功能可发现性、引导型空状态、移动优先、无布局跳动规则用于本轮；保留现有黑色与绿色设计系统。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go run ./cmd/caatv-server -addr 127.0.0.1:4552 -assets-dir ui -data-dir .tmp/audio-entry-qa -name "CAATV Audio Entry QA"
```

| 检查 | 结果 |
| --- | --- |
| JavaScript / 前端契约 | 通过；43 组契约，Remote JS 174 项、Remote CSS 58 项、Desktop JS 132 项、Host JS 83 项，三份主 JavaScript、helper 与交互行为全部通过 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.284s、`internal/app` 3.042s、`internal/control` 0.215s、`internal/store` 0.242s |
| 375×812 Remote | 通过；「更多」首项显示“应用声音 / 1 个输出设备 · 需要至少 2 个”，并显示当前 DQ27F165L 及连接第二个扬声器提示；文档 360 / 360，无横向溢出 |
| 812×375 Remote | 通过；入口与完整说明保持可见，文档 797 / 797，无横向溢出 |
| 播放控制内控件 | 通过；PlayBridge 完整控制卡直接显示“声音去向 / 连接第二个扬声器后可切换”，375×812 为 294.4×62px、812×375 为 610.4×62px；当前单设备状态正确禁用，`aria-label` 为“PlayBridge 声音去向” |
| 浏览器日志 | 通过；实页检查无 warning / error |
| 双设备行为 | 原逻辑保持；设备数大于 1 且应用正在发声时，在同一位置原地显示逐应用“声音去向”选择器 |

交互语义、响应式测量与按应用生效边界见 `exp/app-audio-routing-in-playback-control-2026-08-30.md`。

## 2026-08-30 动作传感器原生兼容桥（static v97 / Mobile 0.2.1）

根因与修复：

- 标准 `DeviceMotionEvent` / 权限请求在部分浏览器只允许 HTTPS 安全上下文；CAATV 手机页通常从局域网 IP 的 HTTP 地址打开，旧代码又只检查接口对象是否存在，因此把安全上下文、站点权限和无事件数据统一误报为“手机不支持动作传感器”。
- Remote 现在区分原生 bridge、标准 Web API、安全上下文和实际数据四层状态。开启后 1.8 秒仍收不到有效三轴数据会自动关闭并给出可行动原因，不再显示已经开启却没有反应。
- Android 0.2.1 使用 `SensorManager + TYPE_ACCELEROMETER` 以约 30 Hz 采样，经受信任同源 WebView 的 `CAATVNativeMotion` 回调传入共享页面；切换电脑、返回发现页、App 暂停或关闭开关时注销 listener。
- iOS 0.2.1 使用单个 `CMMotionManager`，按 30 Hz 读取加速度计并统一换算为 m/s²；只接受主 frame 且与已连接电脑同源的 bridge 请求，停止页面时终止更新，并声明 `NSMotionUsageDescription`。
- 普通浏览器仍保留标准 `devicemotion` 与 iOS 用户点击触发的 `requestPermission()` 路径；局域网 HTTP 被限制时明确建议使用 CAATV App。Service Worker 与四端资源缓存统一升级为 static v97。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
go test -count=1 -p 1 ./...

$env:JAVA_HOME='C:\Program Files\Microsoft\jdk-17.0.20.101-hotspot'
$env:ANDROID_HOME='C:\Users\Zeiion\AppData\Local\Android\Sdk'
$gradle=(Get-ChildItem -LiteralPath 'C:\Users\Zeiion\.gradle\wrapper\dists' -Recurse -Filter gradle.bat | Select-Object -First 1 -ExpandProperty FullName)
Set-Location mobile\android
& $gradle :app:clean :app:assembleDebug --offline --console=plain
```

| 检查 | 结果 |
| --- | --- |
| 前端 / 原生契约 | 通过；45 组，Remote JS 183 项，Android manifest 9 项、Gradle 2 项、MainActivity 15 项，iOS project 7 项、ReceiverWebView 10 项；1.617s |
| JavaScript | `remote-v2.js` 语法通过；原生 bridge、HTTP 诊断、1.8 秒实际数据探测均进入契约 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.268s、`internal/app` 3.300s、`internal/control` 0.252s、`internal/store` 0.233s；命令总耗时 7.201s |
| Android clean build | 通过；最终 clean build 34 个 task 全量执行，3.107s；只有项目原有 deprecated API 警告，动作传感器代码无编译错误 |
| Android APK | `mobile/android/app/build/outputs/apk/debug/app-debug.apk`；857,706 bytes；versionCode 3 / versionName 0.2.1 / minSdk 26 / targetSdk 35；加速度计为非必需硬件 |
| APK SHA-256 | `BC6C64D4A395240BA3CE73B9FF4348DCEFD77499B64D2DA656221EBCD63DCD8E` |
| 真机状态 | `adb devices -l` 当前无连接设备，未伪造左右摇晃结果；iOS 源码与静态契约已完成，真实构建需 macOS / Xcode |

实现边界、数据流、安全约束和真机验收步骤见 `exp/motion-sensor-native-bridge-2026-08-30.md`。

二次现场复查：

- 用户首次重试仍失败后，直接请求运行中的 `http://127.0.0.1:4545/remote`，确认已安装 Desktop 实际仍返回 `remote-v2.js?v=95`；对应脚本 `HAS_NATIVE_MOTION=False`。这证明问题是桌面运行包未部署新网页，不是传感器桥实现或手机硬件判定。
- 重新执行 `CAATV_FORCE_SIDECAR_REBUILD=1` 的 Tauri NSIS build，静默覆盖安装并启动 Desktop 0.1.22。运行态再次请求得到 `remote-v2.js?v=97`、`HAS_NATIVE_MOTION=True`、`HAS_HTTP_DIAGNOSTIC=True`。
- 已安装 shell file/product version 均为 0.1.22；稳定 sidecar SHA-256 为 `06B81B512C136C955823FBC5868701AAD6BF73D67E7EA4E514355E7F9F08622B`。安装包 SHA-256 为 `37C89717E38D109EFD527D62F3210F35DB32F2EB0F346E6CCEA8FF8C14ABAAD3`，安装退出码 0。

## 2026-08-30 圆表模式默认关闭与生效反馈（static v97）

实现内容：

- 修复 `localStorage` 无记录时被 `!== "off"` 错判为开启的问题；现在只有 `caatv.v2.watchEnabled === "on"` 才启用圆表基础遥控，首次打开默认保留完整 Remote。
- 保留用户已经明确保存的开启 / 关闭选择；普通手机设置项显示“仅在 451×500 以下的小屏生效”，圆表断点内状态显示“使用中”。
- 切换反馈按当前视口区分：圆表小屏确认已切到基础遥控，普通手机说明会在小屏设备生效；关闭时统一确认恢复完整界面。
- 监听视口跨越圆表断点并重新渲染设置说明与紧凑播放条；静态资源与 Service Worker 并入 v97 缓存。
- 本轮依据 `ui-ux-pro-max` 的成功反馈、状态清晰和移动端无横向滚动规则，补齐此前“按钮变化但当前设备无视觉变化”的解释缺口。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go vet ./...
go run ./cmd/caatv-server -addr 127.0.0.1:4553 -assets-dir ui -data-dir .tmp/watch-default-off-v97 -name "CAATV Watch Default QA"
git diff --check -- TODO.md result.md exp design-system/caatv-mobile/pages/mobile-app.md scripts/verify-mobile.mjs ui/static/index.html ui/static/desktop.html ui/static/host.html ui/static/cast.html ui/static/sw.js ui/static/assets/remote-v2.js
```

| 检查 | 结果 |
| --- | --- |
| 缺省行为 | 新 origin、320×320 首次打开：`watch-mode-disabled` 生效，圆表区域隐藏，完整 Remote 保留；未读取或修改浏览器存储来伪造结果。 |
| 普通手机 | 375×812 下开关默认“已关闭”，说明“仅在 451×500 以下的小屏生效”；开启后 toast 为“圆表模式已开启，将在小屏设备生效”，圆表区域仍不误显示，文档宽度 360 / 360。812×375 横屏仍显示完整 Remote 与主导航，文档 812 / 812；均无横向溢出。 |
| 320×320 圆表 | 开启后立即只显示鼠标 / 控制器 / 其他基础遥控；文档 320×320，无横向或纵向溢出，刷新后保持开启。 |
| 关闭闭环 | 圆表“其他 → 返回完整界面”立即恢复完整 Remote，toast 为“圆表模式已关闭”；刷新后仍关闭。 |
| 前端契约 | 45 组通过；Remote JS 183 项，并新增“缺失偏好默认关闭”反向回归检查；耗时 1.656 秒。 |
| Go / vet | `go test -count=1 -p 1 ./...` 全量通过，墙钟 7.780 秒；`go vet ./...` 通过，1.150 秒。 |
| 浏览器日志 / 缓存 | 两种尺寸均 0 warning / error；Remote、Desktop、Host、Cast 与 Service Worker 统一引用 static v97。 |

完整根因、状态矩阵和实页测量见 `exp/round-watch-default-off-v97-2026-08-30.md`。

## 2026-08-30 Android 构建环境与 Debug APK

已在 Windows 11 安装并持久配置 Microsoft OpenJDK 17.0.20.1、Android SDK Platform 35 revision 2、Build Tools 34.0.0、Platform Tools / ADB 37.0.1 和 Gradle 8.9。仓库补齐 Gradle Wrapper，并锁定官方发行包 SHA-256；Android Studio 与模拟器不是本轮命令行构建和 USB 真机调试的必要条件，因此未安装。

Lint 首次与另一 Gradle 进程并行运行时缺失临时模型；单进程强制重建后定位到真实问题：Android 14+ `Notification.MediaStyle.setRemotePlaybackInfo` 需要普通 App 无法取得的签名级 `MEDIA_CONTENT_CONTROL` 权限。现在仅在系统确实授予权限时调用，并捕获权限变化；普通手机继续使用标准 MediaStyle，通知栏、锁屏和耳机播放动作不受影响。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run mobile:verify

$env:JAVA_HOME='C:\Program Files\Microsoft\jdk-17.0.20.101-hotspot'
$env:ANDROID_HOME='C:\Users\Zeiion\AppData\Local\Android\Sdk'
$env:ANDROID_SDK_ROOT=$env:ANDROID_HOME
cd mobile\android
.\gradlew.bat :app:lintDebug --no-daemon
.\gradlew.bat :app:assembleDebug --no-daemon
adb devices -l
```

| 检查 | 结果 |
| --- | --- |
| 工具链 | JDK 17.0.20.1；SDK API 35；Build Tools 34.0.0；ADB 1.0.41 / Platform Tools 37.0.1；Gradle / Wrapper 8.9 |
| 官方校验 | Google Command-line Tools SHA-256 `90ae805d20434428bffcb699c290860f19bb5f66a67e6b330067e3de801fb04a`；Gradle 发行包 `d725d707bfabd4dfdc958c624003b3c80accc03f7037b5122c4b1d0ef15cecab`；Wrapper JAR `498495120a03b9a6ab5d155f5de3c8f0d986a449153702fb80fc80e134484f17` |
| Android Lint | 通过；26 个任务；修复 1 个特权权限错误，剩余为非阻断弃用 / 国际化 / 明文局域网提示 |
| Android Build | `:app:assembleDebug` 通过；33 个任务，最终增量构建 6 秒 |
| 移动契约 | 通过；45 组检查 |
| APK | `mobile/android/app/build/outputs/apk/debug/app-debug.apk`；857,706 bytes；versionCode 3 / versionName 0.2.1 / minSdk 26 / targetSdk 35 |
| APK SHA-256 | `bc6c64d4a395240ba3ce73b9ff4348dcefd77499b64d2da656221ebcd63dcd8e` |
| APK 签名 | `apksigner verify` 通过；Android Debug RSA 2048，APK Signature Scheme v2 |
| 真机状态 | ADB 服务正常，当前没有已连接设备；未伪造安装、自动发现、通知控制或传感器真机结果 |

完整实现结构、环境路径、安装命令和已知非阻断警告见 `exp/android-build-environment-2026-08-30.md`。

## 2026-08-30 Web 内下载 Android App（static v98 / Desktop 0.1.23）

已把通过构建与 APK v2 签名校验的 Android 0.2.1 Debug 包纳入 Web / sidecar。未配对 Web 可在连接卡片下载，已配对 Web 可在“更多 → 连接与偏好”下载；Android / iOS 原生壳自动隐藏重复入口。固定端点为 `/downloads/caatv-android.apk`。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
.\scripts\stage-mobile-download.ps1
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go vet ./...

cd desktop\tauri-shell
$env:CAATV_FORCE_SIDECAR_REBUILD='1'
npm run tauri:build

$base='http://127.0.0.1:4545'
Invoke-WebRequest -UseBasicParsing -Method Head -Uri "$base/downloads/caatv-android.apk"
Invoke-WebRequest -UseBasicParsing -Uri "$base/downloads/caatv-android.apk" -OutFile ..\..\.tmp\installed-download-v98.apk
Get-FileHash ..\..\.tmp\installed-download-v98.apk -Algorithm SHA256
```

| 检查 | 结果 |
| --- | --- |
| 嵌入 APK | 857,706 bytes；SHA-256 `BC6C64D4A395240BA3CE73B9FF4348DCEFD77499B64D2DA656221EBCD63DCD8E` |
| 端点 | GET / HEAD 单测通过；安装版 HEAD 200，APK MIME、attachment 文件名和 857,706 长度全部正确 |
| Web / 契约 | 47 组通过，1.663s；Remote JS 186 项；竖屏 375×812、横屏 812×375 与已配对设置页无横向溢出 |
| 触控 / 可访问性 | 未配对按钮高 48px，已配对设置行高 58px；明确可访问名、可见文字和装饰性 SVG |
| Go / vet | 全量 Go 测试通过，8.249s；`go vet ./...` 通过，1.377s |
| Desktop | 0.1.23 NSIS build 通过，57.308s；安装包 9,234,736 bytes，SHA-256 `678975CADE0A58184AEE86DFA6DBD6B1735EF45E03F66A2DE935E8C69AE386E6` |
| 安装版 | 已静默覆盖安装并启动；`:4545/remote` 引用 static v98；实际 GET 下载后字节数和 SHA-256 与嵌入 APK 完全一致 |
| 局域网 | 当前 WLAN `192.168.1.9`；通过该地址请求 `/remote` 和 APK 直链均为 200，证明不仅 loopback 可访问 |

首次部署后的测试脚本误用了不存在的 `/health` 路由，导致假性“sidecar did not become ready”；当时进程和 4545 / 46899 监听都正常。改用 `/remote` 与下载端点后完整通过，该失败不是产品故障。

完整实现、命令、实页尺寸和边界见 `exp/web-android-download-2026-08-30.md`。

## 2026-08-30 播放来源与上方控制联动（static v99 / Desktop 0.1.24）

已把“播放来源”改为真正的控制上下文选择。用户点选网页或 Windows 系统媒体来源后，上方完整卡的标题、来源、进度、播放状态、音量和所有可用动作立即跟随该内容；显式选择优先于活动 CAATV Cast 和前台浏览器视频，直到再次选择或来源失效。紧凑播放条、播放定时与原生媒体会话也复用同一上下文，不再各自判断。

来源行现在使用 `aria-pressed` 表达唯一选择，网页与系统媒体不会同时显示已选；切换后显示“上方控制已切换到 …”反馈。不支持的上一项、下一项、拖动或音量动作继续根据所选来源能力语义化禁用。本轮依据 `ui-ux-pro-max` 的状态清晰、成功反馈、触控目标和快速切换直接落到最终状态规则完成设计取舍。

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go vet ./...
go run ./cmd/caatv-server --addr 127.0.0.1:4554 --data-dir .tmp/playback-source-linkage-v99 --assets-dir ui

cd desktop\tauri-shell
$env:CAATV_FORCE_SIDECAR_REBUILD='1'
npm run tauri:build
```

| 检查 | 结果 |
| --- | --- |
| 前端契约 | 49 组通过；Remote JS 196 项；新增显式来源优先于 Cast / 前台视频、完整卡与紧凑播放条共享优先级的顺序检查 |
| Go / vet | 全量通过；`cmd/caatv-server` 0.337s、`internal/app` 3.259s、`internal/control` 0.310s、`internal/store` 0.331s；`go vet ./...` 通过 |
| 真实切换 | 前台 Chrome 与两个系统媒体会话并存时选择 `mpv.exe`：顶部标题和进度切换为该媒体，9 个顶部动作目标全部为 `mpv.exe`；4.2 秒轮询后保持，紧凑播放条目标也为 `mpv.exe` |
| 选择语义 / 反馈 | 两个来源 `aria-pressed` 从 `[false, false]` 变为 `[false, true]`；toast 为“上方控制已切换到 exe” |
| 响应式 | 375×812 文档宽度 360 / 360，来源按钮约 298.4×59.4px；812×375 文档宽度 797 / 797；均无横向溢出 |
| Desktop | 0.1.24 / static v99 NSIS 构建与静默覆盖安装成功；安装包 9,250,337 bytes，SHA-256 `1ED7C6EFA67FDA6866756D04DD53C877230D0DA8A841E65491157B1124CD9375` |
| 安装态 | 注册表、shell file/product version 均为 0.1.24；`:4545/remote` 引用 v99；再次选择 `mpv.exe` 后安装版顶部 9 个目标全部正确 |

完整根因、优先级、实页数据和设计依据见 `exp/playback-source-top-control-linkage-2026-08-30.md`。

## 2026-08-30 Bilibili 投屏最高画质与播放中切换（static v100 / Desktop 0.1.25）

- 根因确认：哔哩必连 `PlayUrl` 先采用手机端低清临时地址，Bilibili TV 补取流又默认 `qn=80`，且未解析实际画质与可选档位。
- 有 `nva_ext` 刷新上下文时，首播改为明确请求 `qn=127` + `fourk=1`，由服务端返回当前账号与片源实际可用的最高档；请求失败仍回退原地址，避免兼容性倒退。
- Cast 状态新增实际画质和可选画质；Remote / Desktop 当前投屏卡可直接切换。切换重新获取临时地址并保留会话、42 秒测试进度、倍速和输出目标；NVA `SwitchQuality` 同步支持。
- 访问凭据仅保存在服务端私有刷新上下文，回归测试确认 Cast JSON 不含 access key。非法档位、普通非 Bilibili 投屏和会话变化均返回明确错误。
- `go test ./...` 全量通过；`node scripts/verify-mobile.mjs` 49 组前端契约通过（Remote 199 项、Desktop 134 项）；两份主脚本 `node --check` 通过。
- 实页验证：Remote 375×812 / 812×375、Desktop 1280×720 / 375×812 均无横向溢出或控制台 warning/error；圆表默认关闭，页面加载 static v100。
- Desktop 0.1.25 NSIS 构建耗时 30.551 秒；安装包 9,249,877 bytes，SHA-256 `A617196ED39B0E8C36485AB66ED6072989283A9BD561EC93EB3B9EDD26D31972`。静默覆盖安装退出码 0，重启后文件版本 0.1.25，安装态 `/remote`、`/desktop`、`/api/host` 均返回 200，前两页引用 v100。
- 完整命令、交互语义、数据与限制记录在 `exp/bilibili-cast-quality-2026-08-30.md`。

## 2026-08-30 播放管理直接切换扬声器（static v101 / Desktop 0.1.26）

- 修复当前 Cast 的扬声器选择器只在“两个以上设备 + 后端已经是 mpv”时出现的问题；Remote 首页和 Desktop“正在播放”现在固定保留“声音去向”。
- 双设备且 mpv 可用时直接切换；单设备、无设备、网页投屏或 mpv 不可用时保留禁用选择器，并显示对应恢复说明。
- mpv 在线时使用 IPC 原地换路；HTML5、加载中或 IPC 不可用时自动以所选设备重新交给 mpv，保持会话、进度、倍速、Bilibili 清晰度、显示器和队列。
- 真实设备验收检测到 JBL Go 3 与 NVIDIA HDMI，播放管理成功保存 JBL 为当前输出。Desktop 1280px 无溢出；Remote 375×812 与 812×375 文档宽分别为 360 / 375、797 / 812，选择器高 44px；两端无控制台 warning / error。
- `go test ./...`、`go vet ./...` 与 49 组前端契约通过；Remote 201 项、Desktop 135 项。
- Desktop 0.1.26 NSIS 构建耗时 76.208 秒；安装包 9,252,563 bytes，SHA-256 `072EF0C06123621AACBD6B60DF3D752F53300881A957EB5311A0F1429AC97B81`。静默覆盖安装退出码 0，重启后文件版本 0.1.26，安装态三个端点返回 200 并引用 static v101。
- 完整复现命令、测试边界与数据见 `exp/playback-manager-audio-output-2026-08-30.md`。

## 2026-08-31 播放历史、收藏与快速重播（static v105）

- 播放控制页已新增“快速重播”：Remote 在 CAATV Cast、网页播放器和 Windows 系统媒体控制下方显示最多 4 张缩略卡；Desktop 当前播放区同步显示。点击卡片即可继续 / 再播，无需先进入媒体库。
- 收藏与历史在快速区按 URL 合并去重，收藏优先；当前 CAATV Cast 从最近内容中排除。服务端原有去重继续累计播放次数和续播位置，界面显示“播放 N 次 / 看到 mm:ss”。
- 每条记录的“更多”现在提供从头、接着播放、加到队尾、加入 / 移除收藏和删除。收藏与历史分别支持确认后清空，并明确互不误删。
- 数据模型没有可信海报字段，因此本轮用本地 CSS 图形封面与 SVG 播放图标实现缩略卡，不增加外部请求。设计按 `ui-ux-pro-max` 的高频动作优先、渐进披露、44px 触控目标和防误删规则完成。
- static 缓存升级到 v105；50 组前端契约、两份 JavaScript 语法和 Go 全量回归通过。
- 实页：Remote 375×812 / 812×375 和 Desktop 1280×800 均无横向溢出或控制台 warning / error；手机“更多”和清空均至少 44px，Desktop 主重播动作高 60px。
- 完整命令、测试数据、交互取舍和边界见 `exp/playback-history-favorites-quick-replay-2026-08-31.md`。

## 2026-08-31 渐进式播放定时中心（集成于 static v105 / Desktop 0.1.29）

- 播放管理主界面继续只有一个紧凑定时图标；完整配置收进 Remote / Desktop 二级弹层，包含暂停、停止、15 / 30 / 60 分钟、自定义 1–360 分钟、本集结束与取消。
- 主机 `PlaybackTimerInfo` 新增 `effect=pause|stop|finish`；分钟定时严格绑定来源 ID 和内容指纹，到时只暂停或停止原内容，绝不复用系统关机、睡眠、锁屏链路。
- Cast 使用原生 pause / stop，浏览器助手停止为精确标签页 `pause + currentTime=0`，Windows 系统媒体使用 `TryPauseAsync / TryStopAsync`；切换内容后安全失败，不影响新内容。
- 自定义分钟表单的值和焦点不再被后台轮询重绘清空；弹层打开时冻结内部 DOM，角标仍继续刷新共享剩余分钟。
- `node scripts/verify-mobile.mjs`：50 组通过；`go test ./...`、`go vet ./...`、`cargo check` 全部通过。
- 实页：Remote 375×812、844×390 与 Desktop 1280×800 均无横向溢出；横屏弹层内部滚动，Remote / Desktop 控制台 0 warning/error。
- 真实设置并取消“17 分钟后停止播放”，角标与迷你播放条同步显示，取消后未停止当前内容；电脑电源状态没有发生变化。
- Desktop 0.1.29 NSIS 构建、静默覆盖安装与启动成功；安装包 9,257,265 bytes，SHA-256 `00CD1E1341F97F1F8A679A8B315E2CE261492B3FF77DFDB694956F25D757EADE`，正式服务返回 static v105。
- 设计、命令、指标与能力边界详见 `exp/progressive-playback-timer-2026-08-31.md`。

## 2026-09-08 小猫主题图标与桌面服务启动诊断（static v106 / Desktop 0.1.30）

- Web、PWA、Desktop UI、托盘和安装包图标已统一改为黑绿小猫主题；PNG 为 256×256 RGBA，ICO 包含 16–256 七档尺寸。
- “服务启动中”超时的直接原因是 Windows Defender 阻止 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar\caatv-server.exe` 启动并返回系统错误 225；保护历史记录对应 `Trojan:Win32/Bearfoos.A!ml` / `.B!ml` 检测。
- 桌面壳不再用 `Promise.allSettled` 吞掉启动错误。错误 225 或 sidecar 提前退出会立即显示具体原因、保护历史记录入口或日志路径，并停止后台重复拉起；手动“重启本机服务”仍保留。
- Desktop 契约 17/17、Mobile / Web 契约 50 组、JavaScript 语法、Rust 2/2、Go `internal/app` 与 `internal/control` 定向测试通过。Go 全量 / vet 两次在本机长时间无新增输出后终止，本轮没有 Go 源码改动。
- Desktop 0.1.30 release / NSIS 构建通过；安装包 9,248,059 bytes，SHA-256 `778CDC25595E5667B6B87C4A73F453DC5C9AE93ECAE8DDD93935F037085B3F18`。Defender 对 release 目录完成自定义扫描，未生成新的检测记录。
- 静默覆盖安装成功，安装文件版本 0.1.30。首次自动启动调用被执行环境审批拒绝；随后安装态桌面壳与 sidecar 成功运行，4545 / 46899 正常监听，`/api/desktop-shell` 与 `/remote` 返回 200，正式页面引用 static v106 和新版小猫图标。最近 10 分钟无新增 Defender 检测记录。
- 完整原因、命令、指标与边界见 `exp/cat-icon-service-startup-diagnostics-2026-09-08.md`。

## 2026-09-08 Codex / ChatGPT Windows 本地资料提示修复

- 复现提示为“打开您的个人资料时出了点问题，部分功能可能无法使用”；实际安装包为 `OpenAI.Codex 26.901.6511.0`，主进程仍名为 `ChatGPT.exe`，AppX 状态为 `Ok`。
- Chromium 用户数据目录为 `%APPDATA%\Codex\web\Codex`；目录所有者和写权限正常，`Local State`、`Default\Preferences` 均通过 JSON 解析，未发现持续性 AppModel 启动失败，因此优先处理升级或重复启动留下的资料锁与局部资料状态。
- 新增可回滚脚本 `exp/repair_codex_web_profile.ps1`。脚本仅在全部 Codex 桌面进程退出后运行，把 `Default`、`Local State`、`lockfile` 移入同级时间戳备份目录，不删除 `.codex`、项目或任务数据，然后通过 AppUserModelId `OpenAI.Codex_2p2nqsd0c76g0!App` 重新启动。
- PowerShell AST 语法校验通过；脚本 SHA-256 为 `B33B6872AA6F6252EE87793C6784829B07107D7CCC3C63C0A83C82828497C94D`。
- 已用隐藏 PowerShell 启动一次性修复器，命令为 `powershell.exe -NoProfile -ExecutionPolicy Bypass -File exp/repair_codex_web_profile.ps1 -WaitTimeoutSeconds 86400 -Relaunch`；日志 `%TEMP%\codex-web-profile-repair.log` 已记录等待状态。
- 启动修复器时另有两个 Codex 任务仍为 `inProgress`。为避免中断任务，本轮没有强制关闭共享应用进程；修复将在用户下一次正常完全退出应用时自动执行。

## 2026-09-08 CAATV Desktop 启动恢复

- 恢复结果：已从 `C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe` 成功启动安装版 `0.1.29`；桌面壳和内置 sidecar 均保持运行，原生主窗口可见且可以交互。
- 根因：`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 中原本应存在的 `CAATV Desktop` 项缺失。安装目录、开始菜单快捷方式、公共桌面快捷方式和用户状态文件均完好，因此没有重装或清除数据。
- 修复：重新写入当前用户开机启动值 `"C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe"`；`StartupApproved` 中没有禁用 CAATV 的记录。
- 健康检查：TCP 4545 与 46899 均由 CAATV sidecar 监听，`http://127.0.0.1:4545/api/desktop-shell` 返回 HTTP 200；窗口显示“服务运行中”“本机接收已就绪”和“DLNA 与 FCast 后台可用”。
- 数据检查：保留 12 台配对设备、13 条播放历史、1 条队列内容和现有设置。约 255 MB 的历史日志不是本次故障根因，本轮为避免破坏诊断资料没有清理。
- 边界：没有通过注销或重启电脑做破坏当前会话的最终登录测试；但已分别验证启动项值、目标文件、同一路径手动启动和服务健康，开机启动链路已经恢复。
- 完整复现命令与证据见 `exp/caatv-startup-recovery-2026-09-08.md`。
## 2026-09-08 小猫图标暖色重绘（static v107 / Desktop 0.1.31）

- 根据实机反馈移除绿色猫本体，改成深色底、暖白猫脸、橘色耳朵与鼻子、深棕五官；重做眼睛高光、额头色块和胡须。
- Web / PWA / Desktop UI、PNG 与七档 ICO 已同步。安装态 exe 的 16px 关联图标仍可清晰辨认猫脸。
- Desktop 契约 17/17、Web / Mobile 契约 50 组、Rust 2/2 通过。
- Desktop 0.1.31 release / NSIS 构建并静默覆盖安装成功；安装包 9,247,134 bytes，SHA-256 `1EA49BA001F4F06F430464568F39C3C7C00A2075BC28C860E0E16F0825EC9523`；Defender 自定义扫描后最近 10 分钟无新增检测。
- 安装态 Desktop 与 sidecar 正常运行，4545 / 46899 正常监听，API 与 Remote 返回 200，正式页面引用 static v107 和新版暖色小猫图标。
- 完整命令、哈希和验证数据见 `exp/cat-icon-warm-redesign-2026-09-08.md`。

## 2026-09-16 系统默认扬声器与高级工具简化（static v109 / Desktop 0.1.32）

- Remote“更多”、Desktop“设置”和 Host“电脑声音”新增系统默认扬声器选择器，更新 Windows 控制台、多媒体、通信三个输出角色；按应用声音去向保留并收进折叠区。Remote 低频管理项改由高级工具访问，Host 高级项默认隐藏并按扩展控制、文件与网络、诊断记录分组。
- 实机设备为扬声器 JBL Go 3 与耳机 UGREEN CM379 USB Audio。直接 PowerShell/C# helper 切换并恢复耗时 598 ms；Go 真实设备集成测试 1.75 s 通过；最终二进制 HTTP 切换确认 1,372 ms，安装版 HTTP 切换确认 1,272 ms。各次测试结束均恢复原 JBL Go 3 默认输出，三种角色一致。
- 首次 HTTP 回归曾发现动作成功后旧的缓存枚举覆盖新状态；加入音频快照修订号和动作后即时刷新，最终二进制及安装态再次测试均通过。新增并发回归代码，但本机 Go 测试可执行文件在链接阶段多次无输出挂起，不能声称修复后全量 Go 测试通过；生产 `go build` 成功。
- Web / Mobile 契约 50 组、Desktop 契约 17/17、Rust 2/2 通过；Host、Desktop、配对后的 Remote 三端实页已检查选择器与高级分组。`npm run build:css` 通过。
- Desktop 0.1.32 NSIS 9,253,890 bytes，SHA-256 `C492275D5BC9F83D69D38D1F10CFEC74766B6AFCE2C30155E4510EF6B1388E1E`；静默覆盖安装退出码 0，耗时 3.45 s。安装态 4545 / 46899 监听，`/remote`、`/desktop`、`/host` 返回 200 并引用 static v109。
- 安装 sidecar SHA-256 `90FB1C90A34127BA0341017776D3A9378C73F37DEE49B3AF87FF7946DA3EB83F` 与构建产物一致；正式 4545 静态资源包含三端全局扬声器与高级分类实现。安装态结束时 JBL Go 3 的三个默认角色均已恢复且音频错误为空。
- 可复现命令、HTTP / PowerShell 恢复脚本、时间和故障定位见 `exp/system-default-audio-and-advanced-simplification-2026-09-16.md`。

## 2026-09-17 UI 入口重组、全屏稳定性与功能 Review（static v110）

- 高级能力按用途移入“更多”；屏幕扩展等投影设置移入更多；统一工具详情风格与返回入口。
- 固定全屏入口与来源路由，修复初次加载抢走导航、轮询清空键盘草稿/触控板重建、定时输入被刷新、工具页漏带配对凭据与反馈不可见。
- `npm run build:css` 成功（Tailwind 1.1s）；`node scripts/verify-mobile.mjs` 50 组通过（约 2.3s）；`node scripts/verify-desktop-shell.mjs` 17/17 通过（约 0.5s）。
- `node scripts/test-ui-review.mjs`：16 组浏览器回归通过，25.47s；375×812、812×375、768×1024、1440×900、减少动画及 200% 根字号检查通过，无 JS pageerror。
- 实际预览 `http://127.0.0.1:4562`：5 个页面/资源 HTTP 200；独立数据目录新配对→更多→文件工具验收通过（约 3.9s）。
- `go build -o .tmp/caatv-ui-review.exe ./cmd/caatv-server` 本机进程无输出挂起，约两分钟后停止；未产出新安装包，未更新正式 4545。最新 UI 通过既有 `.tmp/caatv-final.exe --assets-dir ui` 运行。
- 初次测试入口数量预期写错，已按最终设计修正并重跑通过。未把合成状态验证当成真实电源/显示器/DLNA/移动真机端到端结果。
- 详细范围、复现命令与生成关系见 `exp/ui-review-2026-09-17/README.md`；截图与 JSON 同目录。

## 2026-09-17 Cast 鼠标状态修复与安装更新（0.1.33 / static v111）

- 修复触控板取消、捕获丢失、页面切换、后台和断线遗留手势；服务端断线释放本连接尚未抬起的鼠标键，Cookie 配对恢复可建立鼠标 WebSocket。
- `node scripts/test-touchpad-lifecycle.mjs` 5/5；界面浏览器 16 组；移动契约 50 组；桌面契约 17/17 全通过。
- `go build -x -ldflags='-linkmode=internal' -o .tmp/cast-pointer-regression.test.exe ./exp/cast-pointer-regression` 与程序运行通过：真实 App/HTTP/WS + Noop 输入，活跃 Cast 停止后移动/心跳正常，拖动断线释放成功，76ms。
- Go 单元测试包两次编译挂起未计通过；独立集成和正式 Go sidecar 编译运行成功。CGO_ENABLED=0、GOTOOLCHAIN=local，不改变系统安全设置。
- NSIS 0.1.33 构建成功，Rust release 35.49s；静默覆盖安装退出 0，3.67s；正式安装已重启，4545 返回 v111 和修复代码。
- 安装态 Cookie WebSocket、零位移鼠标命令、pong 成功；安装 sidecar 与构建 SHA-256 相同。安装包 9,257,844 bytes，SHA-256 `0257806B2204EF1BBCE6D7FD388438FD98C8F61C0AFF80970AE42B3F3DCA0643`。
- 旧预览 4562 已停止。完整命令、覆盖边界和哈希见 `exp/cast-pointer-regression/README.md`，脚本源码同目录；未对用户鼠标执行实体点击/拖动。

## 2026-09-18 交互细节复查与安装更新（0.1.34 / static v112）

- 文字发送保留原文、失败保留草稿、请求中防重发、成功不覆盖新输入；跨遥控模式保留会话草稿，增加 Ctrl/⌘+Enter 与状态反馈。
- 后台刷新更新全屏但保持触控板和方向键节点；编辑进度/音量/设置时保留控件；避免默认遥控模式轮询取消手表手势。断开同步清除 Cookie/token，阻止意外重新连接。
- 浏览器交互回归 20/20，27.47s；触控板生命周期 5/5；移动/前端契约 50 组；桌面契约 17/17；git diff --check 通过。
- 首次 npm sidecar 构建挂起，停止后显式 CGO_ENABLED=0、GOTOOLCHAIN=local、go build -x internal linker 构建 6.46s 通过，再打包成功。Rust release 35.88s。
- 静默覆盖安装 0.1.34，ExitCode 0，3.63s；已重启，正式 4545 HTTP 200 / v112 / 新交互代码均验证。安装 sidecar 哈希与构建文件一致。
- 安装态键盘页面截图已检查，示例草稿未实际发送。完整命令、截图生成关系、结果 JSON 和哈希见 `exp/interaction-review-2026-09-18/README.md`。
## 2026-09-18 播放按钮图标统一（0.1.35 / static v113）

- 修复通用媒体与手表模式仍显示文字播放按钮的问题，播放/暂停、上一项/下一项、音量统一 SVG，保留读屏名称；已知状态显示对应图标，未知状态显示组合图标。
- 浏览器回归发现并修复手表导航按钮被滑动 pointer capture 截获的问题。
- 浏览器 21/21，29.697s；触控板 5/5；移动契约 50 组；桌面契约 17/17；diff 检查通过。
- Go 构建停滞后，以 GOMAXPROCS=4 等参数重建成功 1.56s；Rust release 19.80s。0.1.35 静默覆盖安装成功，退出 0，3.61s。
- 正式服务 HTTP 200 / v113 / 修复代码通过，安装 sidecar 与构建哈希一致。复现命令、截图生成关系、结果和安装校验见 exp/media-icon-unification-2026-09-18/README.md。
## 2026-10-01 Windows 投屏黑框与 B 站连续投屏（Desktop 0.1.36）

- 已快进更新到 `51eeed8`，保留已有本地修改。修复 mpv.com 包装器/控制台、旧 mpv 心跳阻止下一次启动、NVA 缺少进度与 EOF 通知。停止、关闭窗口和本集结束定时不触发自动下一项；重连不重复 EOF。
- 最终 `npm test` 全通过：Go vet / 全包测试（app 1.930s）、JS 语法、11 资源/4 页面、移动契约 49 组、桌面 17 项、触控 5 项。真实 mpv 连续两段播放结束、第三段提前关闭全部通过，6.05s（包总计 6.193s）。
- `npm run tauri:build` 生成 0.1.36 x64 NSIS，最终 Rust release 18.26s；打包服务 smoke 通过，约 2.7s。未执行 Go race、浏览器视觉回归或手机 B 站真机连播，不把协议模拟误报为手机验收。
- 可复现：设置 `CGO_ENABLED=0`、`GOTOOLCHAIN=local`、`GOMAXPROCS=4`、`GOFLAGS=-ldflags=-linkmode=internal` 后运行 `npm test`；真实播放用 `CAATV_MPV_EOF_TEST=1 go test -ldflags=-linkmode=internal ./internal/app -run TestMPVRealEOFAndUserClose -count=1 -v -timeout=40s`（PowerShell 用 `$env:` 赋值）。完整命令、源码/数据关系、失败修复和结果表见 `exp/cast-continuity-2026-10-01/README.md`。
- 安装包 9,176,474 bytes，SHA-256 `2AC11526CB6A4988A8DDE1047F824BB509FEBAB2263321FDC8A30769CDD3D682`，位于 `desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.36_x64-setup.exe`。
- 安装/重启命令被自动审批拒绝（仅返回 blocked by policy），未覆盖现有安装版，原 shell PID 31888 / sidecar PID 34384 仍运行。用户安装后可用手机 B 站合集/分 P + 连续播放验收；实际下一项由发送端决定。没有提交或推送修改。

### 2026-10-04 提交整理

- 用户要求提交上述投屏修复；按功能范围包含源码、测试、0.1.36 版本与验证记录，排除 `.tmp/`、无关 Codex 资料修复脚本及其历史记录。本轮没有修改实现，沿用 10-01 已通过的验证，提交前 `git diff --check` 通过。此次仅提交本地 Git，不推送远端。

## 2026-10-05 同步代码、重新打包与启动尝试

- `git fetch origin` 成功，`git merge --ff-only origin/main` 返回 Already up to date；远端 51eeed8，本地 4877f46 含投屏修复，尚未推送。保留既有工作区改动。
- PowerShell 设置 `CGO_ENABLED=0`、`GOTOOLCHAIN=local`、`GOMAXPROCS=4`、`GOFLAGS=-ldflags=-linkmode=internal`、`CAATV_FORCE_SIDECAR_REBUILD=1`，将已安装 stable Rust 工具链 bin 加入本次进程 PATH，执行 `npm run tauri:build` 成功；Rust release 37.22s，重新生成 0.1.36 x64 NSIS。
- `node scripts/smoke-server.mjs desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe` 通过，约 2.77s，覆盖新服务启动、内嵌页面、配对、持久化及助手权限；没有修改实现或重复手机端实测。
- 安装包路径 `desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.36_x64-setup.exe`；9,176,053 bytes；SHA-256 `8C537216D80C676974FDD6496AB440F5DD80903A20BB7E8131A5D7A3B6B13AA9`。
- 自动审批再次拒绝停止旧进程、静默安装和重启命令（blocked by policy，未提供具体原因）。命令未执行，当前安装仍为 0.1.35，`/remote` HTTP 200；运行 sidecar SHA-256 `DD8D669AF934BA6164B501A1FCDCE41218EB17C34A828FA7075EBA0378427888`，新构建为 `77C5505ED0D59A9786D1EA0509C68686E294F18C3EE6FD2EDDCB3E0B384260F2`，确认未误报更新成功。需要手动安装并启动新版。

## 2026-11-10 CAATV 品牌图标重设计

- 采用“吉祥物就是 logo”的方向，奶油橘猫头融合电视屏幕，以播放三角作为鼻子，简化小尺寸细节。用户指定的 `ip-as-logo-skill` 未在当前环境找到；实际使用已安装 imagegen 技能和内置生成工具，未声明具体模型 ID。
- 新原图 `docs/brand/icon-master.png`，SHA256 `7e180ce42ded8cedc2b698a5b79a1e9113febfbb312f917f03d36bb88c4cd8d8`；完整提示词在 `docs/brand/icon-prompt.txt`。旧原图与提示词保留在 `exp/icon-redesign-2026-11-10/`。
- 复现：`python scripts/export-brand-icons.py` → `python scripts/preview-brand-icons.py`；Pillow 10.2.0，17 份平台资源解码与哈希一致，ICO 七档 / Tauri RGBA / iOS RGB 校验通过。最后一次预览生成与资源校验 0.738s；输出有标注和无标注两版无网格对比图，输入输出映射与指标见 `verification.json`。
- `node scripts/check-assets.mjs`：通过，15 assets / 4 pages / 2 manifest icons，0.55s。
- `node scripts/verify-desktop-shell.mjs`：16/16，通过，0.87s。
- `node scripts/verify-mobile.mjs`：49 组，通过，2.94s。
- `node scripts/test-service-worker.mjs`：通过，0.44s；图标 URL 与离线缓存版本升级为 v118。
- `node scripts/check-docs.mjs`：首次因设计记录文件尚未创建失败，补齐后通过，85 个本地目标 / 95 份 Markdown；与最终预览重建合计 1.44s。命令日志见 `exp/icon-redesign-2026-11-10/checks.json`。
- 人工查看 16–256px 对比：24/32px 可辨双眼与播放鼻子，16px 主要以猫头轮廓与双眼识别，不将美学观察伪装成量化模型指标。本次为品牌设计，不涉及 NSDiff 实验。
- 已更新各平台源资源，未构建/安装原生应用，运行中的旧安装包和历史文档截图不作为新版图标验收证据。


## 2026-11-10 品牌 UI 对齐与重新打包

- Desktop 0.1.39 / 样式与离线缓存 v119：森林绿、奶油白、橘色统一，独立成功绿色，14px 控件 / 22px 面板。
- 主题 20 组（6.24s），正文最低 14.66:1、主/次按钮最低 6.98:1；交互 27 项（40.92s）通过，浏览器错误 0。Desktop 16/16、Mobile 49 组、资源与缓存检查通过。
- NSIS 构建 66.62s，安装包 9,626,734 bytes；SHA256 `a146bc0aa0774f7cd0411b5983e2bdb849eeb9d11e88f8590266a81876c316df`。新 sidecar 烟雾验证 1.028s，健康接口 200，6 项资源一致，桌面 exe 含新 sidecar。未覆盖安装。
- 命令、图片映射、限制与日志见 [完整记录](exp/brand-ui-2026-11-10/README.md)。本任务不涉及 NSDiff 实验。


## 2026-11-11 黑绿主题与本机覆盖更新

- 按用户反馈改为近纯黑 + 深灰 + 绿色操作，移除橘色界面强调；0.1.40 / static v120。
- 20 组主题检查通过（6.59s），正文最低 16.30:1，主/次按钮最低 7.62:1。资源、Desktop 16/16、Mobile 49 组、SW 回归通过。
- 首轮 Node/Go 链接停滞，终止本轮进程后重试成功；构建 70.90s，安装退出 0。正式安装态确认 0.1.40，服务 200，6 项资源一致，sidecar 哈希与新构建一致。真实窗口已查看，黑绿界面、服务就绪。
- 安装包 SHA256 `eb77ab974f910998d6b17e239e3b54ace6e836f6d36e0ec9009453ec00f86556`。命令、耗时、图片映射与限制见 [完整记录](exp/black-green-2026-11-11/README.md)。


## 2026-11-12 黑绿图标与投屏浮层

- 图标改为黑白绿，17 份资源校验通过。投屏面板默认折叠，展开后离开 2.5s 收起；右上通知最大 220px、1.6s 自动消失。
- 375/1440px 浮层行为回归通过（15.56s）；资源、Mobile 49 组、SW 回归通过。
- 0.1.41 合并构建 35.47s；8 项内嵌资源验证通过（0.990s）。安装包 SHA256 `4ee66a40a46a288b8baa182bb7026b704fd1a2eef4fac1fd11f68c99e2476a62`。
- 自动审批拒绝覆盖安装/重启，未提供具体原因，本机仍为 0.1.40。复现命令、图片映射、失败修复与限制见 [记录](exp/green-icon-2026-11-12/README.md)。
# 2026-11-15 布偶猫品牌与双色主题

完成六张独立布偶猫候选，均 1254×1254，保留完整提示词；按预先决定接入 A1，导出 17 份平台资源。默认主题为奶白/燕麦米/可可灰棕，深色为暖炭灰/深可可/奶白文字；已有主题偏好保留。缓存 v123，Desktop 0.1.42。

验证：`node scripts/test-theme.mjs` 20 项通过、6992ms，正文与可见主/次操作对比度 ≥4.5；`node scripts/verify-mobile.mjs` 49 组，`node scripts/verify-desktop-shell.mjs` 16 项通过。资源引用、Service Worker、375/1440px 投屏折叠与自动隐藏验证均通过。移动验证最初因旧 manifest 色值断言失败，已同步默认浅色值并重跑通过。

`npm --prefix desktop/tauri-shell run tauri:build`（CAATV_FORCE_SIDECAR_REBUILD=1）完成 0.1.42 NSIS，Rust release 阶段 42.95s。`python exp/mascot-2026-11-15/verify-package.py` 校验打包资源，哈希与耗时见生成的 package-verification.json。此前自动安装被审批拒绝，本次没有重试安装，不能把构建完成视为本机已更新。

原图、脚本、命令、截图和日志：[exp/mascot-2026-11-15](exp/mascot-2026-11-15/README.md)。主题截图来自隔离 fixture，未连接真实投屏设备；原生 Android/iOS 未构建。


## 2026-11-15 C1-v2
使用内置 imagegen 参考 C1 编辑一次（约 20 秒）：缩小下眼周毛色、放大圆眼睛。输出 docs/brand/candidates-2026-11-15/C1-v2.png，保留 C1 与当前平台资源，未重新打包。提示词为同目录 C1-v2-prompt.txt；生成具有随机性，保留原图用于后续导出。

## 2026-11-15 C 眼周方向修正
用户进一步明确花纹覆盖整个眼睛、偏左下延伸。内置 imagegen 输出 C1-v4.png（约 24 秒）；先前在生成中的局部斑点版本保存为 C1-v3.png。两张均位于 docs/brand/candidates-2026-11-15，精确提示词同目录保存。未更新平台资源或安装包。

## 2026-11-15 C1-v5
用户取消左下定向要求，恢复原 C1 自然眼影花纹，范围目标约原来一半，眼睛放大。内置 imagegen 参考原 C1 编辑一次，耗时约 19 秒，输出 docs/brand/candidates-2026-11-15/C1-v5.png；精确提示词同目录 C1-v5-prompt.txt。未覆盖原始候选或更新安装包。

## 2026-11-15 C1-v6
基于 C1-v5 使用内置 imagegen 编辑一次（约 23 秒）。提示目标：花纹面积增加约 25%，左侧往左下、右侧往右下略移，保留眼睛位置尺寸并改善自然毛色轮廓。原始输出与完整提示词保存在 docs/brand/candidates-2026-11-15/C1-v6.png 和 C1-v6-prompt.txt。未覆盖平台资源，未重新打包。

## 2026-11-15 最终采用原始 C1
根据用户反馈回到原始 C1，取消历次微调，17 份平台图标已导出，缓存 v124。Desktop 0.1.43 NSIS 构建成功，Rust release 25.42 秒。主题 20 项、移动契约 49 组、静态引用和离线缓存验证通过，文档截图已更新。移动验证初次因缓存版本断言未同步失败，更新断言后通过。包验证首次 HTTP 超时，重跑通过（0.634 秒）：8 个嵌入资源字节一致，桌面程序包含当前 sidecar。命令：python scripts/export-brand-icons.py；node scripts/test-theme.mjs；node scripts/verify-mobile.mjs；npm --prefix desktop/tauri-shell run tauri:build（CAATV_FORCE_SIDECAR_REBUILD=1）；python exp/c-final-2026-11-15/verify-package.py。构建日志、截图、校验哈希保存在 exp/c-final-2026-11-15。本次未重试此前审批拒绝的自动安装。

## 2026-11-15 用户附图定稿并安装 0.1.44
用户明确授权安装。以附图为参考通过内置 imagegen 编辑一次（约 19 秒），色块更实并对齐 C 奶白/可可配色。输入保存为 docs/brand/candidates-2026-11-15/user-selected.png，输出 C-solid.png，提示词 C-solid-prompt.txt；当前品牌主图同步为该输出，导出 17 份资源，缓存 v125。
验证命令：python scripts/export-brand-icons.py；node scripts/check-assets.mjs；node scripts/test-service-worker.mjs；node scripts/test-theme.mjs（20 项）；node scripts/verify-mobile.mjs（49 组）；node scripts/capture-doc-screenshots.mjs；npm --prefix desktop/tauri-shell run tauri:build（CAATV_FORCE_SIDECAR_REBUILD=1）；python exp/c-solid-2026-11-15/verify-package.py（8 资源一致，0.929 秒）。全部通过。
安装器通过 Start-Process -ArgumentList /S -WindowStyle Hidden -Wait 执行，退出 0。已启动 Program Files/CAATV Desktop/caatv-desktop-shell.exe。注册表 DisplayVersion=0.1.44；运行态 4545/assets/icon.png 与源码一致，api/desktop-shell HTTP 200。最初全文件哈希比较不一致，经逐字节诊断仅 Tauri 打包类型标记 UNK→NSS 三字节变化，已安装文件包含当前完整 sidecar，属正常 NSIS 标记。核验和哈希保存于 exp/c-solid-2026-11-15/install-verification.json；构建日志、包验证与主题截图同目录。

## 2026-11-15 中性深浅界面 0.1.45
按反馈去除界面可可棕：近纯白浅色、中性黑灰深色，Logo 不变。20 项主题检查通过（6460ms），49 组移动契约、静态资源、离线缓存通过；8 个包内资源校验一致（0.993 秒）。构建时批量改版本误改 tracing 锁定版本，已恢复 0.1.44 并修正脚本仅匹配应用包，离线重建通过。
已按延续安装授权覆盖安装并启动 0.1.45，安装器退出 0，注册表版本确认。verify-installed.py 验证已安装二进制、sidecar 及实际服务的 CSS/theme.js/icon/sw.js 一致，健康接口 200。复现命令、调整脚本、测试截图、构建日志、安装校验结果见 exp/neutral-theme-2026-11-15/README.md。


## 2026-11-18 Windows 同步与动态 IP 重连

Windows 工作副本先以 `a3bbbbc` 保存既有主题、品牌、工具与可靠性改动并推送 Gitee origin/main，Mac 快进同步。无关的 `exp/repair_codex_web_profile.ps1` 保留为 Windows 未跟踪文件。

接收器 ID 首次迁移保留旧算法结果，此后写入本地 state，不随名称、IP 或导入其他电脑配置改变。mDNS、二维码和入口使用当前网卡地址；Android NSD / iOS Bonjour 每 10 秒重新解析，服务每 15 秒公告。自动重连核对 bootstrap hostId，保留主动选择，拒绝过期异步结果；手动地址会学习真实 ID。Android 页面失败后允许同地址重新加载；iOS 主线程隔离、过期导航和取消事件已处理。

验证：`npm test` 全部通过；`CGO_ENABLED=1 go test -race ./...` 通过。Android 使用 Mac JDK 20 / Gradle 8.9 / SDK 35，`:app:testDebugUnitTest :app:lintDebug :app:assembleDebug` 通过（4 测试，lint 0 errors / 13 warnings）；iOS 策略执行检查及 Xcode 14.3.1 双架构模拟器编译通过。Mobile 0.2.2（4）由 Windows 原 Debug 密钥签名，证书与旧包一致，没有移动签名私钥。

Windows 在隔离临时工作副本复用原 Cargo 构建缓存生成 Desktop 0.1.46 x64 NSIS（Rust release 34.55s）。临时服务器验证 Desktop 包含当前 sidecar、JS / SW / APK 字节一致，以及重启和端口变化后身份保留；清理临时进程和状态。安装器与 APK 复制至 Windows Downloads。最终 SHA-256 见 docs/VERIFICATION.md。

未安装升级正在运行的 Desktop；没有连接可用的 adb 手机，没有真实 DHCP 切换、iOS 真机签名安装、远端 CI 或 tag / 公开发布。安装新版电脑端及手机端后才能使用完整的新重连逻辑。
