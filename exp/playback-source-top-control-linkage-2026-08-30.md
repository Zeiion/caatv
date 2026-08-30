# 播放来源与上方控制联动（2026-08-30）

## 目标

Remote 的“播放来源 / 网页来源”不是单纯的列表高亮。用户显式选择内容后，上方完整控制、跨页面紧凑播放条与播放定时必须控制同一个来源，并保持到用户再次选择或来源失效。

## 根因

旧版在点击系统媒体来源后只写入 `state.mediaSessionId`，但 `contextKind()` 仍先判断活动 CAATV Cast 和前台浏览器视频。因此按钮会短暂高亮，顶部标题和动作却可能继续指向前台 Chrome 或 Cast。`miniPlaybackModel()` 又独立优先判断 Cast，使完整卡和紧凑播放条可能产生不同目标。

另外，系统媒体与网页来源分别使用带自动回退的选择函数渲染高亮；选择其中一类后，另一类仍可能同时显示一个 `active` 项，无法准确表达当前控制归属。

## 修复与优先级

新增 `explicitPlaybackContext()`，只读取仍然存在的显式网页 / 系统媒体选择。统一上下文优先级如下：

| 优先级 | 来源 | 说明 |
| --- | --- | --- |
| 1 | 用户显式选择的网页或系统媒体来源 | 持续拥有控制权，直到再次选择或来源失效 |
| 2 | 活动 CAATV Cast | 无显式选择时使用 |
| 3 | 前台浏览器视频 | 无显式选择和 Cast 时自动识别 |
| 4 | 正在播放的系统媒体会话 | 自动回退 |
| 5 | 可用网页来源 / 系统媒体会话 / 普通桌面 | 最终回退 |

`miniPlaybackModel()` 先读取相同的 `contextKind()`，只有共享上下文确实是 Cast 时才使用 Cast 模型。来源切换统一调用 `renderPlaybackSelectionSurfaces()`，一次刷新 Remote 完整卡、首页、紧凑播放条、播放定时和原生媒体会话。来源按钮使用 `aria-pressed` 表达唯一选择，并通过短暂 toast 明确反馈“上方控制已切换到 …”。

## 实页结果

测试环境为 Windows 11、`http://127.0.0.1:4554/remote`，前台 Chrome 正在显示腾讯视频，同时存在 `Chrome` 与 `mpv.exe` 两个 Windows 媒体会话。

选择 `mpv.exe` 后：

- 顶部从前台 Chrome 标题切换为 mpv 当前媒体标题；来源标签切换为 `exe`。
- 进度显示 `0:02 / 6:55`，顶部 9 个带目标的进度 / 音量 / 播放动作全部使用 `data-target-id="mpv.exe"`。
- 两个来源的 `aria-pressed` 从 `[false, false]` 变为 `[false, true]`，只保留一个已选来源。
- 4.2 秒状态轮询后仍保持 `mpv.exe`，没有被前台 Chrome 抢回。
- 切到“更多”后，紧凑播放条可见且目标仍为 `mpv.exe`；播放定时入口同步可用。
- 375×812：文档宽度 `360 / 360`，无横向溢出；来源按钮约 `298.4×59.4px`。
- 812×375：文档宽度 `797 / 797`，无横向溢出；顶部动作仍全部指向 `mpv.exe`。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go vet ./...
go run ./cmd/caatv-server --addr 127.0.0.1:4554 --data-dir .tmp/playback-source-linkage-v99 --assets-dir ui
git diff --check
```

## 校验状态

| 检查 | 结果 |
| --- | --- |
| JavaScript 语法 | 通过 |
| 前端契约 | 49 组通过；Remote JS 196 项；新增显式来源优先于 Cast / 前台视频以及紧凑播放条共享优先级的顺序检查 |
| 真实来源切换 | 通过；顶部标题、进度、动作目标、唯一选择语义、轮询保持和跨页面播放条均联动 |
| 响应式 | 375×812 与 812×375 均通过，无横向溢出，来源按钮超过 48px 触控高度 |
| Go 全量 / vet | 首次运行被工作区内同时进行的 Bilibili 清晰度功能未完成实现短暂阻断；实现落盘后复跑通过：`cmd/caatv-server` 0.337s、`internal/app` 3.259s、`internal/control` 0.310s、`internal/store` 0.331s；`go vet ./...` 通过 |
| Desktop 构建 / 安装 | Desktop 0.1.24 / static v99 NSIS 构建并静默覆盖安装成功；安装包 9,250,337 bytes，SHA-256 `1ED7C6EFA67FDA6866756D04DD53C877230D0DA8A841E65491157B1124CD9375`；安装退出码 0 |
| 安装态 | 注册表、shell file/product version 均为 0.1.24；`:4545/remote` 引用 `remote-v2.js?v=99`，脚本包含显式来源与统一渲染逻辑；安装态再次选择 `mpv.exe` 后 9 个顶部目标全部为 `mpv.exe` |

## 设计依据

本轮使用 `ui-ux-pro-max` 的状态清晰、语义化选择、禁用状态、成功反馈、触控目标、快速切换直接落到最终状态和移动端无横向滚动规则。未新增视觉体系或动画，继续使用项目既有黑绿设计系统。
