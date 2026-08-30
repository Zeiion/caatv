# CAATV 全系统功能审计与播放优先级优化（2026-08-31）

## 目标与版本

- 审计范围：Remote、Desktop Web、Host Console、Cast Receiver、Tauri Desktop Shell，以及支撑它们的发现、配对、接收、播放、队列、自动化、设备与系统控制接口。
- 发布版本：static v105，Desktop 0.1.29。
- 审计时间：2026-08-31 01:12–01:45（Asia/Shanghai）。
- 设计依据：`design-system/caatv-mobile/MASTER.md` 的“状态优先”“轮询不能覆盖用户主动选择”“44px 操作目标”和渐进披露规则；UI/UX Pro Max 检索结果进一步要求导航有明确 active state、完整键盘路径和即时状态反馈。

## 功能地图

| 领域 | 主要入口 | 当前能力 | 审计结论 |
| --- | --- | --- | --- |
| 接收与发现 | `/cast`、DLNA、DIAL、FCast、Bonjour/mDNS | URL、本地媒体、HTML5/mpv、协议发现、状态回报与故障恢复 | 主链路完整；开发副本因正式服务占用 46899 会显示 FCast 不可用，安装态正常 |
| 手机遥控 | `/remote`、WebSocket、`/api/mobile/media` | 智能场景、方向盘、触控板、键盘、圆表、原生媒体控制、动作传感器桥接 | 375×812 无横向溢出；顶部控制按显式播放来源切换 |
| 播放管理 | `/desktop`、Remote 首页、Host 媒体区 | Cast、浏览器助手、前台视频、Windows 媒体会话、进度、音量、扬声器、定时 | 功能齐全，但 Desktop 首屏此前把接收 Hero 放在播放状态之前 |
| 内容管理 | 待播、收藏、历史、快速重播 | 多端共享队列、排序/批量/撤销/模式、收藏与续播 | 有明确空态和危险操作确认 |
| 自动化 | 播放规则、自动声音聚焦、宏、TV Mode、定时 | 按来源应用，支持撤销和共享状态 | 高级配置留在局部折叠区或 Host，没有继续扩张主导航 |
| 设备与系统 | 配对、局域网信任、显示器、WOL、应用、电源、声音路由 | 多设备共同控制、显示器/应用/电源操作、诊断 | Host 能力最完整；危险电源动作使用 1.2 秒按住确认 |
| 桌面壳 | Tauri 总览、接收与配对、设置 | sidecar 生命周期、托盘、自启、诊断、外部网页工具 | 原先没有直接的“播放管理”入口，本轮补齐 |

## 发现与优先级

| 优先级 | 发现 | 证据 | 处理 |
| --- | --- | --- | --- |
| P0 | Desktop 协议状态永远可能显示 `DLNA — · FCast —` | 后端 JSON 为 `ssdpAvailable/fcastAvailable`，前端读取 `SSDPAvailable/FCastAvailable`；安装态实际两者均为 true | 改为 lower-camel 字段，并增加禁止大写字段回归契约 |
| P1 | Desktop 有当前播放时仍默认进入巨大接收 Hero，核心控制落在首屏以下 | 1280×720 实页中“随时可以投到这台电脑”占据首屏，正在播放入口虽存在但未自动进入 | 首次快照若存在统一播放模型则进入“正在播放” |
| P1 | 原逻辑只在 Cast 从空闲变为活动时强制跳转，会覆盖用户正在查看的设备/媒体库页面；浏览器和系统媒体又不会获得同等待遇 | `castStarted` 直接写 `state.view = "playing"` | 改为只做一次初始解析；任何用户 `setView` 都锁定选择，之后轮询只更新内容 |
| P1 | 离开完整播放页后，浏览器/系统媒体在“接收”页不显示顶部迷你控制 | `fullControlVisible` 把 receive 当作完整控制页，但控制实际在巨大 Hero 下方 | 只有真正处于“正在播放”页才隐藏迷你控制 |
| P2 | Desktop Web 导航使用字符字形，视觉语言与原生壳 SVG 不一致；active 状态缺少 `aria-current` | 实页和 HTML 检查 | 用统一线性 SVG 替换结构图标，渲染时维护 `aria-current="page"` |
| P2 | Tauri 桌面壳总览能打开 Remote/Host/Cast，却找不到日常播放管理 | 原生壳工具列表没有 `/desktop` | 新增“打开播放管理”，说明当前来源、队列、声音去向与规则用途 |

未在本轮扩张的事项：WSS/TLS、WebSocket Origin、URL token 和配对限流属于独立安全工程；Host 长管理页的信息重组也需要单独用户任务和更完整的数据迁移/折叠状态方案。

## 实现

1. `desktop-v2.js` 用 `initialViewResolved` 区分首次自动选择与用户主动导航；去掉 Cast 启动时的持续抢页行为。
2. 非播放页始终保留迷你播放器，标题、状态、进度与播放/暂停继续来自统一 `desktopMiniPlaybackModel()`。
3. 修复 `castCompatibility` 三个字段的 JSON 大小写，并覆盖顶部状态和设置卡。
4. Desktop Web 导航和顶部图标改为 SVG，active 项同步 `aria-current`。
5. Tauri 总览新增“打开播放管理”外部工具入口。
6. 静态缓存和四个页面资源统一为 v105；桌面版本升级到 0.1.29。

## 可复现实验与结果

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/desktop-v2.js
node scripts/verify-mobile.mjs
node scripts/verify-desktop-shell.mjs
go test -count=1 -p 1 ./...
go vet ./...
git diff --check

cd desktop/tauri-shell
npm run tauri:build
```

| 检查 | 结果 | 时间/指标 |
| --- | --- | --- |
| 前端契约 | 通过 | 50 组；Remote 203 项、Desktop Web 143 项，含字段大小写负向断言 |
| 桌面壳契约 | 通过 | 13/13 |
| Go 全量 | 通过 | 最终回归：cmd 0.293s、app 3.147s、control 0.238s、store 0.248s |
| Desktop 1280×720 源码实页 | 通过 | 首次进入“正在播放”；DLNA ✓；无横向溢出 |
| Desktop 用户选择保留 | 通过 | 切到“设备”后等待 3.6s 仍停留；顶部迷你条显示 Bilibili 标题与“暂停” |
| Remote 375×812 | 通过 | 首页/遥控/投屏/更多四项可达，无横向溢出 |
| Desktop 375×812 | 通过 | 设置页无横向溢出；迷你播放控制保留；协议文字正确 |
| Tauri release | 通过 | release profile 37.80s；NSIS 构建成功 |
| 安装态 | 通过 | HKLM 版本 0.1.29；`/desktop` HTTP 200；static v105；DLNA ✓、FCast ✓ |

安装包：`desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.29_x64-setup.exe`，9,257,077 bytes，SHA256 `8570898788D49F392D9D4A687B24DD2EEC1C10F6CB376F26B49AE6447B6DCC5A`。

## 结论

系统能力已经形成完整闭环，主要问题在跨入口的信息优先级，而不是继续增加一级功能。优化后，播放存在时先看到播放；用户离开时保留紧凑控制；状态刷新不再夺走导航；协议就绪状态与真实接口一致。后续应优先拆安全专项和 Host 低频管理信息架构，而不是继续向 Remote/桌面首页堆入口。
