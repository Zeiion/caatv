# CAATV

> Windows 正式桌面用户入口是 `caatv-desktop-shell.exe`；Go server 已作为内嵌 sidecar 写入 Tauri exe，启动时释放到 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar` 后由桌面壳管理。`dist\caatv-windows-amd64\caatv.exe` 仍保留为便携 Host / 开发诊断入口。

排查 DLNA / DIAL 时要确认当前运行的是桌面壳释放到 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar` 的 sidecar，而不只是仓库里的 `desktop\tauri-shell\src-tauri\binaries\caatv-server-x86_64-pc-windows-msvc.exe` 已更新。更新 Go sidecar 后需要重新构建并重启 `desktop\tauri-shell\src-tauri\target\release\caatv-desktop-shell.exe`，否则 AppData 里可能继续运行旧 hash 的 sidecar，表现为 `/api/cast/compatibility` 缺失或 `/dlna/description.xml` 仍是旧服务描述。

CAATV（Computer as a TV）是一个面向大屏娱乐和沙发场景的局域网遥控 MVP。当前实现采用：

- 手机端：内嵌静态 H5 / PWA
- 电脑端：Go 本地 HTTP + WebSocket 服务
- 通信：扫码配对 + WebSocket 高频指针事件 + HTTP 低频动作指令
- 一期范围：局域网、多设备协同控制、Windows 优先

## 当前实现

### 当前主交互（V2）

- 手机端固定为“首页 / 遥控 / 投屏 / 更多”四个入口：首页会把 Cast、浏览器助手、前台 Bilibili / 抖音视频和 Windows 系统媒体统一识别为 Now Playing；遥控内部再选择智能场景、方向键、触控板或键盘。
- 投屏开始只在状态从空闲变为播放时跳回首页，之后不会持续抢走用户正在操作的页面；多个已配对手机可同时控制同一台电脑。
- 桌面 `/desktop` 是日常接收器，只展示接收、动态出现的正在播放、媒体库、设备和设置；复杂设备、文件、显示器、日志和协议诊断统一留在 `/host`。
- 手机投屏页支持链接立即播放 / 接着播放 / 加到队尾、本地音视频上传播放、队列、收藏和最近投屏；PWA 分享进来的链接或本地媒体仍会进入这条投屏流程。
- 旧版 Flow Dock、完整配置编辑器和实验性低频功能不再堆在手机首页；对应 Host 级数据和高级能力继续由 Host Console 与现有 API 保留。

- 二维码配对
- 手机端触摸板
- 单击 / 双击 / 右键 / 双击按住拖拽 / 拖拽锁定 / 双指滚动与横滑
- 键盘文本输入与常用按键
- 浏览器快捷控制
- 音量 / 媒体控制：Windows 系统媒体来源按 Chrome、PlayBridge 等会话独立展示播放 / 暂停、上一项 / 下一项、快进 / 快退、应用音量和精确进度；只有来源声明支持定位时才显示拖动条；多个来源可一键全部暂停、只播当前，或保留画面并把其他应用降到 15%，随后只恢复 CAATV 亲自暂停 / 压低的来源
- TV Mode 启动入口
- CAATV Cast 局域网内容投屏：媒体 URL 以 mpv 为主播放内核，找不到 mpv 时才降级到 `/cast` HTML5 接收页；投屏启动后自动全屏；PWA 支持链接、本地音视频、收藏、待播和浏览器候选
- Cast handoff：投屏控制面板可把当前投屏窗口移到指定 E 显示器
- Bonjour / mDNS 自动发现：发布 `_caatv._tcp.local`，并通过 `/api/discovery` 缓存附近 CAATV 主机
- FCast v3 接收端：发布 `_fcast._tcp.local`，监听 TCP `46899`，支持 HLS / DASH / MP4、URL / inline content、请求头、暂停 / 恢复 / 停止 / 拖动 / 音量 / 倍速和多发送端状态同步
- 手机端历史主机列表：配对页 / 设置页可查看最近与附近主机，并一键切换
- DLNA / UPnP MediaRenderer 基础兼容：SSDP 发现、设备描述、AVTransport 基础控制
- DIAL 轻量发现与 CAATV app 入口：支持 `Application-URL`、应用状态查询、用 URL 启动 Cast 和停止投屏
- 启动器与 TV Mode 磁贴：可在手机端新增、编辑、删除网页或本地命令入口，手机端与 Desktop 大屏主页都支持整卡点击，并展示类型、目标和最近使用状态
- TV Mode 联动手机遥控：启动成功后自动切到遥控盘和视频播控面板
- 遥控盘 / 触控板 / 空鼠三模式
- 手机横屏遥控布局：短高度横屏下左侧保留当前主控模式，右侧并排放视频遥控、睡前方案和场景动作，底部导航与快速指令保持可达
- Flow Dock 自定义：手机端可替换“快捷场景”折叠区的 6 个高频动作入口
- 主屏快捷操作条自定义：手机端可替换 3×3 视频播控按钮
- 本机成员配置：同一台手机可保存多套遥控习惯、辅助模式、Flow Dock 和快捷操作条，并可复制备份文本迁移到新手机；手机设置页提供独立 Host 迁移分组，可迁移启动器、TV Mode、宏、WOL、投屏收藏 / 最近投屏和显示器备注
- 全局快速指令：手机端可搜索并直接执行动作、睡前方案、WOL 唤醒目标、本机成员配置保存 / 启用 / 备份 / 导入、Host 配置备份 / 导入 / 打开迁移、文本片段、上传文件投屏 / 待播 / 重命名 / 下载 / 复制链接、链接解析候选、桌面浏览器候选、投屏收藏 / 最近投屏 / 待播队列、DLNA / DIAL 兼容排障、启动器、TV Mode、宏和 E 显示器操作
- 陀螺仪空鼠 H5 实验模式：启用、暂停、校准、左键、右键和双击
- 语音短指令 H5 渐进增强：手动监听“暂停”“全屏”“30 分钟关机”等单句指令
- 辅助功能模式：大字、高对比和极简六键遥控
- 可关闭触感反馈：方向键、OK、边缘手势和动作成功反馈可按本机偏好启停
- 手机端防息屏：支持 Screen Wake Lock 的浏览器可在遥控 / 投屏时保持屏幕常亮，不支持时在设置页明确提示
- 手机剪贴板 / 文本投递：读剪贴板、投前台、地址栏打开和本机常用片段
- 前台场景识别：根据当前窗口推荐浏览器、视频、键盘等手机面板
- 大屏 OSD 状态提示：Desktop / Cast 显示手机动作、投屏、定时、设备连接等短反馈，并对媒体 / 音量动作显示状态条
- 三指拖动与控制端持久化触控配置
- 定时关机 / 定时重启自定义分钟数 / 状态 / 取消
- 显示器亮度预设、全局开关屏幕和兼容 DDC/CI 的指定 E 屏亮度 / 开关
- 锁屏 / 睡眠 / 重启 / 关机二次确认
- 桌面 Host Console：二维码、地址、配对设备管理、在线控制状态、局域网发现、最近事件、真机自检、可复制诊断报告，并支持 Host 配置备份 / 导入
- 桌面接收页：`/desktop`，展示待机接收、动态 Now Playing、待播 / 收藏 / 历史、手机配对和核心接收状态；高级操作统一链接到 Host Console
- Windows 系统媒体会话：手机、Desktop 和 Host Console 可同时发现并区分浏览器、PlayBridge、Spotify 等后台播放来源，按来源独立播放 / 暂停、上一首、下一首、跳转、调节应用音量和静音；“压低其他”在不停止其他画面的前提下突出当前应用声音，可跨控制端恢复原音量；Bilibili 等网站继续保留页面级快进、弹幕、选集与播放器全屏；播放设置会显示最近自动调整的实际效果、触发原因和部分失败
- Windows 应用声音去向：手机、Desktop 和 Host Console 可查看音频当前实际从哪个扬声器播放，并把 Chrome、PlayBridge、Steam 等应用固定到指定输出或恢复为跟随系统默认；直链 / 本地媒体还可在投屏前选择 mpv 扬声器并在播放中切换
- 统一“当前播放”：手机首页和 Desktop 动态“正在播放”入口都会显示当前可控内容；Bilibili / 抖音、浏览器助手和 Windows 系统媒体按来源提供上一项 / 下一项、快退 / 快进 10 秒与 30 秒、播放暂停，以及来源确实支持时的播放器全屏。有限时长内容还可长按原 ±10 秒按钮预览目标时间，松手只提交一次精确跳转；Bilibili 分 P、YouTube 播放列表和受支持站点的真实剧集链接会在当前播放卡中按需展开，播放器实际提供两个以上 `chapters` TextTrack cue 时还会显示章节标题与时间段。选集和章节命令都只发给原标签页，并由服务端按最近上报内容校验；手机经 DLNA、FCast、哔哩必连或 CAATV Cast 投来的内容则通过接收端播放会话控制，不依赖浏览器前台
- 原生移动系统媒体控制：Android 通知栏 / 锁屏 / 耳机按键和 iOS 控制中心 / 锁屏 / 耳机按键会显示电脑当前播放的标题、来源和真实进度，并按来源能力开放播放、暂停、上一项、下一项、10 / 30 秒跳转与精确进度；原生壳直接调用配对保护的 `/api/mobile/media`，不依赖后台 WebView 执行 JavaScript。每次动作都携带来源类型与目标 ID，内容已经切换时拒绝陈旧按钮，多个手机继续共同控制而不抢占
- 跨页面“正在播放条”：手机和 Desktop 离开完整播放页后仍可查看标题、来源、状态与进度，并直接播放 / 暂停；点击回到原完整控制。Bilibili helper 在 Desktop 也提供页面级快退、快进和播放器全屏，而不是只控制浏览器窗口
- 安全应用管理：三端只列出有可见窗口的用户应用，优先发送 `WM_CLOSE` 保留应用自己的保存提示；强制结束需要再次确认、重新校验 PID 与进程名，并保护 CAATV、Explorer 和系统关键进程。列表会后台自动更新，但仅在内容真实变化时重绘；Desktop 默认收起，展开状态、焦点和滚动位置不会被轮询打断
- 可靠的电脑与电源控制：Remote、Desktop 和 Host 都提供打开 / 关闭屏幕、锁定、睡眠、重启、关机，以及 1–720 分钟自定义定时关机 / 重启。关屏会被服务端视为高风险操作，关屏、睡眠、重启、关机和定时任务都必须持续按住 1.2 秒；亮屏同时发送 Windows 显示电源恢复与可逆输入事件，单屏 DDC/CI 失败时自动回退到全局唤醒
- 手表小屏遥控：约 451×500px 以下自动进入“鼠标 / 控制器 / 其他”三页紧凑模式，支持分页点和左右滑动，手机尺寸仍保持标准 Remote
- Tauri 桌面壳：`desktop/tauri-shell`，内置 sidecar、系统托盘、隐藏到托盘和 Windows 开机自启开关

## 项目结构

```text
cmd/caatv-server/      Go 入口
internal/app/          HTTP / WebSocket 服务与动作路由
internal/control/      Windows 执行层与非 Windows 降级实现
internal/store/        配对设备、启动器、TV Mode 配置持久化
ui/static/             手机端 PWA 与桌面 Host Console 静态资源
mobile/android/        Android 原生发现壳（NsdManager + WebView）
mobile/ios/            iOS / iPadOS 原生发现壳（Bonjour + WKWebView）
design-system/         CAATV Mobile 视觉 token、交互规则与反模式
TODO.md                需求拆解与迭代清单
caatv_requirements_for_codex.md
```

## 架构说明

### 技术栈选择

- `Go`：直接做本地常驻服务、配对、路由和静态资源托管，部署最轻。
- `原生 H5 / PWA`：本轮优先把 MVP 闭环做通，不引入前端构建链；后续可平滑迁移到 React。
- `Android / iOS 原生发现壳`：系统 DNS-SD / Bonjour 负责局域网自动发现和记住电脑，选择后复用同一套 V2 手机界面，避免维护两套遥控业务逻辑。
- `WebSocket`：处理触摸板鼠标移动、滚动、拖拽等高频指令，并通过 ping / pong 心跳保持主控通道可恢复。
- `HTTP JSON API`：处理配对、快捷键、文本输入、启动器和系统动作等低频指令。

### 电脑端与手机端通信架构

1. 电脑端启动后开放本地 HTTP 服务。
2. Host Console 展示局域网地址、二维码和配对码。
3. 手机扫码打开 H5，输入或自动带入配对码完成首次绑定。
4. 手机保存 `token` 到本地。
5. 手机通过 WebSocket 建立主控会话。
6. 高频输入走 WebSocket，其他动作走 HTTP。

### 设备发现与配对方案

- 电脑端发布 `_caatv._tcp.local`，TXT 携带稳定 receiver ID、`/remote`、健康检查入口和协议版本。
- Android 使用 `NsdManager`，iOS 使用 `NetServiceBrowser` 自动列出同一 Wi-Fi 下的电脑；记住上次设备并在下次冷启动探测后自动重连。
- 浏览器 H5 不能直接发起 mDNS 查询，仍支持二维码、局域网地址与配对码；原生 App 的 WebView 通过 `CAATVNative.openDevicePicker()` 返回设备选择器。
- 原生 App 的工程、权限、构建方式和无工具链验证见 [`mobile/README.md`](mobile/README.md)。
- 手机端会保存当前主机、历史主机和 Bonjour 发现结果；跨主机跳转时会携带历史快照到目标主机
- 配对成功后持久化到 `.caatv/state.json`
- 多个已配对手机可同时保持控制 WebSocket 和发送 HTTP 动作，新设备加入不会断开或抢占旧设备；多来源暂停 / 恢复与音量聚焦 / 撤销状态都由服务端共享，任意手机、Desktop 或 Host 接续操作都不会形成独占所有者
- 主控通道有双向保活：服务端发送协议级 ping，手机端发送应用层 `ping` 并等待 `pong`；超时会提示并自动重连

### 核心能力子视图

以下手机端条目是四项一级导航内部的子视图，不是平级底栏入口。

- 手机端：
  - 连接页
  - 遥控主页
  - 触摸板页
  - 空鼠页
  - 键盘输入页
  - 浏览器控制页
  - 媒体控制页
  - 投屏页
  - 启动器 / TV Mode 页
  - 自定义按钮 / 宏命令页
  - 系统与设置页
- 电脑端：
  - Host Console（二维码、配对状态、设备列表、最近事件）
  - Desktop Page（大屏主页、启动器、TV Mode、本机系统动作）
  - Cast Receiver（投屏接收页）

### 关键交互

- 下半屏大触控区，适合单手拇指滑动
- 左缘右滑：浏览器后退
- 右缘左滑：浏览器前进
- 顶部下滑：打开快速指令
- 底部上滑：松手显示桌面，停顿切任务
- 双指上下滑：普通场景滚动；媒体 / 投屏场景调音量
- 双指左右滑：浏览器标签切换；在媒体面板快退 / 快进，在投屏面板控制投屏进度
- 双指轻点：右键
- 三指拖动：左键按住拖动
- 双击按住：临时按住左键拖动，松手释放
- 轻点左键：短触不超过 360ms，且净位移 `< 7px`、累计轨迹 `< 11px` 才按轻点处理；达到任一位移阈值后锁定为移动意图，抬手不再补发左键。双指移动也使用独立位移门槛抑制误右键；左键 / 右键轻点有本地反馈，WebSocket 短暂未就绪时点击类动作走 HTTP 备用通道
- 手机导航：底栏只保留控制、投屏、启动、文件；键盘 / 浏览器 / 视频归入控制页，“设置 / 系统 / 自定”从顶部“更多”进入。快捷场景、睡前、投屏队列 / 收藏 / 历史和兼容诊断按需展开；固定底栏不再随主容器做位移动画，从首帧起保持稳定命中
- 遥控盘模式：D-pad + OK，OK 可按住拖动鼠标
- 空鼠模式：手机动作传感器控制指针，支持校准、暂停和点击
- 语音短指令：在设置页手动开启单句监听，可切面板、切遥控模式或执行高频播控动作
- 辅助功能：设置页可开启大字、高对比和极简六键遥控，配置只保存在当前手机
- 触感反馈：手机支持 `navigator.vibrate` 时，按钮、OK、边缘手势和动作成功可给出短震动
- 防息屏：手机浏览器支持 Screen Wake Lock 且运行在安全上下文时，可在设置页开启屏幕常亮；页面切回前台后会自动恢复
- 文本投递：键盘面板可把手机剪贴板、手动输入或本机片段发送到前台窗口，也可直接送到浏览器地址栏并回车
- 场景识别：电脑端继续返回前台场景推断；2026-07-11 信息架构收敛后不再在手机首屏单独占用建议条
- 大屏反馈：Desktop / Cast 会短暂显示最近动作结果、系统事件、媒体进度和音量状态
- 视频网站快捷：视频面板提供弹幕、网页全屏、播放器全屏、上一集、下一集等 B 站 / 视频站键盘快捷入口
- 网页投屏触控：page 模式只展示重开网页、条件成立的上一条 / 下一条、换屏和停止，并提供“打开触控板”；在没有精确页面实例桥时不展示播放、进度、音量、清晰度或倍速，也不把全局媒体键冒充投屏控制
- 自定义宏：把快捷键、媒体键、系统动作、文本步骤、启动器和 TV Mode 组合成一个按钮，每个步骤可调延时、排序和失败策略，按钮可按视频 / 浏览器 / 系统等分组筛选
- 启动器管理：手机端启动面板优先展示最近启动、TV Mode 和直接打开，可新增、编辑、删除并手动排序网页或本地命令入口，勾选 TV Mode 全屏会同步生成电视模式入口
- TV Mode：启动后手机端自动进入视频遥控面板，保留播放、快进快退、音量和全屏入口
- 多设备管理：Host Console 可重命名 / 解绑已配对手机，Host Console / Desktop 会同时标记所有在线控制设备
- 多主机切换：手机端“主机”设置展示最近与附近主机，当前主机有明确标识，其他主机可直接切换

### 局域网投屏

CAATV 的投屏是内容投屏，不是手机屏幕镜像。手机端发送“播放这个链接”的意图，桌面端在本机打开内容并进入接收页。

技术路线按“自有协议优先，兼容协议兜底”分层：

- CAATV Cast：主路径，手机提交链接、分享文件或选择收藏，电脑端自主拉取内容并播放。
- 桌面浏览器投屏助手：处理公开视频站网页、B 站分 P / 剧集、页面内媒体候选和播放器状态 / 播控；多个活跃标签会分别出现在手机、桌面和 Host，可按标签独立快进、播放、选集、章节、全屏、倍速、字幕和清晰度控制。助手把可播放媒体候选、页面级选集和播放器真实章节 cue 分开上报；只有同一标签报告至少两条真实选集链接或两个真实章节 cue 时，三端才在原当前播放卡中显示相应折叠区，并由服务端校验目标仍属于该标签最近一次上报。每条手动命令都会由目标标签回报“网页已确认 / 已降级为快捷键 / 未执行”，旧命令或其他标签的结果不会串入当前播放。每个站点还能记住默认倍速、字幕、目标显示器、自动全屏和可选的声音聚焦；声音聚焦只在唯一匹配当前网页标题的 Windows 媒体会话开始播放时把其他应用降到 15%，暂停、结束、换内容、离线或退出时恢复。它默认关闭，不会覆盖已有的手动声音焦点，用户手动改音量或从最近自动操作撤销后会立即让出当前内容。助手仅在实际改变页面设置后回执，三端可查看最近自动操作、原因和撤销入口。用户手动改倍速或字幕后，当前内容会切到共享的“本次手动”状态，不再被本站默认改回；可从任一控制端恢复默认，换到下一条内容也会自动恢复。
- DLNA / UPnP MediaRenderer：面向电视、盒子或第三方控制端的发现、设定媒体、播控、进度和队列基础兼容。
- FCast v3：开放协议主路径，FCast / Grayjay 等发送端通过 mDNS 发现 CAATV，TCP 直连投送媒体并同步播控状态。
- DIAL CAATV App：让支持 DIAL 的控制端通过 CAATV app 入口用 URL 启动或停止投屏。

这些路线都会进入 `castCompatibility.routes`，手机端投屏兼容卡、Host Console / Desktop 自检列表、三端复制兼容摘要以及 `/api/diagnostics` 诊断报告 / 现场验收清单都会带出每条路线的用途和边界。

阶段 1 是 CAATV 自有 Cast 协议：

- 手机遥控器新增“投屏”一级入口
- PWA manifest 支持 Web Share Target，Android 等支持的平台可把链接分享给 CAATV；`/remote?cast=...`、`/remote?url=...` 也会预填投屏表单；分享一个或多个本地音视频文件会通过已配对 cookie 上传到电脑暂存区，回到文件页后首个可播放媒体自动投屏，其余可播放媒体加入待播
- `/api/cast/start`：开始投屏 URL，可带 `receiverDisplayId` 在投屏前指定接收显示器；手机端未设置默认目标时会继承当前投屏所在屏
- 投屏开始、队列播放、DLNA `SetAVTransportURI`、DIAL 和 FCast Play 会优先启动 mpv；mpv 不可用时才拉起桌面端 `/cast` HTML5 接收页
- `/api/cast/control`：播放 / 暂停、上一条、快退、快进、全屏、音量、网页剧集、清晰度菜单和倍速控制，以及网页模式的 `open_external` 外部打开
- `/api/cast/control` 的 `handoff_display`：把当前投屏窗口移动到指定显示器，并在状态中记录接收显示器
- `/api/cast/stop`：停止投屏
- `/api/cast/status`：读取当前投屏状态、进度、时长、倍速和接收显示器；媒体接收页心跳超时会返回明确错误，避免手机端显示假播放
- `/api/cast/queue`、`/api/cast/queue/next`、`/api/cast/queue/play`、`/api/cast/queue/remove`、`/api/cast/queue/reorder`、`/api/cast/queue/move`、`/api/cast/queue/batch`、`/api/cast/queue/shuffle`、`/api/cast/queue/display`、`/api/cast/queue/clear`、`/api/cast/queue/undo`：Host 级待播队列，支持加入、播放下一条、播放指定项、移除、原子移动、批量管理、打乱待播、单条改接收显示器、清空和共享撤销。加入时可传 `queuePosition: "next" | "end"`；相同 URL 已存在时移动原条目而不重复，保留原 `addedBy` 添加者，队列项也可带 `receiverDisplayId`。`move` 除置顶 / 上移 / 下移外，还支持 `action: "position"` 与零基 `index` 直接定位；`batch` 接收队列项 `ids` 和 `action: "next" | "end" | "remove"`，始终保留所选内容在当前队列里的相对顺序，任一 ID 失效时整批拒绝且不产生修订；`shuffle` 在服务端当前队列锁内随机重排，至少两条才可执行，并保证顺序实际改变、内容和当前播放不变。响应带单调 `revision`、真实磁盘状态 `persisted` 和 `lastChange`；一批操作或一次打乱都只产生一个共享修订与撤销快照，撤销必须提交全局最新且仍可逆的修订号。Remote / Desktop / Host 会用修订号识别外部更新；已打开的单条或批量管理弹层会按最新队列同步位置、选区和焦点，已删除内容不会继续执行旧动作，新加入内容默认不选中。队列顺序、来源、添加者、续播点、音频与目标屏会在每次共享变更后自动写入 Host 状态；桌面服务重启或升级后恢复，重启前的撤销快照不会恢复，已删除的本地媒体会在恢复时自动剔除。Bilibili 临时取流凭据只留在运行内存，不写入磁盘
- 最近投屏：成功投屏、加入待播或播放队列项后会写入 Host 级最近投屏，手机与 Desktop 可立即重投，也可选择“接着播放 / 加到队尾”，并继续支持单条改接收显示器、移除或清空历史
- 投屏收藏：手机端可收藏当前链接、链接解析候选、桌面浏览器候选或最近投屏内容，Host 持久保存后可立即投屏，也可选择“接着播放 / 加到队尾”，并在使用已收藏链接后更新上次使用时间
- `/api/cast/probe`：解析投屏链接，识别直连媒体、HTML 标题、页面元数据、video/source、预加载媒体链接、媒体后缀链接、JSON-LD、页面脚本里的候选媒体源、Bilibili 分 P / 剧集、YouTube 播放列表，以及常见视频站页面里的可见剧集链接候选
- `/api/cast/browser-source`：桌面浏览器脚本 / 扩展可上报当前网页、video / audio 候选源、独立页面选集、脚本媒体候选和播放器状态，也可轮询手机端下发的投屏播控命令；选集动作只接受目标标签最近上报列表中的精确 URL
- `/assets/cast-helper.js`：浏览器投屏助手脚本，提取当前页面的媒体候选、JSON-LD 媒体、预加载媒体、内联脚本媒体 URL、performance 媒体资源，以及独立的 Bilibili 分 P / 剧集、YouTube 播放列表和常见视频站可见剧集链接，并连同播放器状态上报到 `/api/cast/browser-source`；切换时匹配页面中现存的真实链接并点击，不用任意地址强制导航。每次周期上报前都会重建当前候选与选集快照，首次上报失败后仍会持续重试，并在首选上报 / 命令轮询端点不可达时切换到备用 Host 地址，避免 SPA 页面或同 URL 动态换集后残留旧数据，也避免 Host 刚启动或网络地址不通时一次失败就停住
- `/api/files/media`：把上传到电脑暂存区的音视频作为 inline 媒体源提供给投屏接收页，支持 HEAD 与 HTTP Range，便于播放器预探测、拖动进度和分段读取
- `/cast`：桌面端投屏接收页
- `/cast` 接收页空闲时会上报 presence；媒体接收时会定时上报播放状态、进度和心跳；页面关闭时用 beacon 上报停止
- 手机端待播队列：刷新后读取 Host 队列，多个控制端看到同一批待播链接；每条待播可在排队后改投到自动 / 指定 E 屏；没有本机默认目标时，新加入的待播会继承当前投屏所在屏；接收页上报 `ended` 后会自动播放队首下一条。Remote、Desktop、Host 都会显示“重启后保留”，只有真实保存失败时才降级为“暂未保存”，不会静默承诺已经落盘
- Host Console 的“投屏助手”会生成 `CAATV 投屏` 书签按钮、复制加载脚本，并展示 20 秒内仍在线的全部浏览器来源及各自播放设置；展开来源后可设置该站点的默认倍速、字幕、播放屏幕和自动全屏。桌面本机打开时优先走 `127.0.0.1` 加载 `/assets/cast-helper.js`，减少 HTTPS 视频站拦截局域网 HTTP 脚本 / 上报的概率；从局域网远端打开时优先使用当前 Host 地址，避免复制出的 `127.0.0.1` 指向错误设备；加载器会保留其它 Host 地址作为备用，主地址脚本加载失败时自动尝试下一项，脚本加载成功后仍会把备用上报端点交给助手内部继续兜底

阶段 1.5 是 Macast / FCast 路线：

- mpv 通过 JSON IPC 回传进度、时长、暂停和倍速，并接收精确 seek、音量、倍速、全屏和停止命令；`CAATV_MPV_PATH` 可覆盖自动发现路径
- Windows 默认查找 PATH、程序目录、Program Files、Scoop 和 WinGet `mpv-player.mpv-CI.MSVC` 安装目录
- FCast v3 按官方帧格式实现（4 字节小端长度、1 字节 opcode、UTF-8 JSON），连接交换 Version / Initial，接收 Play / Pause / Resume / Stop / Seek / SetVolume / SetSpeed / Ping，并广播 PlayUpdate / PlaybackUpdate / VolumeUpdate / PlaybackError
- Windows 安装器为 TCP `46899` 与现有 TCP `4545`、UDP `1900` / `5353` 一起创建仅限 `LocalSubnet` 的入站规则

阶段 2 是 DLNA / UPnP MediaRenderer 基础兼容：

- SSDP 响应 `M-SEARCH`
- SSDP 对 `ssdp:all` 搜索会展开返回 rootdevice、uuid、MediaRenderer、AVTransport、RenderingControl、ConnectionManager、Microsoft MediaReceiverRegistrar 和 DIAL 的具体响应
- SSDP 主动发送并定时重发 `ssdp:alive`，公告 MediaRenderer、AVTransport、RenderingControl、ConnectionManager、Microsoft MediaReceiverRegistrar 和 DIAL；DLNA 包会带 `X_DLNADOC: DMR-1.50`，缓存期为 `max-age=1800`
- `/dlna/description.xml` 的设备类型、SSDP alive 和 `ssdp:all` 公告使用 `MediaRenderer:2`，同时仍对 `MediaRenderer:1` 定向搜索返回匹配 v1 `ST` / `USN`，兼容旧控制端并避免 v2 控制端拉描述后看到 v1 设备类型而过滤
- 针对部分控制端发送的 `MediaRenderer:2` / `AVTransport:2` 搜索，SSDP 单播响应会保留匹配请求版本的 `ST` / `USN`，避免严格控制端因为响应目标被降成 `:1` 而过滤设备
- AVTransport、RenderingControl 和 ConnectionManager 会同时在设备描述和 SSDP 中暴露 v1 / v2 服务类型；控制端使用 v2 `SOAPAction` 时，SOAP 响应会保留 v2 命名空间，旧 v1 控制端仍按 v1 命名空间返回
- DIAL 与 DLNA MediaRenderer 使用独立、确定性的 RFC4122 v5 UUID：DLNA rootdevice / renderer 响应只指向 `/dlna/description.xml`，DIAL 响应只指向 `/dial/description.xml`，避免 `ssdp:all` 场景下控制端按同一 UUID 合并不同 `LOCATION` 后误保留 DIAL 描述，也避免严格控制端因 UUID version / variant 位不标准而过滤设备
- `/api/cast/compatibility/announce`：手动重发 SSDP alive 发现公告，HTTP 请求最多短暂等待后转入后台发送，避免 Windows UDP 写包卡顿拖挂诊断入口；`castCompatibility` 会记录最近公告时间、发起端和公告目标数
- App 正常退出时发送 SSDP `ssdp:byebye` 和 Bonjour / mDNS TTL=0 goodbye，并停止 DLNA / Bonjour 后台发现循环，减少控制端与附近主机列表残留
- 设备描述额外暴露 `urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1`，并对 `IsAuthorized` / `IsValidated` / `RegisterDevice` 给出最小响应，兼容 Windows “投放到设备”和部分严格控制端的预检流程
- 设备描述提供 `iconList`、`/dlna/icon.png` 和 `/dlna/icon-120.png`，控制端在设备列表阶段拉取图标时会得到可缓存的 PNG，而不是因为图标缺失、尺寸过少或 404 降低展示 / 预检兼容性
- 设备描述使用按请求 Host 生成的 `URLBase`，服务、事件、图标和 presentation 路径保持 `/dlna/...` / `/cast` 相对引用，兼顾 100.x / 192.x 场景和传统 DLNA 解析器
- `/dlna/description.xml` 设备描述
- AVTransport `SetAVTransportURI` 会映射到 CAATV Cast
- AVTransport / RenderingControl / ConnectionManager 的 SCPD 会声明常用动作 `argumentList` 和相关 stateVariable，减少控制端预校验失败
- ConnectionManager `GetProtocolInfo` 声明 http-get 音视频、HLS 与 DASH Sink 能力，供控制端投屏前探测
- Play / Pause / Stop / Seek / GetTransportInfo / GetPositionInfo 有基础响应；Seek 支持 `REL_TIME` / `ABS_TIME`，也兼容部分控制端常见的 `X_DLNA_SeekTime` 与 `npt=` 目标格式
- GetMediaInfo / GetPositionInfo 会返回基础 DIDL-Lite 元数据，`res protocolInfo` 会按 mp4 / HLS / DASH / 音频类型尽量给出具体 MIME；GetTransportSettings / GetDeviceCapabilities / GetCurrentTransportActions 会返回播放模式、NETWORK 播放能力和可用动作，便于常见 DLNA 控制端继续完成状态查询
- SetPlayMode 接受 NORMAL 播放模式
- SetNextAVTransportURI 会映射到 Host 投屏待播队列；Next 播放队首待播项，Previous 优先回到当前连续投屏会话的上一条，无已播历史时回到当前媒体开头
- AVTransport / RenderingControl `eventSubURL` 支持基础 GENA `SUBSCRIBE`、续订和 `UNSUBSCRIBE`，订阅时会发送 `LastChange` 初始事件，并在投屏状态、接收页播放状态、自然结束或音量 / 静音控制变化时通知订阅方；媒体自然结束且无待播队列时，DLNA 状态会变为 STOPPED
- RenderingControl 提供 ListPresets / SelectPreset 的基础响应；音量 / 静音查询为有状态响应，SetVolume / SetMute 会最佳努力映射到系统媒体键并通过 LastChange 通知控制端
- DIAL 发现会响应 `urn:dial-multiscreen-org:service:dial:1`，并通过 `/dial/apps/CAATV` 暴露 CAATV 自己的 app 状态、URL 启动和停止投屏；这不是 YouTube / Netflix 等第三方专有 app 的完整兼容
- `/api/bootstrap` 与 `/api/host` 会返回 `castCompatibility`，手机端投屏页和 Host Console 真机自检会显示 SSDP 可用性、最近一次 M-SEARCH、最近一次手动公告、DLNA / DIAL 描述入口、DIAL app URL 和事件订阅数；最近 SSDP / HTTP 记录会标出本机诊断流量和外部控制端流量，并拆分 DLNA、DIAL 和其他未匹配 SSDP 外部搜索 / HTTP 计数，SSDP 记录还包含 `ST` / `MAN` / `MX` / `User-Agent`，避免排障时把 DIAL 控制端、路由器网关探测或脚本探针误判成 DLNA 电视请求；手机端和 Host Console 都可复制兼容摘要，并在电视端搜不到时重发发现公告，便于定位控制端是否发起发现、组播发现、系统权限或控制端预检问题

DLNA 搜不到时优先看分项计数：`DLNA 定向/ssdp:all/HTTP 外部 0/0/0` 表示现场还没有真实 DLNA MediaRenderer 定向搜索、泛搜索或描述拉取；如果只有 `ssdp:all` 但 HTTP 仍为 0，说明 CAATV 已向泛搜索响应了 DLNA targets，但控制端仍未进入 `/dlna/description.xml` / SOAP 阶段。如果同时看到 `DIAL 搜索` 或 `User-Agent=Lark/...`，只能证明 DIAL 路线可见，不能证明 DLNA 电视投屏路线已经可见。`其他 SSDP 外部` 通常是 `InternetGatewayDevice` 等路由器 / 网关探测，也不算 DLNA 证据。`scripts\dlna-diagnose.ps1` 会把服务端本机 MediaRenderer 探针响应、外部 DLNA 搜索、外部 DIAL 搜索、其他 SSDP 搜索和外部 HTTP 拉取分开列出。

如果 Windows 防火墙规则不明确，可在管理员 PowerShell 运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-firewall.ps1 -BaseUrl http://127.0.0.1:4545`。脚本会定位当前监听 `4545` 的 CAATV sidecar，并创建显式 TCP `4545`、SSDP UDP `1900` 入站和 SSDP UDP `1900` 出站 Allow 规则；普通权限运行时只会打印需要提升执行的命令，不会修改系统防火墙。

从 `0.1.0` 当前安装包开始，Windows NSIS 会在安装时一次性请求管理员权限，并自动维护仅允许 `LocalSubnet` 的 TCP 4545、UDP 1900 和 UDP 5353 端口规则，以及绑定当前用户稳定 sidecar 路径的对应程序规则；卸载时删除这些规则。桌面壳释放的 sidecar 固定为 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar\caatv-server.exe`，更新不再改变可执行文件路径。开发模式或旧安装仍可使用上面的 helper 补规则。

要排除“本机服务正常但电视同侧网络收不到”的情况，可把 `scripts\dlna-controlpoint-probe.ps1` 放到另一台同局域网 Windows 机器上运行：`powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-controlpoint-probe.ps1 -BaseUrl http://192.168.1.3:4545 -Seconds 6`。它会像 DLNA 控制端一样发送 MediaRenderer v1/v2、AVTransport v2、Microsoft registrar 和 `ssdp:all` M-SEARCH，并继续拉取 DLNA 描述、ConnectionManager 和 Microsoft registrar SOAP；如果这台机器能看到 CAATV，而电视仍搜不到，优先排查电视端应用过滤、路由器 AP 隔离 / IGMP snooping 或电视所在 VLAN。

现场等待电视刷新列表时，优先在 CAATV 主机上运行单命令现场测试：`powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-field-test.ps1 -BaseUrl http://127.0.0.1:4545 -LocalAddress 192.168.1.3 -Seconds 120`，然后刷新电视 / 控制端投屏列表。它会同时运行原始 SSDP 抓包和 CAATV 服务端 watch，最后按 raw UDP、服务端记录、服务端 SSDP 响应写回、外部 HTTP 四段链路给出 `Likely gap`。如果结果是 DIAL-only，说明组播并非完全阻断，但当前电视 / App 入口没有发送 DLNA MediaRenderer 或 `ssdp:all` 搜索，需要换到 DLNA / UPnP renderer 投屏入口或启用电视 DLNA renderer。只想观察服务端记录时，可运行 `scripts\dlna-watch.ps1 -BaseUrl http://127.0.0.1:4545 -Seconds 120`；这个脚本默认忽略启动前的历史记录，只打印观察窗口内新出现的外部 DLNA 定向 / `ssdp:all` / DIAL / OTHER 搜索和 HTTP 拉取。

如果需要进一步区分“电视完全没发到主机”和“包到了但 CAATV 没记录 / 控制端没拉 HTTP”，可运行原始 SSDP 抓包：`powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dlna-sniff.ps1 -BaseUrl http://127.0.0.1:4545 -LocalAddress 192.168.1.3 -Seconds 120`。刷新电视投屏列表时，如果 `Raw M-SEARCH` 仍为 0，优先排查 AP 隔离、IGMP snooping、VLAN 或电视端没有启用 DLNA；如果 raw 有外部 DLNA / `ssdp:all` 但 `Server records` 为 0，优先排查 Windows 防火墙 / UDP 1900 socket；如果 `Server response writes` 有响应且错误为 0 但仍没有外部 HTTP，说明 CAATV 已尝试把 SSDP 200 OK 写回控制端，后续更可能是控制端没有收到响应或收到后过滤了 CAATV。服务端记录会保存实际响应里的完整 `LOCATION`，`ssdp:all` 会列出 DLNA `/dlna/description.xml` 与 DIAL `/dial/description.xml` 两个描述入口。

`scripts\dlna-diagnose.ps1` 默认不再运行 Windows 同机 M-SEARCH 探针，因为这个探针在部分 Windows 网络栈状态下会扰动本机 UDP/HTTP。要做同机主动搜索验证，优先使用 `scripts\dlna-field-test.ps1`；只有明确需要旧探针时再给 `dlna-diagnose.ps1` 传 `-RunMSearchProbe`。
- 手机端投屏面板支持粘贴剪贴板链接和解析链接，解析后会尽量补标题、识别媒体 / 网页模式，并在页面元数据包含媒体源时改投直连媒体
- 网页投屏不会强依赖 iframe，接收页会让桌面端用默认浏览器打开目标网页；这让 B 站 / YouTube 等常见禁止嵌入页面仍能进入大屏浏览器
- 桌面浏览器脚本可把当前页面、可播放媒体候选和播放器状态 POST 到 `/api/cast/browser-source`，手机端会出现“桌面浏览器”候选卡片，用于查看播放状态、倍速、投当前页、投媒体源或加入待播；当该网页正在作为 page 模式投屏时，手机端播放 / 暂停、进度、音量、倍速、清晰度菜单和全屏命令会优先通过助手控制页面里的 video / audio，未找到媒体元素或播放 / 全屏被页面拒绝时会避开输入框并降级为页面级播放器快捷键，再降级到系统媒体键
- 浏览器助手会为每个标签页生成独立 `pageId`，回报音量、倍速、字幕与清晰度能力；即使页面没有通过 CAATV 发起投屏，Remote、Desktop 和 Host Console 也能精确控制该标签页的音量、倍速、页面静音、字幕和清晰度菜单。命令带目标页标识，多个已连接标签不会同时响应；独立的“应用音量”则通过 Windows Core Audio 控制 Chrome 或播放器进程，两层能力在界面中明确区分。

限制：受登录态、会员、DRM、App 私有播放地址和站点跨域策略影响的内容不作为当前稳定承诺。优先支持桌面端可直接访问的公开视频链接、网页入口和本地服务媒体地址。

### 自动化交互与播放器验收

```bash
npm run build:css
npm run test:cast-player
npm run test:tauri-shell
CAATV_BASE_URL=http://127.0.0.1:4545 npm run test:mobile-ui
go test ./...
```

`test:mobile-ui` 使用 Playwright 控制本机 Chrome / Edge / Chromium，当前 29 项覆盖 345×734、390×844 横向溢出、触控板拖动误点、1→2→1 多指变化、从 OK 起手的页面滚动零远端动作、方向键与动作按钮滚动 / 多指 / 切页停止连发、临时按键释放、高风险确认越界 / 丢失捕获 / 窗口失焦 / 键盘换焦取消、清理失败后的 Stop 重试、后台返回后的投屏刷新与离线语义、粗指针边缘标签、键盘焦点、原子 live status、文件页渐进披露、网页 `pending` / `preparing` 操作门禁、旧宏守卫及未处理运行时异常；如未自动找到浏览器，可用 `CAATV_CHROME_PATH` 指定可执行文件。`test:cast-player` 覆盖 MP4 / HLS / DASH 实际引擎上报、引擎切换、销毁、有限错误恢复、播放证据按 cast ID / 接收器 / 呈现代次原子替换或清空、有声播放卡顿的单次静音续播守卫，以及所有有限媒体在“播放中”超过 35 秒时间轴不推进时的持久错误与自动恢复入口；`test:tauri-shell` 覆盖桌面壳对 iframe 来源、origin、会话 ID、呈现代次、探针和 Stop 迟到结果的握手约束，以及已呈现 Tauri 窗口的持续复核和显式失败回报。真实 Windows 窗口、声音与目标屏仍需执行下一节的真机验收。

新增移动端用例还会验证停顿后再滚动仍不误发方向键、普通连发按钮只接受一个 pointer、同构状态刷新不会打断按住连发而真实按钮替换会清理旧计时器、高风险确认在后台化 / pagehide / 导航切换 / 次级触点 / 非主指针 / 非左键 / capture 丢失时取消，以及全屏搜索层的模态语义、焦点循环、关闭后焦点恢复和 44px 触控目标。主控轮询会直接计算最终“等待 / 已配对 / 被谁占用”文本并只写入一次，避免 live region 先播报旧文案再被覆盖。

### Windows 投屏真机验收

在真实 Windows 桌面启动 CAATV 后，可从仓库根目录一键执行媒体 / 网页投屏闭环验收：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\cast-windows-acceptance.ps1
```

脚本会读取 `/api/bootstrap` 的真实 E 屏坐标，默认从主屏开始并优先把换屏目标选为负坐标副屏；随后分别执行媒体 `start -> handoff -> stop` 和网页 `start -> handoff -> stop`。除检查 `/api/cast/status` 外，它还会尝试启用 per-monitor DPI-aware Win32 坐标，并用顶层窗口矩形核对 Tauri、`caatv-cast-receiver` 和 `caatv-cast-page` 专用 profile 的实际屏幕位置、可见性、前台 HWND / PID 与全屏覆盖率，记录实际使用的 Chrome / Edge / Brave / Chromium 进程，并在 Stop 后等待并核对网页与媒体接收器 profile 均已清空。每次窗口证据采集前后都会重新读取状态，只有状态仍为 active 且投屏 ID 与本次 start 返回 ID 完全相同才允许通过；handoff 和 Stop 同样执行会话前置与结束校验，检测到会话替换时只做安全收口，不会把被替换会话的窗口或停止结果记为通过。脚本还会验证“无匹配会话播控”和“错误配对码”均被 HTTP 4xx 拒绝。浏览器进程必须同时匹配完整 `--user-data-dir` 参数边界、已安装浏览器完整路径、PID 与创建 FILETIME；CIM 查询失败或身份缺失会让依赖项失败，不会把“无法查询”误判成“没有残留”。清理前会在同一进程对象 / handle 上再次核对创建时间和路径，不会拿旧 PID 快照直接强杀。无法启用 DPI 上下文会明确记为 WARN 并返回退出码 `2`，不会伪装成完整通过。完整 JSON 报告以兼容 Windows PowerShell 5.1 的无 BOM UTF-8 写到 `%TEMP%\caatv-cast-acceptance-<时间>.json`，并记录接收器、格式、浏览器、provenance 与严格 / 跳过开关，便于核验报告来源。

在上述 start / handoff / stop 边界之间，脚本会先从新鲜接收端心跳确认媒体是有限 VOD、总时长至少 60 秒且剩余至少 45 秒，再执行精确 pause、暂停进度稳定、seek 到目标附近与 resume 后继续推进；未知时长、直播、过短或临近结束会提前失败并跳过人工确认 / handoff，避免短样片制造歧义结果。start 和 handoff 必须保持同一 cast、目标屏、无错误 / 清理锁并到达 `presented`；Tauri 换屏还要求 `presentationSeq` 递增。同一接收 profile 只允许一个可见大窗口，旧屏或离屏残留大窗会判失败；网页专用窗口还必须取得真实 Windows 前台 HWND，不能只靠矩形看似在目标屏。网页呈现或显式 `rebind_page` 时，后端只在同一 PID 恰好一个可见顶层窗口时持久绑定 HWND、进程创建时间与 profile；后续每次鼠标、滚轮、键盘或文本注入都只复核并聚焦这一个 HWND，不会改选同 PID 的新窗口。鼠标移动按目标 HWND 客户区夹紧，点击、按下和滚轮注入要求 `WindowFromPoint` 命中的根窗口精确等于该 HWND，并再次核对 PID、创建时间和前台窗口；同 PID 新开的其它顶层窗口不会取代原绑定，原 HWND 消失、PID 复用、光标落在其它应用或焦点被抢走时拒绝本次输入。只有显式 `rebind_page` 才能换绑，且重新绑定时存在多个可见顶层窗口会因歧义失败；抬起操作仍保留防卡键的安全释放。网页人工项会要求手机触控板确实能点击、滚动和输入。

媒体报告会严格记录并可按参数约束 `receiverKind`、MP4 / HLS / DASH 内容类型、接收页实际使用的 `native` / `hls` / `dash` 引擎、静音状态与 0..1 音量。声音人工确认期间不得在电脑上本地点击或调音；需要恢复 / 调节声音时只能从手机端操作。JSON 报告同时记录 Windows 产品名、产品版本、VersionString、Edition、DisplayVersion、build 与 UBR，验收脚本 SHA-256、Host 身份，以及浏览器、桌面壳、sidecar 和可选 NSIS 安装包的可执行路径、版本与 SHA-256。严格 provenance 要求 `BaseUrl` 为 loopback，监听地址为对应 loopback 或通配绑定，并用前后双快照证明唯一监听 PID、sidecar、桌面壳父进程的 PID、创建 FILETIME、路径与父子关系均稳定，远端 URL 或本机同端口不能拼接成通过证据。`-RequireNsisInstall` 要求查询集合精确且唯一包含 HKCU、HKLM 64 位、HKLM 32 位三个预期卸载视图，系统只有一条 `CAATV Desktop` 注册，运行桌面壳位于其 `InstallLocation`，真实 NSIS 卸载程序必须精确命名为 `uninstall.exe` 且规范化后仍在该目录内。Go sidecar 没有 Windows 文件版本资源时使用 SHA-256 前缀作为内容版本 ID。

画面是否真的播放、声音是否可用、网页是否为真实内容而不是提示壳，不能只靠 API 或窗口矩形可靠判断；交互模式会逐项要求操作者输入 `Y / N / S`。退出码 `0` 表示自动检查和人工确认均通过，`1` 表示存在失败，`2` 表示没有已知失败但仍有告警、人工确认或硬件场景未覆盖。无人值守采集可加 `-NonInteractive`，但因此得到的只能是自动检查报告，不能作为完整真机通过结论。

默认媒体使用公开的 Big Buck Bunny 长 MP4；无法访问外网时必须明确传入电脑可访问、总时长和剩余时长满足门槛的直连 HTTP(S) 媒体。`-ExpectedMediaReceiver tauri|browser` 与 `-ExpectedMediaType mp4|hls|dash` 可阻止“网页由指定浏览器打开、媒体却由另一接收器播放”或格式 / 引擎不符的报告假通过。验证桌面壳后台恢复时，兼容检查可先把 Tauri 隐藏或最小化至少两分钟并加 `-RequireTauriHidden`；最终 Tauri 矩阵必须从托盘隐藏并使用 `-RequireTauriTrayHidden`，它会拒绝仍可见或仅最小化的窗口，并自动包含前者的同会话 `receiverKind=tauri` 约束，浏览器接管不能通过。脚本无法从 Windows API 准确推断窗口已经隐藏了多久，因此仍会要求人工确认。只运行 `-SkipPage -RequireTauriTrayHidden` 的 Tauri 媒体路径不要求安装 Chromium；网页验收或浏览器媒体接管仍需要受支持浏览器。`-RequireNegativeCoordinates` 只有在同一会话的状态边界与实际窗口都成功覆盖负坐标屏后才通过；连接或预选负坐标屏只会记录为候选，不作为实际覆盖证据。`-RequireProvenance` 会把缺失或歧义的桌面壳 / sidecar 运行链路判为失败；`-InstallerPath` 记录安装包哈希，`-RequireNsisInstall` 还要求系统只有一条 `CAATV Desktop` 卸载注册、运行中的桌面壳位于其 `InstallLocation` 内且真实卸载程序存在。显示器选择支持 `E2`、`display-2`、数字序号、设备名或备注，例如：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\cast-windows-acceptance.ps1 `
  -MediaUrl "http://192.168.1.8/sample.mp4" `
  -StartDisplay E1 -HandoffDisplay E2 `
  -ExpectedMediaReceiver tauri -ExpectedMediaType mp4 `
  -RequireTauriTrayHidden -RequireNegativeCoordinates -RequireProvenance `
  -InstallerPath ".\dist\CAATV Desktop_0.1.0_x64-setup.exe" -RequireNsisInstall
```

Windows 自适应流仍需分别运行并保留独立报告，不能用 MP4 结果代替。可使用电脑可访问的 HLS / DASH 地址；以下公开流仅作联网环境示例：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\cast-windows-acceptance.ps1 -SkipPage `
  -MediaUrl "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8" `
  -ExpectedMediaReceiver tauri -ExpectedMediaType hls
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\cast-windows-acceptance.ps1 -SkipPage `
  -MediaUrl "https://dash.akamaized.net/envivio/EnvivioDash3/manifest.mpd" `
  -ExpectedMediaReceiver tauri -ExpectedMediaType dash
```

以上是流媒体连通性示例；要计入最终矩阵，还需像 MP4 严格命令一样补齐 `-StartDisplay` / `-HandoffDisplay`、`-RequireTauriTrayHidden` 或明确 browser、`-RequireNegativeCoordinates`、`-RequireProvenance`、`-InstallerPath`、`-RequireNsisInstall` 与独立 `-ReportPath`。

Chrome / Edge 媒体与网页矩阵必须显式使用本机浏览器 fallback。它只接受 loopback `BaseUrl`、`-ExpectedMediaReceiver browser` 和明确的 `-ExpectedBrowser chrome|msedge`。媒体阶段通过本机 `/api/cast/acceptance/receiver` 获取带不可猜测 token 与过期时间的临时 browser receiver 租约；桌面壳和 sidecar 全程继续运行响应，只在租约期阻止 Tauri 心跳抢占当前验收代次，不再暂停、恢复或结束桌面壳。媒体停止后脚本会释放同一个 token，并把获取、代次绑定和释放证据写入报告。网页阶段则清理后端先选中的 `caatv-cast-page` profile，用同一 `ExpectedBrowser` 重开真实页面，再调用显式 `rebind_page`；该动作即使目标仍是同一显示器也会强制重新呈现，并返回与当前 cast / `presentationSeq` 绑定的 profile、浏览器路径、PID、创建 FILETIME、前台 HWND、窗口矩形与显示器矩形。脚本会把这份 `pageInputBinding` 与现场前台窗口逐字段交叉核对。

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\cast-windows-acceptance.ps1 -SkipPage `
  -MediaUrl "http://192.168.1.8/sample.mp4" `
  -StartDisplay E1 -HandoffDisplay E2 `
  -ExpectedMediaReceiver browser -ExpectedMediaType mp4 -ExpectedBrowser chrome `
  -UseLocalBrowserReceiverFallback -RequireNegativeCoordinates -RequireProvenance `
  -InstallerPath ".\dist\CAATV Desktop_0.1.0_x64-setup.exe" -RequireNsisInstall `
  -ReportPath ".\reports\chrome-mp4.json"
```

Edge 单元把 `chrome` 改为 `msedge`，HLS / DASH 单元同时替换媒体 URL 与 `-ExpectedMediaType`。最终 Chrome 与 Edge 网页路径各至少有一份报告不能加 `-SkipPage`，并继续保留 `-UseLocalBrowserReceiverFallback`，否则聚合器会拒绝该网页单元。单屏机器无法证明 handoff，未连接负坐标屏也无法证明负坐标路径；脚本会明确记为未完成，不会把它们伪装成通过。

最终矩阵还要求一次“投屏过程中从托盘退出桌面壳”的独立报告。先从手机启动一条已经真实 `presented` 的媒体或网页投屏，再运行下列命令；脚本会提示操作者从托盘选择退出，随后核对桌面壳、sidecar、媒体 / 网页专用 profile 和本地 API 均已退出：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\cast-windows-acceptance.ps1 `
  -ExitCleanupOnly -RequireProvenance -RequireNsisInstall `
  -InstallerPath ".\dist\CAATV Desktop_0.1.0_x64-setup.exe" `
  -ReportPath ".\reports\exit-cleanup.json"
```

收集报告后使用严格聚合器核对完整矩阵：

```powershell
npm run verify:cast-windows-matrix -- `
  --max-age-hours 168 `
  --json-output .\reports\matrix-summary.json `
  .\reports
```

聚合器要求同一 Windows 电脑、Host、验收脚本、完整 Windows 产品 / 版本 / build 身份、桌面壳、sidecar 和 NSIS 哈希；`provenance.runtime-link` 与 `provenance.nsis-install` 既要有唯一 PASS 结果，也要与顶层完整契约逐字段一致。每个 Chrome / Edge 单元还必须恰有一条完整且与预期路径 / 版本一致的浏览器二进制证据，并让顶层 `browserReceiverFallback`、PASS 结果详情、receiver 租约或 `pageInputBinding` 互相一致。聚合器逐格核对 Tauri / Chrome / Edge × MP4 / HLS / DASH 的呈现、实际引擎、声音遥测、精确播控、人工画面 / 声音、换屏与 Stop 清理，其中 Tauri 单元必须使用严格托盘隐藏开关，Chrome / Edge 媒体和网页单元必须使用显式本机 fallback；同时核对 Tauri 上下文、Chrome、Edge 三条网页路径、负坐标屏、两项负例及独立退出清理。这里的“Tauri 网页上下文”是同一严格报告先证明 Tauri 媒体接收，再证明外部 Chromium 网页窗口，不代表网页由 Tauri iframe 接收。聚合器只采用每个单元最新且唯一的报告；缺格、过期、非交互、远端 BaseUrl、runtime 双快照变化、浏览器 / fallback 证据缺失或篡改、NSIS 视图重复、安装目录外卸载器、身份冲突、并列最新，或任何非白名单 `WARN` / `MANUAL` / `SKIP` / `FAIL` 都会返回非零退出码，旧失败不会覆盖更新后的成功重试。`npm run test:cast-windows-matrix` 可先运行聚合器自测。

专用 Chromium profile 的进程识别不会直接在原始命令行上搜索文本：生产路径按 Windows `CommandLineToArgvW` 规则拆分 argv，验收脚本在 Windows 上用原生解析结果交叉校验托管解析器，矩阵聚合器使用同语义解析。CAATV 只扫描独立 `--` 终止符之前的参数，并且只在恰好出现一个大小写精确的 `--user-data-dir=<profile>` 时授权呈现、输入绑定与清理；profile 路径值按 Windows 规则忽略大小写。分离值、裸 switch、重复 switch、大小写错误的 switch，以及 URL、标题或其它带引号参数里的伪 flag 一律 fail-closed。

最小浏览器助手加载示例，适合先做书签脚本或扩展原型：

```js
window.CAATVCastHelperEndpoint = "http://127.0.0.1:4545/api/cast/browser-source";
const script = document.createElement("script");
script.src = "http://127.0.0.1:4545/assets/cast-helper.js";
document.documentElement.appendChild(script);
```

## 运行

本地 demo 最推荐：

```bash
pnpm dev
```

等脚本输出 `health check passed` 后打开：

- 手机端遥控器：`http://127.0.0.1:4545/remote`
- Android App 安装包：`http://127.0.0.1:4545/downloads/caatv-android.apk`（同一局域网手机访问时把 `127.0.0.1` 换成电脑 IP）
- 兼容入口：`http://127.0.0.1:4545/`
- 桌面 Host Console：`http://127.0.0.1:4545/host`
- 桌面大屏页：`http://127.0.0.1:4545/desktop`
- 投屏接收页：`http://127.0.0.1:4545/cast`

如需让同一局域网手机访问，使用 `--lan`：

```bash
pnpm dev -- --lan
```

未配对的 Web 页会在连接卡片中显示“下载安装包”；已配对后可从“更多 → 连接与偏好 → Android App”重新下载。该入口只在普通 Web 中显示，Android / iOS 原生壳内会自动隐藏。当前提供的是已验证签名的 Android 0.2.1 Debug 测试包，安装时 Android 可能要求授权当前浏览器“安装未知应用”。

### 统一脚本入口

用户可见脚本只保留两份：

- Windows：`scripts\caatv.ps1`
- macOS / Linux：`scripts/caatv.sh`

两份脚本都支持同一组模式：`dev`、`build`、`package-start`、`status`、`logs`、`stop`、`tauri-dev`、`tauri-build`。

Windows：

```powershell
.\scripts\caatv.ps1 dev
.\scripts\caatv.ps1 build
.\scripts\caatv.ps1 package-start
.\scripts\caatv.ps1 status
.\scripts\caatv.ps1 logs
.\scripts\caatv.ps1 stop
```

macOS / Linux：

```bash
./scripts/caatv.sh dev
./scripts/caatv.sh build
./scripts/caatv.sh package-start
./scripts/caatv.sh status
./scripts/caatv.sh logs
./scripts/caatv.sh stop
```

常用选项：

- `--local` / `-Local`：只监听 `127.0.0.1:4545`
- `--lan` / `-Lan`：监听 `:4545`，方便手机同局域网访问
- `--addr` / `-Addr`：自定义监听地址
- `--open` / `-Open`：健康检查通过后打开 Host Console
- `--follow` / `-Follow`：启动后继续跟随日志
- `--foreground` / `-Foreground`：前台运行，适合调试

脚本启动过程中会输出阶段日志、PID、日志文件位置和 `/api/host` 健康检查进度。若启动失败，会直接打印最近的 stdout / stderr 日志，避免 Windows 端看起来“卡住但不知道发生了什么”。

Go 服务也会追加写入 `<data-dir>/logs/caatv.log`。这个日志包含服务启动信息、HTTP panic 堆栈、WebSocket 断开原因和控制设备连接事件；监听端口占用等启动致命错误会同步写入 stderr，Windows 脚本的 stderr 日志仍会保留底层 panic 输出。
Host Console 在本机打开时可以查看最近运行日志；日志接口只允许本机访问。
Host Console 和 Desktop 大屏页的“真机自检”会集中检查服务 API、执行层、显示器枚举、DDC/CI、运行日志、投屏入口、WOL 网卡和 Bonjour 状态，适合 Windows 现场联调时快速判断 E 屏和网络能力是否真正可用。`/api/diagnostics` 会同时生成结构化诊断报告 `report` 和 Windows 现场验收清单 `validationChecklist`，Host Console 与 Desktop 可一键触发 DDC/CI 探测并复制完整报告，也可复制同一份验收清单，把桌面壳、托盘、自启、Host 配置备份预检导入、复制 E 屏映射、E 屏核对条、快捷入口固定、DDC/CI、投屏、DLNA / DIAL 和 WOL 逐项核对；手机端投屏兼容卡也可复制报告和同一份验收清单。本机日志内容只在本机访问时包含，配对手机只看到日志受限说明。

### Dev 与打包产物

`dev` 模式会构建本地开发二进制、使用文件系统里的 `ui/static` 资源，并启动 Tailwind watch。修改 HTML / JS / CSS 后刷新浏览器即可看到变化。

`build` 会生成内嵌静态资源的 Go 常驻服务产物：

- Windows 默认产物：`dist\caatv-windows-amd64\caatv.exe` 和 `dist\caatv-windows-amd64.zip`
- macOS / Linux 默认产物：`dist/caatv-<goos>-<goarch>/caatv` 和 `.tar.gz`

Windows 的 `-DistDir` 会拒绝盘符根、仓库 / 运行目录、经过 junction / 符号链接的路径，以及任何没有有效 `.caatv-release-output` 所有权标记的非空目录（包括默认目录），避免构建清理误删用户文件；已有压缩包也只有在对应目录带有效标记时才允许覆盖。后台进程 PID 文件同时记录进程名和启动时间，`stop` 只有在当前 PID 身份仍匹配时才会强制终止；旧版纯数字 PID 因无法证明启动时间，只会被拒绝接管，不会触发强制终止。

`package-start` 会运行打包后的产物；如果产物不存在，会先自动执行 `build`。

## Tauri 桌面壳

桌面壳位于：

- `desktop/tauri-shell`

它的职责是：

- 作为 Windows 用户唯一入口启动 `caatv-desktop-shell.exe`
- 从 Tauri exe 内嵌字节释放 Go sidecar 到稳定路径 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar\caatv-server.exe`；更新时先写 hash 临时文件再原子替换，兼顾更新安全与防火墙规则稳定性
- 只替换仓库 `src-tauri\binaries` 不会自动刷新已经构建好的桌面壳；改动 sidecar 后仍需要重新 `cargo build --release` 并重启桌面壳
- 用 `CREATE_NO_WINDOW` 和 Windows GUI sidecar 构建参数避免黑色 cmd 弹窗
- 传入 `--parent-pid`，让 Go sidecar 在桌面壳退出后自行关闭
- 载入 `http://127.0.0.1:4545/desktop`，并提供 Web / Host / Cast 视图切换和外部浏览器快捷入口
- 展示 sidecar 状态、PID、重启次数和诊断信息，并支持手动重启本地服务
- 通过 Rust `service_ready` 命令做本机就绪检测，避免 WebView 跨域 fetch 卡住启动页
- 点击窗口关闭会隐藏到托盘并保持 sidecar / 投屏接收能力；只有托盘“退出”或 Tauri 事件循环退出才停止 sidecar
- Tauri 通过 Rust 后台线程读取投屏状态并保持空闲 presence；媒体投屏会 show / unminimize / 退出旧最大化 / 移到目标屏 / 置顶 / focus / 原生全屏，但只有 exact HWND 真正可感知且同 ID / `presentationSeq` 的 iframe 内容、nonce 与 Host heartbeat 握手完成后才 claim `presented`。呈现后仍持续复核 exact HWND、可见性和目标屏几何，偏移时先原位修复，修复失败会显式回报并让 Host 恢复浏览器接收器；20 秒超时或 Stop / 换会话同样会恢复窗口并上报错误。媒体切网页会先恢复桌面壳，再启动和验证专用 Chromium 内容窗口；停止后恢复原可见、位置、尺寸、最小化、最大化、全屏和置顶状态
- Windows 开机自启：桌面壳通过 HKCU Run 注册表项提供开启 / 关闭开关
- 非 Windows 平台会在桌面壳里直接标注暂不支持开机自启开关，并禁用按钮，避免误以为只是未开启

当前已提供：

- `desktop/tauri-shell/scripts/prepare-sidecar.mjs`
- `desktop/tauri-shell/src-tauri/*`
- `desktop/tauri-shell/ui/*`

从仓库根目录启动桌面壳开发模式：

```bash
pnpm tauri:dev
```

从仓库根目录打包桌面壳：

```bash
pnpm tauri:build
```

也可以手动进入 Tauri 目录执行：

```bash
cd desktop/tauri-shell
npm install
npm run tauri:dev
npm run tauri:build
```

macOS 默认产物：

- `desktop/tauri-shell/src-tauri/target/release/bundle/macos/CAATV Desktop.app`

Windows 默认产物：

- `desktop\tauri-shell\src-tauri\target\release\bundle\nsis\*.exe`
- `desktop\tauri-shell\src-tauri\target\release\caatv-desktop-shell.exe`

`npm run tauri:build` 会按宿主平台选择 bundle：Windows 使用 NSIS，macOS 使用 app；`npm run tauri:build:windows` 固定当前支持的 `x86_64-pc-windows-msvc` 目标。Windows 资源构建依赖仓库内的 `src-tauri\icons\icon.ico`，并在编译桌面壳前由 `prepare:sidecar` 生成匹配目标三元组的 Go sidecar；sidecar 会先写入同目录临时文件，再原子替换正式文件，失败时保留上一份可用产物。`CAATV_TAURI_BUILD_DRY_RUN=1` 可只输出将执行的 Tauri 命令，用于检查平台选择而不开始打包。

如需额外打 DMG 包，可在 `desktop/tauri-shell` 下执行 `npm run tauri:build:dmg`。

Go 常驻服务也可以绕过脚本直接启动：

```bash
go run ./cmd/caatv-server --addr :4545 --data-dir .caatv --name 客厅电脑
```

## 配置

程序首次启动会自动生成：

- `.caatv/state.json`

其中包含：

- 已配对手机
- 启动器清单
- TV Mode 配置
- Wake-on-LAN 唤醒目标

文件传输会写入：

- `.caatv/files/`

当前支持的启动器类型：

- `url`：用系统默认浏览器打开 URL
- `command`：执行本地命令

手机端“启动”面板先展示最近启动、TV Mode 和直接打开，再用可展开的“启动入口配置”收纳新增、编辑、排序和删除；移动端启动磁贴按单列主动作展示，宽屏再扩展为两列。主屏“场景动作”切到启动分类时，也会把最近使用的 TV Mode / 启动器放在第一批。Desktop 大屏主页同样用整卡可点磁贴展示 TV Mode 与直接打开，露出类型、分类、目标摘要和最近使用状态，避免在电视距离下还要找卡片内的小按钮。勾选 TV Mode 全屏会自动生成或更新关联 TV Mode；取消勾选或删除某个启动器时，关联的 TV Mode 配置会同步移除。

## Windows 执行层

- Windows：执行真实鼠标、键盘、媒体和系统动作
- 非 Windows：进入 `noop` 演示模式，方便 UI 和协议联调，但不会实际控制系统

## Wake-on-LAN

- 手机端“系统 > 唤醒”、Host Console 和 Desktop 都可以保存目标设备的 MAC、广播地址和端口。
- 手机端、Host Console 和 Desktop 会展示本机网卡建议，支持填入表单、直接保存为 WOL 目标或复制唤醒信息给其它 WOL 工具。
- 发送唤醒时，CAATV 服务会通过 UDP 发出标准 Magic Packet，默认广播地址为 `255.255.255.255`，默认端口为 `9`。
- H5 页面本身不能在电脑睡眠后直发 UDP；要唤醒已经睡眠的 CAATV 主机，需要另一个仍在线的 CAATV 服务 / 桌面壳或后续原生移动端负责发包。

## 文件传输

- 手机端“文件”面板支持多选文件上传到电脑暂存区，多个文件会按每批最多 12 个提交，减少文件夹上传时的连续请求。
- 手机端可选择文件夹上传，服务端会保留安全清理后的相对路径，方便按目录来源查找和逐层浏览。
- 选择文件后会先显示数量、总大小、可投屏音视频数量，并在单文件超过 128 MB 时提前拦截。
- 音视频文件会额外显示“投屏 / 接着播 / 队尾 / 收藏”，也可以直接“上传并投屏”；手机端、Host Console 和 Desktop 勾选多个音视频后可批量投屏、加入待播或收藏，用于投本地视频而不是镜像手机屏幕。
- 收藏后的本地媒体会进入 Host 级投屏收藏，可从投屏收藏、快速指令或主屏快捷操作条重投；重命名源文件会同步更新当前投屏、待播队列、最近投屏和对应收藏标题，任意入口删除源文件时后端会停止对应当前投屏并清理待播队列、最近投屏和对应收藏，减少失效入口。
- 安装为 PWA 后，支持系统分享菜单把一个或多个本地音视频文件交给 CAATV；服务端会复用配对 cookie 校验权限，上传成功后返回手机端文件页，首个可播放媒体自动投屏，其余可播放媒体加入待播。
- 手机端、Host Console 和 Desktop 会展示同一批文件，可按文件名 / 上传人 / 路径查找、按音视频 / 其它过滤、按相对目录筛选或用目录导航逐层浏览，并按最新 / 最旧 / 名称 / 大小排序，也可对音视频执行投屏 / 待播 / 收藏，或重命名、移动选中文件到指定相对目录、下载、复制下载链接、复制选中下载链接、下载选中 ZIP、删除、全选当前筛选结果后批量删除、取消选择或一键清空。
- 单文件限制为 128 MB；当前已支持把已上传媒体固定为轻量本地媒体入口，并支持文件夹上传保留相对路径和按目录筛选浏览；双向文件夹同步、NAS 和转码仍作为后续增强。

## 画面预览

- 手机端“系统 > 显示器”会按系统坐标展示 E1 / E2 相对布局，并在拓扑图下方给出紧凑 E 屏核对条，直接列出编号、备注、分辨率坐标、预览 / 当前应用 / 当前投屏 / 默认投屏标记；点某块屏幕或核对条某一行都能直接刷新该屏快照。预览面板可就地识别当前 E 屏，也可一键同时识别全部 E 屏，把编号直接覆盖到每块物理屏幕上；某块屏可设为后续投屏默认接收屏，切换后会同步刷新显示器卡片、拓扑图、投屏发起选择器和 Cast handoff 面板；显示器卡片会区分本机默认投屏目标和 Host 当前投屏所在屏；手机端、Host Console 和 Desktop 都可复制 E 屏映射文本，带出 E 编号、系统名、坐标、预览屏、当前投屏屏和前台窗口摘要，方便现场确认 E2 对应哪块物理屏；Host Console 提供显示器摘要，可在每块屏上直接触发预览、识别、把当前应用移到该 E 屏、DDC/CI 检测和单屏亮度 / 电源控制，并支持一键识别全部 E 屏、高亮当前预览屏；Desktop 大屏主页也可直接识别、识别全部、预览、把当前应用移到指定 E 屏，并在本机侧检测和控制单屏 DDC/CI 亮度 / 电源。
- 显示器分组会展示当前前台应用标题、进程、PID 和所在 E 屏，并提供“下一屏”和“预览屏”移屏入口，减少不知道“移当前应用”会影响哪个窗口或该切到哪块屏的问题。移屏成功后手机端会立即把当前应用所在 E 屏更新到目标屏，连续点击“下一屏”时可按 E1 -> E2 -> E3 轮转，不必等待下一次状态轮询。
- 手机端显示器卡片和 Host Console 显示器列表都可保存 Host 级备注，例如把 E2 标成“客厅电视”。备注会同时绑定 E 编号、系统设备名和 MonitorID，随 `/api/bootstrap` 和 `/api/host` 返回；Host Console、快速指令、投屏目标选择、关屏确认和 Cast handoff 都会优先显示这个别名。
- Windows 执行层通过 GDI 抓取显示器矩形并返回 JPEG；非 Windows `noop` 模式返回演示 SVG。
- 当前定位是低频确认画面，不做连续串流、远程桌面替代或高帧率视频传输。
- 同一张显示器卡片把识别 / 预览 / 移应用 / 投屏目标与硬件控制分层展示，并提供 DDC/CI 检测、指定 E 屏亮度 25 / 50 / 75 / 100 与开 / 关。Windows 会先用只读 VCP 查询探测亮度 / 电源兼容性，再通过 VCP 0x10 调亮度、VCP D6 控电源；检测结果明确不支持时，手机端会禁用对应亮度或电源按钮，仍可使用显示模式切换或全局显示器关闭 / 唤醒。部分电视、内屏、采集卡或转接链路会让 Windows 返回 `Access is denied`，CAATV 会把它解释为 DDC/CI 不可用而不是手机权限问题。关闭指定 E 屏需要按住确认，后端也会拒绝未确认请求。

## 空鼠模式

- 手机端控制页主操作区可切到“空鼠”，点击启用后请求浏览器动作传感器权限。
- 空鼠把手机姿态变化转成 WebSocket `pointer.move`，复用现有主控链路，不新增后端协议。
- 空鼠跟随指针灵敏度和左手模式，提供暂停、校准、左键、右键和双击。
- 浏览器动作传感器在不同手机和 HTTP / HTTPS 环境下兼容性差异较大；局域网 HTTP 页面会明确提示安全上下文限制。CAATV Android / iOS 原生壳通过系统动作传感器 bridge 为新版“摇晃找鼠标”绕过这项网页限制；空鼠仍定位为实验补充，不替代遥控盘和触控板。

## Flow Dock

- 手机端“快捷场景”折叠区的 Flow Dock 默认提供观影、找片、投屏、触控、空鼠、睡前。
- 设置页“Flow Dock”分组可逐个替换 6 个入口，例如视频、浏览器、文件、启动、系统、宏、临睡、离开屏幕。
- Flow Dock 也支持把当前面板 / 当前二级分组、E 显示器动作、TV Mode、启动器、宏命令、投屏收藏或最近投屏固定到“快捷场景”；这些入口默认折叠，避免和四项底栏、控制模式及睡前入口重复占据首屏。
- 配置保存在手机浏览器 `localStorage`，不同手机可以保留自己的高频入口。

## 快捷操作条

- 手机端主屏 3×3 快捷操作条默认保留视频播控布局：上一首、播放 / 暂停、下一首、快退、全屏、快进、音量、静音。
- 设置页“快捷”分组可逐格替换按钮，候选动作覆盖媒体、浏览器导航、地址栏、任务切换、ESC、定时、屏幕电源、锁屏，以及当前面板 / 当前二级分组、当前 Host 的 E 显示器、TV Mode、启动器、宏命令、投屏收藏和最近投屏。快速指令抽屉标题栏和设置页“配对”分组都可把当前入口直接放到主屏 3×3；启动入口、宏命令、投屏收藏、最近投屏和本地媒体卡片也提供“快捷”按钮，常用入口不用绕到设置下拉列表里找。
- 动态候选会按当前入口、最近推荐、E 显示器、TV Mode、启动器、宏命令、投屏收藏和最近投屏分组；主屏按钮可直接打开某个面板分组、复制 E 屏映射、识别 / 预览 E 屏、把当前应用轮转到下一屏或移到指定 E 屏、设置默认投屏屏、检测 DDC/CI、控制单屏亮度 / 电源、播放投屏待播下一条、一键启动常用 App、执行宏或重投收藏内容。启动入口管理和宏命令卡片提供“快捷”按钮，可把对应入口直接推到主屏 3×3 第一格。
- 音量加减、快进快退、翻页、缩放和方向类安全动作支持按住连发；连发与 OK 拖动锁定单一触点，新增触点不会覆盖计时器或遗留按下状态；危险动作仍走按住确认。
- 配置保存在手机浏览器 `localStorage`，不同手机可以保留自己的主屏按钮。

## 睡前方案

- 手机端睡前区支持本机保存多套方案：定时关机、临睡模式和只关屏幕。
- 默认包含 15 / 30 / 45 / 60 / 90 分钟关机、临睡和关屏，用户可新增或删除。
- 临睡方案可选择保留音量；涉及定时关机时继续走按住确认。

## 快速指令

- 手机端固定“找功能”入口会打开快速指令搜索。
- 搜索结果覆盖一级面板、二级分组、当前遥控入口复制 / 分享 / 固定到首屏 / 固定到快捷条、睡前方案、成员配置档保存 / 启用 / 备份 / 导入、Host 配置备份 / 导入 / 打开迁移、常用文本片段、常用动作、投屏播控、链接解析候选、桌面浏览器候选、投屏收藏、最近投屏、待播队列、启动器、TV Mode、宏命令和 E 显示器预览 / 识别 / 移屏 / 投屏目标 / 亮度 / 电源动作；快速指令导入 Host 配置会打开同一设置页迁移分组并展示预检结果。
- 空输入会展示本机最近执行的快速指令，可一键复用或清空。
- 回车会执行第一条结果，危险动作继续走应用内按住确认。

## 遥控入口链接

- 手机端会把当前一级面板、控制模式和二级分组同步到 `/remote?panel=...&mode=...&group=...`，刷新或发给另一台手机后可恢复同一操作位置。
- 设置页“配对”分组提供“复制当前入口 / 分享入口 / 放到首屏 / 放到快捷”，快速指令抽屉标题栏也提供“首屏 / 快捷”，快速指令和语音可执行复制、分享或固定当前遥控入口；链接不包含配对 token，未配对设备仍需要先完成配对。

## 语音短指令

- 手机端设置页新增“语音”分组，使用浏览器 `SpeechRecognition` / `webkitSpeechRecognition`，默认不监听。
- 点击“开始听”后只处理一条识别结果，可执行播放 / 暂停、全屏、音量、快进快退、投屏入口、投屏下一条、投屏收藏 / 最近投屏 / 加入待播、按名称打开启动器 / TV Mode / 宏命令、复制 / 分享 / 固定当前遥控入口、当前应用下一屏、复制 E 屏映射、E 屏识别 / 预览 / 移屏 / 投屏目标 / 亮度 / 电源、面板切换、遥控盘 / 触控板 / 空鼠切换、睡前定时、临睡模式和关屏等指令。
- 语音结果只在当前手机页面用于匹配动作，不上传录音，不写入电脑端配置。
- 关机、重启、睡眠和定时电源继续走现有按住确认，不会因为语音入口绕过高风险确认。

## 内置宏

- 默认内置观影、找片、睡前 30、临睡模式和离开屏幕等宏，手机端“自定”面板与 Desktop 都可以直接运行。
- 手机端宏编辑器支持从动作库选择步骤，也可以加入临时文本步骤或已保存的本机文本片段，适合把搜索词、网址或短文本编进工作切换按钮。动作库会按当前投屏状态补充播放 / 暂停、进度、倍速、停止、投屏下一条、移到指定 E 屏、投屏收藏和最近投屏，也会按当前显示器补充 `E1 / E2` 识别、移当前应用、DDC/CI 亮度和单屏开 / 关；已检测到不支持的亮度或电源能力不会继续出现在候选里。
- 临睡模式会调暗屏幕、降低音量、设置 30 分钟关机并关闭显示器，执行前继续要求确认。
- 指定 E 屏关闭属于高风险步骤，保存成宏后仍需要按住确认，后端也会拒绝未确认执行。

## 辅助功能模式

- 手机端设置页新增“辅助”分组，提供大字模式、高对比模式和极简六键遥控。
- 大字和高对比通过当前手机浏览器本地偏好生效，不影响其他手机。
- 极简六键遥控会在主控区显示返回、播放 / 暂停、全屏、音量 -、静音、音量 + 六个大按钮，并隐藏主控区里较复杂的场景模块。
- 触感反馈同样放在“辅助”分组，默认开启；关闭后不再调用 `navigator.vibrate`。
- 防息屏同样放在“辅助”分组，默认关闭；支持 Screen Wake Lock 的安全上下文可保持手机屏幕常亮，HTTP 局域网浏览器不支持时会禁用开关并显示原因。

## 文本投递

- 手机端“键盘”面板支持读取剪贴板、发送到前台窗口、发送到浏览器地址栏并回车。
- 常用文本片段保存在手机浏览器 `localStorage`，可填入、发送、地址栏打开、加入快速指令或编入宏命令。
- 片段不写入电脑端 `.caatv/state.json`，不经过云端；敏感内容仍建议临时输入后发送。
- 剪贴板读取受浏览器权限限制；不可读取时可以直接在文本框输入。

## 前台场景识别

- Windows 执行层读取当前前台窗口标题、进程名、窗口类和 PID。
- 后端推断浏览器、视频网页、播放器、桌面 / 文件、输入窗口等场景，并通过 `/api/bootstrap` 与 `/api/host` 返回。
- 手机端当前不展示独立建议条；推断数据仍保留给快速指令、诊断和后续可选推荐使用，不会自动切换面板。
- 非 Windows `noop` 模式返回演示窗口，方便本地联调。

## 大屏 OSD

- `/api/events` 返回最近事件，Desktop 和 Cast 轮询这个轻量接口显示短提示。
- OSD 覆盖手机动作、桌面动作、投屏开始 / 停止、定时电源、控制设备连接、文件和 WOL 等事件。
- OSD 会识别播放 / 暂停、全屏、快进快退、音量、亮度和 Cast 进度类事件，显示电视式短状态条。
- OSD 只在大屏角落短暂出现，不替代 Host Console 的完整事件列表。

## 风险与规避

- Windows 输入模拟覆盖面有限：优先保证浏览器、常见视频站和基础系统动作。
- 空鼠依赖手机动作传感器权限和浏览器实现；权限拒绝、硬件缺失或安全上下文限制时会自动停留在遥控盘 / 触控板路径。
- 语音短指令依赖浏览器语音识别能力和麦克风权限；不支持时设置页会显示不可用，基础遥控不受影响。
- 剪贴板读取依赖浏览器权限和安全上下文；失败时保留手动输入与片段发送路径。
- 前台场景识别依赖窗口标题、进程名和窗口类启发式判断；当前只返回推断数据，不用于强制自动切换。
- 大屏 OSD 依赖页面保持打开并轮询 `/api/events`；如果电视浏览器后台节流，提示可能延迟。
- 画面预览可能短暂消耗 CPU / GPU，且会暴露当前屏幕内容；只对本机 Host 或已配对设备开放。
- Bonjour / mDNS 依赖系统网络权限和局域网组播；goodbye 离线公告是正常退出时的最佳努力行为，不可用时通过二维码和局域网地址兜底。
- Wake-on-LAN 依赖目标设备 BIOS / 网卡 / 系统电源策略开启 WOL，且广播包可能被路由器或跨 VLAN 网络丢弃。
- 当前采用无抢占的多设备协同控制策略；手机端历史主机列表和多主机切换已接入 H5，移动原生壳后续可直接消费 Bonjour。
- 当前 TV Mode 以“启动目标 + F11”落地，不做复杂应用识别。

## 后续扩展

- Windows 真机验证桌面托盘、自启和系统动作兼容性
- 多布局自定义面板（基础分组筛选已落地）
- 外网访问
- 蓝牙辅助发现
- React / RN 前端重构
