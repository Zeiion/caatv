# 浏览器选集 / Bilibili 分 P 实验（2026-08-30）

## 目标

在不向当前播放首屏继续堆固定按钮的前提下，让手机 Remote、Desktop 和 Host Web 能对当前浏览器内容执行真实选集。优先覆盖 Bilibili 分 P、YouTube 播放列表和已有支持站点的剧集链接，并保持多设备共同控制、标签级定向和可验证回执。

## 数据与动作契约

- 浏览器来源新增独立 `episodes` 列表，不再把页面导航链接混入可直接投屏的媒体 `candidates`。
- 每项包含 `url / title / type / index / current`；服务端清理空项、危险协议和重复项，最多保留 48 项，只允许一个 `current=true`。
- 控制请求使用 `type=browser_episode`、`action=select`、`targetId=<pageId>`、`text=<episodeURL>`。
- 服务端只在目标标签最近 20 秒在线、有播放器、所选 URL 精确存在于该标签最近上报列表且不是当前项时，生成 `select_episode` 命令。
- helper 只在页面当前 DOM 中查找匹配的真实 `<a href>` 并触发点击。Bilibili 比较 `bvid/aid + p`，YouTube 比较 `v + list`，允许页面链接携带不同跟踪参数；找不到时回报失败，不把未验证 URL 写入 `location.href`。

## 交互取舍

- 只有真实选集达到 2 项才显示，复用当前播放卡中的原生 `<details>`，避免默认展开大量内容。
- 摘要显示当前标题和总数；展开状态在轮询刷新后保留。
- 当前项使用原生 `disabled` 和 `aria-current=true`，其他项是带完整辅助名称的按钮；Remote 最小项高约 54px，Desktop / Host 均不低于 44px。
- 使用既有黑色 `#0B0B0C` 与绿色 `#32D583`，窄屏单列；列表有最大高度和自身滚动，横屏不把页面撑出视口。

## 可复现命令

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
```

## 自动化结果

| 检查 | 结果 |
| --- | --- |
| helper 行为 | 通过；模拟 Bilibili P1 / P2 / P3 DOM，当前项唯一，页面选集不混入媒体候选；服务端清理后的 P3 URL 能匹配并点击仍带跟踪参数的真实锚点，产生 `applied` 回执。 |
| Go 定向安全 | 通过；覆盖清理、去重、唯一当前项、危险协议拒绝、精确上报 P3 入队，以及未上报 URL / 当前项拒绝且序号不增长。 |
| 前端契约 | 35 组通过；Remote、Desktop、Host、helper 和共享长按模块语法均通过，另外执行选集与长按行为测试。 |
| 全量 Go | 最终通过；`cmd/caatv-server` 0.397s、`internal/app` 2.901s、`internal/control` 0.337s、`internal/store` 0.344s。 |
| Rust | Desktop 0.1.15 的 1 项测试通过；最终测试编译 1.84s。 |
| CSS | Tailwind 最终构建通过；Tailwind 自身 1.239s，完整 npm 命令 1.91s。 |
| Release / 安装 | release 编译 21.15s，完整 NSIS 构建 29.869s；安装包 8,303,880 bytes，SHA-256 `84D62F3C52D0768E19C8C096BB061C439A79F3C181EC281F9129349CB99E0207`；静默安装 exit 0，3.419s。 |
| 安装态 | 桌面壳 0.1.15、23,451,648 bytes，PID 230572；sidecar 14,448,128 bytes，SHA-256 `27515153A5C6AB5704C9C0F9809D68A230A27E3ED667CB4231AE810DDC260208`，与打包输入一致，PID 231060；TCP 4545 / 46899 正常监听。 |
| 静态资源 | 安装态 Remote、Desktop、Host 均引用 `?v=85`，Service Worker 为 `caatv-shell-v85`；helper 返回 200 且包含 `episodes` 与 `select_episode`。 |

## 实页与多设备结果

| 客户端 | 视口与布局 | 操作结果 |
| --- | --- | --- |
| Remote | 390×844 内容宽 375px，无横向溢出；横屏 844×390 内容宽 829px，无横向溢出；选集项约 54.2px，横屏列表约 164px 高并可滚动。 | 摘要为“分 P · P2 · 5 项”；唯一当前项禁用；选择 P3 生成序号 1、目标 `qa-episodes`、精确 `p=3` 命令。 |
| Desktop | 1280×800，内容宽 1265px，无横向溢出；选集项约 52.2px。 | 展开状态在轮询后保留；选择 P4 生成序号 2，仍只定向 `qa-episodes`。 |
| Host | 390×844 内容宽 375px，无横向溢出；选集项约 59.6px。 | 唯一当前项语义正确；选择 P1 生成序号 3，仍只定向 `qa-episodes`。 |

三端依次控制同一来源时命令序号单调递增，没有设备租约或抢占锁。目标标签离线后点击被服务端拒绝；恢复周期心跳后才重新允许控制，这属于预期安全边界。

## 后续候选

1. 移动原生 App 接入系统锁屏媒体控件，把当前来源能力映射到系统上一项、下一项、进度和播放暂停。
2. 只在 helper 能报告真实章节 cue / 时间戳时增加章节列表，复用本次渐进折叠模式，不从标题猜测章节。
3. 对 48 项上限内的长列表增加当前项自动滚入视图；超过上限时由站点适配器优先保留当前项附近窗口，而不是展示不完整头部。
