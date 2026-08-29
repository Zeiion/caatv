# CAATV 同类开源项目调研（2026-08-29）

## 结论先行

没有发现一个成熟项目完整覆盖 CAATV 的全部范围，但每个关键子系统都已有明显更成熟的开源实现。

- 最像 CAATV 完整投屏产品的是 **PlayBridge**：手机找内容、桌面 / TV 接收、队列、续播、遥控、浏览器检测、HLS / DASH / MSE、字幕和多播放内核都已覆盖。
- 最像 CAATV 一期遥控底座的是 **LocalTV Remote** 和 **Remote Touchpad**：手机浏览器/PWA、二维码、触控板、键盘、Windows 输入注入。
- 最像 CAATV DLNA 接收端的是 **Macast**：跨平台 DLNA MediaRenderer，直接以 mpv 为播放器。
- 最值得兼容的开放投屏协议是 **FCast**：MIT 许可、活跃、跨平台发送端/接收端、mDNS、播放状态同步和多发送端同步。
- 最成熟的 TV 媒体中心是 **Kodi**；最成熟的连续画面串流与远程输入底座是 **Sunshine + Moonlight**。
- **go2tv 不是 CAATV 的替代品**。它的方向是“电脑/手机把内容投到电视”，而 CAATV 当前方向主要是“手机把电脑当电视并遥控电脑”。它适合补齐 CAATV 的向外投屏能力。

因此，不建议继续把 CAATV 做成另一个从播放器、投屏协议到远程桌面全部自研的“大而全”项目。更合理的定位是：

> CAATV = Windows 沙发场景编排层：免装手机 App 的 PWA 遥控 + 系统级输入/电源/显示器控制 + TV 启动器/宏 + 多种成熟播放与投屏引擎的统一入口。

## 调研口径

- 功能基线来自本仓库 `README.md`、源码和现有测试。
- 外部能力来自项目官方仓库、官方文档与 GitHub API。
- Stars、发布时间和最后推送时间是 2026-08-29 查询快照，只用于衡量社区与活跃度，不等同于质量。
- 本轮没有安装或运行第三方二进制；“更好”指公开能力、协议完整度、发布/社区成熟度和架构可复用度。真机性能与兼容性需要后续统一对测。

## go2tv 是做什么的

[go2tv](https://github.com/alexballas/go2tv) 是一个 Go 编写的投屏发送端。它从电脑或 Android 选择本地视频、音频、图片或媒体 URL，发现局域网里的 DLNA/UPnP 电视和 Chromecast，再让目标设备播放内容。

它当前还包括：

- DLNA/UPnP 与 Chromecast 双协议发现和播控。
- 本地文件、URL、stdin / `yt-dlp` 管道、字幕和播放列表。
- FFmpeg 直接播放判定、转码以及硬件 H.264 编码探测。
- Chromecast 方向的 RTMP 输入和实验性桌面投屏。
- Windows、macOS、Linux、Android 构建；MIT 许可。

截至查询时，仓库约 1,080 stars，最新稳定版为 `v2.5.0`（2026-08-04），最后推送时间为 2026-08-27。

方向关系如下：

```text
go2tv:   PC / Android  ──媒体──>  Smart TV / Chromecast
CAATV:   Phone PWA     ──意图──>  Windows PC（播放 + 系统控制）
```

所以 go2tv 与 CAATV 的 DLNA 代码处在相反角色：go2tv 是 Control Point / Sender，CAATV 已实现的是 MediaRenderer / Receiver。它最适合用来新增“把 CAATV 当前文件、队列或桌面继续投到客厅电视”的能力，而不是替换现有手机遥控器。

可重点复用或参考的模块：

- `devices/`：DLNA 与 Chromecast 设备发现。
- `soapcalls/`：DLNA AVTransport 等 SOAP 客户端。
- `castprotocol/`：Chromecast 客户端与媒体状态。
- `httphandlers/`、`utils/`：本地媒体 HTTP 服务、MIME、转码与 URL 辅助。
- `rtmp/`：OBS / RTMP 到 Chromecast 的桥接。

## 候选项目对比

| 项目 | 与 CAATV 重合部分 | 明显强项 | 对 CAATV 的缺口 | 2026-08-29 状态 | 许可证 / 建议 |
| --- | --- | --- | --- | --- | --- |
| [PlayBridge](https://github.com/playbridgeapp/playbridge) | 手机选片、桌面接收、队列、续播、手机遥控、浏览器媒体提取、DLNA 发送 | HLS/DASH/MSE/blob 检测；Android TV、Apple TV、Windows/macOS/Linux 接收端；ExoPlayer/MPV/VLC；字幕/音轨；WSS、PIN 与证书固定；协议和多语言绑定 | 仍是 alpha；完整体验更依赖原生手机 App；不以 Windows 全局输入、DDC/CI、电源和任意应用宏为重点 | 282 stars；399 commits；当天仍在发布，最新 TV Player `v0.13.0` | GPL-3.0。第一优先真机对标；学架构和协议，不能直接复制进非 GPL 产品 |
| [LocalTV Remote](https://github.com/creationsofm7/localtv-remote) | Windows Host + 手机 PWA + QR/PIN + WebSocket + 鼠标/键盘/音量 + 托盘/自启 | 产品边界清楚；约 27 MB；Win32 `SendInput`；多手机；Origin 检查、限速、单实例；winget 与安装器体验 | 不含投屏接收、队列、TV 启动器、宏、显示器、电源、文件与多媒体解析 | 2 stars；2026-06 新项目；`v0.1.1` | Apache-2.0。适合逐项审查 Windows 输入、配对安全、安装/防火墙体验 |
| [Remote Touchpad](https://github.com/Unrud/remote-touchpad) | 手机浏览器控制鼠标和键盘、二维码 | Go 实现；Windows、X11、Wayland portal/uinput；多年迭代且 2026 仍活跃 | 只专注输入，不是 TV 编排或投屏产品 | 676 stars；`v1.5.4`（2026-08-02） | GPL-3.0。适合作为手势与跨平台输入质量基准 |
| [Macast](https://github.com/xfangfang/Macast) | 手机向电脑投视频/图片/音乐；DLNA MediaRenderer | mpv 播放器；Windows/macOS/Linux；插件可接 IINA/PotPlayer；约 6.9k stars | 主要是 DLNA 接收器，没有 CAATV 的 PWA 遥控和系统编排；主仓库最近推送较旧 | 6,917 stars；最新正式版 `v0.7`（2022-01） | GPL-3.0。第一优先做 DLNA 真机基线；参考 mpv/renderer 分层，避免直接拷贝 GPL 代码 |
| [FCast](https://github.com/futo-org/fcast) | 自定义投屏协议、桌面接收、mDNS、播控和状态同步 | 开放协议；Windows/macOS/Linux/Android 接收端；DASH/HLS/MP4；多发送端状态同步；SDK/绑定；活跃 | 不是通用 Windows 遥控器；发送生态目前集中于 FCast/Grayjay | 671 stars；最新 Desktop Receiver `3.0.4`（2026-08-28） | MIT。最值得 CAATV 原生兼容或复用的投屏协议 |
| [Kodi](https://github.com/xbmc/xbmc) + [Chorus2](https://github.com/xbmc/chorus2) | 把电脑变成 TV、媒体库、队列、网页遥控、UPnP 接收/发送 | 20k+ stars 的成熟媒体中心；插件生态；硬件解码；JSON-RPC；官方 Web UI 和 Android 遥控 | 重、强媒体中心假设；不提供 CAATV 这种任意 Windows 应用触控板与系统/显示器编排 | Kodi 约 21.1k stars，主仓库持续活跃 | GPL。适合作为外部可选播放/媒体库后端，不建议重新实现其媒体库生态 |
| [KDE Connect](https://github.com/KDE/kdeconnect-kde) | 手机触控板/键盘、媒体遥控、文件/URL、剪贴板、远程命令、设备发现和配对 | 多平台、TLS、丰富移动/桌面集成、长期维护 | Windows 体验并非其最强主场；手机需安装 App；不负责电脑作为投屏接收器/TV 壳 | 约 4.0k stars；2026-08 仍活跃 | GPL-2/3。适合作为设备协议、安全与功能边界参照 |
| [Sunshine](https://github.com/LizardByte/Sunshine) + Moonlight | 连续桌面画面、低延迟鼠标/键盘/触控/游戏手柄、应用启动 | 硬件编码、4K/HDR、Windows/Linux/macOS、成熟远程串流生态 | 需要 Moonlight 客户端；比 PWA 遥控重；核心目标是画面串流而非电视式内容 handoff | 约 40.6k stars；46 个 release；2026 仍活跃 | GPL-3.0。CAATV 若做连续远程桌面，应集成它而非重写编码/传输栈 |
| [Immortal](https://github.com/starbrightlab/immortal) | 手机 PWA、QR+PIN、mDNS 多设备、触控板、键盘、媒体状态、App 启动器和宏 | 交互模型与 CAATV 很接近；多 Portal 切换、token/roster 恢复、场景 preset 的设计完整 | 目标是 Meta Portal Android 设备，不是 Windows；不做通用桌面投屏协议 | 160 stars；`v1.73`（2026-08-18） | MIT。很适合参考手机端信息架构、多主机和宏体验 |

## 谁真的“比我们做得更好”

按子领域回答，而不是硬选一个总冠军：

1. **投屏产品完整度：PlayBridge 更强。** CAATV 现在依赖 HTML5 video、网页外部打开与浏览器助手；PlayBridge 已把原生浏览器检测、HLS/DASH/MSE、请求头转发、字幕/音轨、多播放引擎、进度续播和多端接收连成产品。
2. **DLNA 接收播放可靠性：Macast 更有积累。** 它直接把 DLNA renderer 和 mpv 组合，播放器能力远强于浏览器 `<video>`；但维护节奏偏慢，不能只看 stars。
3. **开放投屏协议与安全：FCast / PlayBridge 更强。** FCast 协议已经处理版本、播放状态、多发送端同步和 SDK；PlayBridge 还明确实现 WSS、PIN、证书固定和协议文档。
4. **连续画面与输入延迟：Sunshine 更强。** 这是编码、采集、网络抖动、虚拟输入和 GPU 兼容的深坑，没有理由由 CAATV 从零实现。
5. **通用手机-电脑联动：KDE Connect 更成熟。** 文件、剪贴板、通知、媒体、命令和 TLS 生态都远超 CAATV，但它不是免安装 PWA，也不是 Windows TV 专项产品。
6. **Windows 免 App 沙发遥控的功能宽度：CAATV 仍有独特性。** 目前没发现其他单一项目同时把 PWA 触控板、系统级输入、TV Launcher、宏、睡前方案、WOL、DDC/CI 多显示器、投屏队列、Cast handoff、文件分享和 Host 诊断放在一个 Windows 产品里。

## CAATV 当前最需要补的，不是更多按钮

### 1. 播放内核

现有 HTML5 接收页对编码格式、字幕、音轨、请求头、HLS/DASH 和错误恢复的天花板很低。建议增加 mpv 后端：

- 默认优先 mpv / libmpv 播放，HTML5 `/cast` 保留为无依赖降级。
- 将队列、进度、倍速、字幕、音轨和错误统一到现有 Cast 状态模型。
- 第一阶段只做独立进程 + IPC，降低与 Tauri/Go 的链接和许可证复杂度。

### 2. 协议兼容层

- 原生兼容 FCast，比继续扩充私有 CAATV Cast 协议更容易获得发送端生态。
- 保留 DLNA renderer，用 Macast 作为真机行为基线。
- 引入 go2tv 的 sender 能力，使 CAATV 可以在“电脑播放”和“继续投到电视”之间 handoff。

### 3. 安全基线

本仓库当前源码仍是明文 `http://` / `ws://`，WebSocket `CheckOrigin` 返回 `true`，token 可进入 query string，认证 Cookie 未设置 `HttpOnly`。这在可信家庭 LAN 的 MVP 可以工作，但与 PlayBridge 的 WSS + PIN + 证书固定已有明显差距。

建议至少完成：

- WebSocket Origin allowlist，并拒绝未知网页直接借用已配对浏览器会话。
- token 不再放 WebSocket URL 或普通 URL，改用安全的会话协商。
- Cookie 增加 `HttpOnly`，HTTPS 模式增加 `Secure`，高风险动作使用短时授权或本机确认。
- 配对尝试限速、短 PIN 过期、token 可轮换，并在诊断中明确当前安全模式。
- 局域网 TLS 可采用首次配对证书固定，避免依赖公网 CA。

### 4. 产品边界

不要正面复制 PlayBridge 的“全内容生态”，也不要复制 Kodi 的媒体库。CAATV 的护城河应是：

- 手机上无需安装 App，扫码即用。
- 控制的不只是播放器，而是整个 Windows 沙发体验。
- 显示器、电源、浏览器、启动器、宏和投屏在一个上下文感知遥控器里。
- 可以把成熟外部引擎（mpv、FCast、go2tv、Kodi、Sunshine）组织成统一体验。

## 建议执行顺序

1. 对 PlayBridge Desktop、FCast Receiver、Macast 做同一台 Windows + 同一手机/网络的真机对测。
2. 先完成 mpv 独立进程播放技术验证，再决定是否替换默认 HTML5 接收页。
3. 实现最小 FCast receiver：发现、Play/Pause/Resume/Stop/Seek、状态与错误回报。
4. 用 go2tv 模块实现只读设备发现和一个 MP4 URL 发送实验，验证许可证、依赖体积和 Windows 防火墙行为。
5. 收紧配对/WebSocket 安全后，再扩大外部控制入口。
6. 连续远程桌面直接做 Sunshine 启动/状态/深链集成，不自研编码协议。

## 许可证提醒

当前 CAATV 仓库根目录没有 `LICENSE`。在复制或链接任何外部实现前必须先决定 CAATV 的分发许可证。

- MIT：go2tv、FCast、Immortal，可在保留版权/许可证声明的前提下复用。
- Apache-2.0：LocalTV Remote，可复用但要保留 NOTICE/许可证并留意专利条款。
- GPL：PlayBridge、Macast、Remote Touchpad、Kodi、KDE Connect、Sunshine。若不准备让 CAATV 以兼容 GPL 的方式分发，优先按公开协议重写互操作层，或把它们作为用户单独安装/启动的外部程序；具体打包方式仍应做许可证审查。

## 主要来源

- [go2tv 官方仓库](https://github.com/alexballas/go2tv)
- [PlayBridge 官方仓库](https://github.com/playbridgeapp/playbridge)
- [FCast 官方仓库](https://github.com/futo-org/fcast) 与 [官方协议文档](https://docs.fcast.org/protocol/)
- [Macast 官方仓库](https://github.com/xfangfang/Macast)
- [LocalTV Remote 官方仓库](https://github.com/creationsofm7/localtv-remote)
- [Remote Touchpad 官方仓库](https://github.com/Unrud/remote-touchpad)
- [KDE Connect 官方仓库](https://github.com/KDE/kdeconnect-kde)
- [Kodi 官方仓库](https://github.com/xbmc/xbmc)、[UPnP/DLNA 设置文档](https://kodi.wiki/view/Settings/Services/UPnP_DLNA) 与 [Chorus2 Web UI](https://github.com/xbmc/chorus2)
- [Sunshine 官方仓库](https://github.com/LizardByte/Sunshine)
- [Immortal 手机遥控设计](https://github.com/starbrightlab/immortal/blob/main/docs/features/remote.md)
## 2026-08-29 Bilibili / 抖音原生手机 App 接收端补充

现场请求的 User-Agent 为 `Linux/3.0.0 UPnP/1.0 Platinum/1.0.5.13`。手机已经完成 SSDP `upnp:rootdevice` 搜索，并依次读取 CAATV 的 device description、AVTransport、RenderingControl、ConnectionManager 和 Microsoft registrar SCPD，但没有继续发送 `SetAVTransportURI`。因此瓶颈不在“手机和电脑不通”，而在手机端对接收器描述的兼容筛选以及 Bilibili 私有能力缺失。

对照项目：

| 项目 | 与本任务相关的能力 | 本轮采用方式 |
| --- | --- | --- |
| [Macast-plugins / Nirvana](https://github.com/xfangfang/Macast-plugins/tree/main/nirvana) | 公开实现 Bilibili “哔哩必连” `NirvanaControl:3` 服务、`NVA/1.0` 握手和二进制命令帧 | 作为协议行为参考；CAATV 用 Go 独立实现 listener、握手、帧解析和播放控制，没有引入 Python/CherryPy 运行时 |
| [MiracastReceiver](https://github.com/weekdayjast/MiracastReceiver) | Android TV 接收端，README 明确列出 Bilibili 等 Android App 的 DLNA 接收 | 用于确认标准 DMR 路径仍需保留；CAATV 同时提供标准 DLNA 与 Bilibili NVA 两条路径 |
| [Platinum](https://github.com/plutinosoft/Platinum) | 手机现场 User-Agent 对应的 UPnP SDK | 用于判断真实手机已进入 UPnP 设备预检，而不是 CAATV 自检流量 |

实现结论：

- 标准设备描述改为最通用的 `MediaRenderer:1`，只声明一组 AVTransport / RenderingControl / ConnectionManager v1 服务，避免重复 v1/v2 service 让旧版 Platinum 控制端筛选失败。
- 新增 Bilibili `urn:app-bilibili-com:service:NirvanaControl:3`、设备能力字段、SCPD、SOAP 预检，以及同端口 `NVA/1.0` 长连接。
- NVA 实现覆盖 `Play`、`PlayUrl`、`Pause`、`Resume`、`Seek`、`SetVolume`、`Stop` 和心跳；`Play` 使用手机下发的账号授权参数请求 Bilibili TV 播放地址。
- 抖音没有公开、稳定的官方私有投屏协议资料，因此不伪造专有能力；它继续使用标准 DLNA MediaRenderer 路径。真实 App 版本是否额外过滤设备仍以现场请求为准。
