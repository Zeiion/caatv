# CAATV TODO

## 2026-11-18 局域网动态地址恢复

- [x] 保存 Windows 现有工作并推送 origin/main，保留无关本地修复脚本。
- [x] 持久化接收器身份，刷新入口和 mDNS 地址；Android / iOS 按设备身份恢复发现与重连。
- [x] Mobile 0.2.2、Desktop 0.1.46 构建和验证通过；安装包保存在 Windows Downloads，验证边界见 docs/VERIFICATION.md。


## 2026-11-09 旧安装版反复触发 Defender 拦截

- [x] 确认当前运行的是系统目录中的 0.1.35，22:00 再次出现 Defender 225，服务端口未监听。
- [x] 使用安全情报 1.463.210.0 重新扫描 0.1.37 服务、桌面壳与安装包，三次扫描完成且无新增检测。
- [x] 0.1.37 覆盖安装成功，系统安装目录版本已核实，4545、46899 和 14 台配对设备恢复，无新增检测。

## 2026-11-09 默认暗色与主题切换（Desktop 0.1.38）

- [x] 为桌面壳及四个网页入口增加深浅色切换，默认暗色，保存选择并同步浏览器标签页。
- [x] 验证两种配色在手机和桌面宽度下的正文对比度、键盘操作、刷新保留与存储异常。
- [x] 完成全部回归、Windows 构建与 0.1.38 覆盖安装，桌面和开始菜单快捷方式均指向新版，服务接口与主题脚本返回 200。

## 2026-11-06 桌面服务异常恢复（Desktop 0.1.37）

- [x] 从 Defender 事件和本机监听状态确认隔离导致的启动故障，并复现旧版刷新沿用旧错误的问题。
- [x] 让刷新在服务离线时直接恢复，串行处理启动、轮询和手动重启，补齐安全拦截、端口占用、退出和超时诊断。
- [x] 完成核心检查、恢复行为回归、Rust release 测试、Windows 安装包构建及真实 sidecar 终止后的自动恢复验证。
- [x] 启动 0.1.37 本地构建恢复服务，核对原有 14 台配对设备与接收协议。
- [x] 2026-11-09 经系统管理员确认，0.1.37 NSIS 覆盖系统级安装成功。

## 2026-10-05 品牌重绘与开源质量审计

- [x] 生成有材质层次的猫咪品牌位图，保存原图、提示词与可复现的多平台导出脚本；如实区分请求模型与工具实际返回元数据。
- [x] 将 Web、PWA、DLNA、桌面壳与原生图标统一，17项导出哈希核验通过，清理旧品牌图标引用并升级 static v116。
- [x] 审计 README、上手说明、贡献、安全、架构和社区模板，修复不实或缺失说明。
- [x] 修复 FCast 内容隔离/并发、Windows 上传清理、打包目录保护和离线缓存失败恢复，补齐行为回归与跨平台 CI。
- [x] 重新生成5张当前界面截图，保留示例数据、脚本、页面、尺寸和哈希；修复触控板说明遮挡。
- [x] 完成全量核心检查、27项浏览器回归、Windows桌面构建、独立包与界面复核，记录到 result.md 和 exp/open-source-quality-2026-10-05/。

本轮剩余边界（已记录原因，不计作通过）：

- [ ] 消除 braces 开发依赖的5条high告警：等待已发布修复版本，或独立完成Tailwind大版本迁移与视觉回归；当前无上游补丁。
- [ ] SDK元数据占用解除后重新执行Android构建，并在目标设备验证图标和连接流程；iOS需macOS/Xcode构建与真机验证。
- [ ] 在具备CGO/C编译器的环境执行Go race和远端CI；普通测试没有替代race插桩验证。

## 2026-09-08 CAATV 桌面版启动恢复

- [x] 核对安装版、开始菜单与桌面快捷方式，确认 `CAATV Desktop 0.1.29` 安装文件完整。
- [x] 定位开机不启动的直接原因：当前用户的 `Run` 开机启动注册表项缺失，程序与用户数据没有损坏。
- [x] 重新启动桌面壳与接收服务，并恢复 `CAATV Desktop` 当前用户开机启动项。
- [x] 验证原生主窗口可见且可交互、后台进程响应、4545 / 46899 端口监听、本地 API 返回 200。
- [x] 确认 12 台配对设备、13 条播放历史与现有队列数据仍在；未清空日志或用户数据。

## 2026-08-31 播放历史、收藏与快速重播（static v105）

- [x] 复用服务端播放历史与收藏持久化；同一 URL 自动去重，历史累计播放次数并保留续播位置。
- [x] Remote 播放控制页新增紧凑缩略卡式“快速重播”，收藏与历史合并去重，并排除当前正在播放的投屏内容。
- [x] Desktop 播放管理页同步提供快速重播；手机和桌面均可一键继续 / 重播，查看全部记录。
- [x] 历史记录支持加入收藏、单项删除和确认后清空；收藏支持单项移除和确认后清空，两类数据互不误删。
- [x] 完成定向接口、前端契约、JavaScript、375×812、812×375 与 1280×800 实页回归；升级缓存到 static v105。

## 2026-08-31 渐进式播放定时中心（集成于 static v105 / Desktop 0.1.29）

- [x] 保持播放管理主界面只有一个紧凑“定时”入口，把动作、触发条件与取消操作收进弹层。
- [x] 支持“暂停播放 / 停止播放”、15 / 30 / 60 分钟、自定义 1–360 分钟，以及可靠来源的“本集结束”。
- [x] 定时严格绑定设置时的投屏、网页标签或系统媒体内容；来源切换后不误停新内容，且绝不调用关机、睡眠或锁屏。
- [x] Remote 与 Desktop 共享主机倒计时、结果和取消能力，并补齐键盘、触控、错误与响应式语义。
- [x] 完成定向与全量回归、实页验收、安装态验证，并记录到 `exp/` 与 `result.md`。

## 2026-08-31 全系统功能审计与高影响优化（static v105 / Desktop 0.1.29）

- [x] 建立接收、发现、投屏、播放管理、遥控、队列、自动化、设备管理、桌面壳与移动壳的完整功能地图和可复现基线。
- [x] 审计 Remote / Desktop / Host / Cast 的导航、状态一致性、空态、错误恢复、触控、键盘与响应式表现，按影响排序问题。
- [x] 实施一批不扩张产品层级、能够明显降低误操作或找不到功能问题的高影响优化，并补齐语义化状态。
- [x] 完成前端契约、Go 全量、真实来源与安装态回归；升级 static v105 / Desktop 0.1.29。
- [x] 把审计矩阵、决策依据、命令、时间和结果记录到 `exp/` 与 `result.md`。

## 2026-08-30 播放管理直接切换扬声器（static v101）

- [x] Remote 首页与 Desktop“播放管理”始终保留当前投屏的“声音去向”，不再仅在 mpv 已启动且检测到多个输出时才出现。
- [x] 单扬声器、非媒体内容或 mpv 不可用时保留明确禁用状态和恢复说明；可切换时显示当前实际输出。
- [x] 从 HTML5 / 加载中投屏选择指定扬声器时自动交给 mpv，并保持会话、进度、倍速、清晰度与显示器。
- [x] 完成 Go / 前端契约、响应式实页与安装态验证，升级 static v101 / Desktop 0.1.26，记录结果。

## 2026-08-30 B 站投屏最高画质与播放中切换（static v100）

- [x] 哔哩必连首次投屏不再沿用手机端低画质意愿，优先请求当前账号与视频实际可用的最高画质。
- [x] 解析 Bilibili 返回的实际画质与可选清晰度，明确显示会员 / 片源降级后的真实结果。
- [x] Remote 与 Desktop 当前投屏卡可直接切换清晰度；切换时重取临时地址并尽量保持当前进度、倍速与输出设备。
- [x] 支持 Bilibili `SwitchQuality` 指令；非法、不可用与过期会话返回可解释错误，不泄露 access key。
- [x] 升级 static v100 / Desktop 0.1.25，完成定向 / 全量 Go 回归、前端契约和移动端实页验证，结果写入 `result.md` 与 `exp/`。

## 2026-08-30 圆表模式默认关闭与生效反馈（static v97）

- [x] 未写入 `caatv.v2.watchEnabled` 时默认关闭；仅显式保存为 `on` 才启用圆表基础遥控。
- [x] 普通手机明确提示圆表模式仅在 451×500 以下小屏生效；圆表小屏显示“使用中”，切换后即时反馈实际状态。
- [x] 监听视口跨越圆表断点，保持设置状态、说明文字、完整 Remote 与圆表基础遥控同步。
- [x] 升级 Service Worker 与四页静态资源到 v97，完成前端契约、Go 回归及 320×320 / 375×812 实页验证。

## 2026-08-30 播放控制内切换应用扬声器（static v96）

- [x] 修复仅有一个活动输出设备时整个“应用声音”区域被隐藏、用户无法知道功能入口的问题。
- [x] Remote「更多」始终显示“应用声音”；单设备状态明确显示当前扬声器、至少需要两个输出设备和恢复方式。
- [x] Remote、Desktop 与 Host 的每个系统媒体完整控制卡直接显示“声音去向”，不再要求用户离开播放控制去找设置入口。
- [x] 媒体尚未发声或只有一个输出设备时保留控件位置并说明禁用原因；识别到媒体进程与第二个扬声器后原地启用。
- [x] 保持双设备时原有逐应用扬声器选择器；错误、无设备、双设备但暂无活动应用均提供对应空状态说明。
- [x] 升级 Service Worker 与四页静态资源到 v96，完成 JavaScript 语法、43 组前端契约、375×812 与 812×375 实页验证，无横向溢出和浏览器错误。

## 2026-08-30 桌面原生控制中心（Desktop 0.1.22）

- [x] 移除 Tauri 主窗口中的 Web / Host / Cast iframe 与地址栏，桌面端不再把网页端作为主界面内嵌。
- [x] 重构为桌面专属控制中心：突出本地服务、投屏接收、手机配对、后台常驻、开机自启与诊断能力。
- [x] Web、Host、Cast 保留为系统浏览器中的工具入口，并明确各入口用途，不与桌面主导航混为一体。
- [x] 对齐 CAATV 黑色、灰色表面与状态绿色；完善键盘焦点、忙碌反馈、窄窗布局和减少动态效果。
- [x] 完成 JavaScript / Rust / Go 回归、静态契约和桌面实页视觉验收，记录可复现结果。

## 2026-08-30 多设备共享播放定时（v64）

- [x] 新增主机级共享播放定时；手机、Desktop 与本地 API 读取同一倒计时，不存某一台控制设备，也不引入独占或抢占。
- [x] 提供 15 / 30 / 60 分钟预设与取消；移动端和桌面端只增加顶部时钟入口，播放条在目标一致时显示剩余分钟，不增加新页面。
- [x] 定时绑定具体 Cast 会话、浏览器助手页面或 Windows 媒体会话；同时记录网页 URL / 媒体标题指纹，同一应用换新内容时拒绝误停。
- [x] 到时只暂停被绑定来源；原来源已结束、离线或换内容时保留新内容并返回可解释状态，不暂停其他应用和标签。
- [x] 完成 5 组定向回归、Go 全量回归、26 组前端契约、320 / 375px Remote 与 1280px Desktop 实页、多设备设置 / 取消同步闭环。
- [x] 完成 v64 Tauri / NSIS 构建、静默覆盖安装、重新启动、安装态 API 与 Remote / Desktop 实页验证。
- [x] 已在 v65 实现“当前内容结束后暂停”；只对 Cast / 浏览器助手可靠 ended 来源出现，Windows GSMTC 明确降级为分钟定时。
- [x] 已在 v67 的完整当前播放卡提供“一键移到另一屏 / 声音去向”，紧凑播放条仍只保留播放 / 暂停这一项高频动作。

## 2026-08-29 跨页面正在播放条与 B 站完整控制（v63）

- [x] Remote 与 Desktop 增加跨页面紧凑“正在播放条”；完整控制已在当前页时自动隐藏，不增加新页面或导航层级。
- [x] 统一 CAATV Cast、浏览器助手、Bilibili / 抖音前台视频与 Windows 系统媒体会话；优先保留精确标题、状态、进度和来源数量。
- [x] 播放条可直接播放 / 暂停，点击标题回到对应完整控制；Bilibili 浏览器助手卡补齐页面播放器全屏，与快退 / 快进同属页面级控制。
- [x] Remote / Desktop 恢复并锁定 `#0B0B0C` 原黑色、灰色表面和系统蓝；触控目标不小于 44px，窄窗导航保留可访问名称。
- [x] 完成 26 组前端契约、Desktop 1280×720 / 375×812 / 812×375 实页交互闭环，无横向溢出，并清除 PWA manifest 遗留紫色。
- [x] 完成 Go 全量回归、Tauri / NSIS 构建、覆盖安装、启动、安装态 Remote 实页验证并提交代码。

## 2026-08-29 本次播放手动覆盖（v61）

- [x] 手动调整网页倍速或字幕后，为当前页面 / 当前内容建立共享覆盖，浏览器助手不再被本站默认反复改回。
- [x] 覆盖严格绑定 `pageId + 完整 URL`，换视频、换剧集或超过 2 小时后自动恢复本站默认；保存、删除或导入规则也会清理旧运行态。
- [x] Remote、Desktop、Host 在原播放设置中显示“本次手动”，不增加新页面；提供“恢复本站默认”并同步到所有控制设备。
- [x] 保持 Remote / Desktop 原 `#0B0B0C` 黑色与灰蓝色调；新增按钮不小于 44px，异步时使用 disabled 与 `aria-busy`。
- [x] 增加手动覆盖、恢复和换内容回归，完成 24 组前端契约与 375×812 Desktop / Host 实页共享状态闭环。
- [x] 完成 Go 全量回归、Tauri / NSIS 构建、覆盖安装、启动与安装态资源验证并提交代码。

## 2026-08-29 圆表模式设置与本地持久化（v60）

- [x] 在 Remote“连接与偏好”中增加圆表模式开关，并将选择保存到 `localStorage`。
- [x] 圆表模式关闭时恢复完整 Remote；圆表界面提供返回完整界面的明确出口。
- [x] 验证圆表安全区、44px 触控目标、刷新后持久化、手机界面回归和前端契约，结果写入 `result.md`。

## 2026-08-29 可解释自动播放规则（v59）

- [x] 新增 Host 级“最近自动操作”记录：聚合站点、页面、规则原因、实际效果、时间和失败原因，最多保留最近 12 条，不把助手心跳误当成执行成功。
- [x] 浏览器助手只在确实改变倍速或字幕后回执；服务端校验站点与规则更新时间，拒绝过期或与当前站点规则不一致的执行结果。
- [x] Windows 自动移屏与播放器全屏返回逐步效果；移屏成功但全屏失败时显示“部分完成”，后续同一规则重试成功会合并并清除旧错误。
- [x] Remote、Desktop、Host 都在现有“播放设置”折叠层显示最近两条自动操作，摘要仅在五分钟内提示“刚刚自动调整 / 自动设置未完成”，不增加页面或导航。
- [x] 保持手机与 Desktop 原有 `#0B0B0C` 纯黑、灰蓝色调；状态同时使用“已自动完成 / 部分完成 / 未执行”文字，不依赖颜色表达。
- [x] 修复 Host 375px 下长应用标题和日志路径把页面撑宽的问题；播放设置新增控件最小 44px，375×812、812×375、1280×720 三端均无横向溢出。
- [x] 统一以 `CREATE_NO_WINDOW + HideWindow` 启动桌面壳后台 PowerShell，并隐藏开发监听器与后台服务窗口；保留显式 WinForms 识别屏幕界面，避免枚举媒体、声音路由、截图或后台启动时短暂闪出黑窗。
- [x] 完成自动操作合并 / 部分失败回归、Go 全量测试、23 组前端契约、CSS / JS 构建、NSIS 覆盖安装和安装态启动验证。

## 2026-08-29 多来源音量聚焦与共享恢复（v57）

- [x] 新增共享 `duck_others`：保留所选正在播放应用的音量，把其他正在播放且可独立调音量的应用降到 15%，不暂停或抢占其画面。
- [x] 新增共享 `restore_ducked`：只恢复 CAATV 本次实际压低的应用及其原音量，多个手机、Desktop 和 Host Console 读取并操作同一份恢复状态。
- [x] 切换声音焦点时先恢复新目标的原音量，再压低原目标；同一应用的重复 GSMTC / Core Audio 会话按进程去重，避免一次操作重复改写 Chrome 等应用。
- [x] 用户手动调整被压低来源的音量后立即退出自动恢复集合；恢复时若检测到外部音量已变化，保留用户的新选择，不用旧值覆盖。
- [x] 只处理正在播放、未静音且高于低音量阈值的其他应用；目标未播放、独立音量不可用或没有可压低对象时返回明确错误。
- [x] Remote / Desktop / Host 在原“播放来源”区域加入紧凑“压低其他 / 声音已突出 / 恢复音量 N”，不增加页面和导航；Remote / Desktop 保持原纯黑灰蓝配色。
- [x] 完成六组编组回归、Go 全量测试、22 组前端契约、Chrome + PlayBridge 真实压低 / 恢复 / 手动覆盖闭环，以及 375×812、812×375、1280×720 三端响应式验收。
- [x] 构建 v57 NSIS、静默覆盖安装并确认三端与 Service Worker 加载 v57，TCP 4545 / 46899 正常监听。

## 2026-08-29 多来源播放编组与三端状态一致性（v56）

- [x] 在服务端实现共享的 `pause_all`、`resume_paused`、`focus_session`，多个手机和桌面端操作同一份编组状态，不引入独占控制权。
- [x] “全部暂停”只记录 CAATV 实际暂停成功的来源；“恢复”不会误启动操作前本来就暂停的 PlayBridge、Spotify 等会话。
- [x] 单来源手动播放 / 暂停 / 停止会退出编组恢复集合；“只播当前”先暂停其他正在播放来源，再启动选中的目标。
- [x] 媒体编组与单会话动作串行执行，避免不同设备同时操作时互相穿插；恢复集合由服务端共享，而不是只存在某一台手机。
- [x] 修复系统媒体快照的并发失效竞态：动作发生前已开始的慢查询不能再把旧的 `playing` 状态写回新缓存。
- [x] 修复 Remote、Desktop、Host 轮询响应乱序：三端只渲染最新请求，操作后的强制刷新不会被更早的轮询结果覆盖。
- [x] Remote / Desktop 保持原纯黑色调；三端在现有“播放来源”区域增加紧凑编组按钮，全部触控目标至少 44px，移动端无横向溢出。
- [x] 完成 Go 全量测试、22 组前端 / 移动端契约、Chrome + PlayBridge 真实暂停 / 恢复 / 独播闭环、v56 构建、覆盖安装和端口验证。

## 2026-08-29 系统媒体精确进度（v54）

- [x] 读取 Windows GSMTC `IsPlaybackPositionEnabled`，只对明确支持定位的 Chrome、PlayBridge 等系统媒体会话开放精确进度，避免把键盘事件误发给前台窗口。
- [x] 新增会话级绝对定位执行接口，处理非零 `StartTime`、时长边界、非法数值和应用拒绝，并在操作后立即使媒体快照失效。
- [x] Remote、Desktop V2、Host Console 增加逐来源进度条、当前 / 总时长、44px 触控目标、提交中禁用、失败回滚和明确反馈。
- [x] 保留 Bilibili / 抖音网页助手的标签页级快进、全屏、倍速和音量能力；系统媒体进度作为 PlayBridge 与原生应用的独立控制路径，不互相替代。
- [x] 完成单元测试、19 组前端契约、PlayBridge 真实无感定位、安装版 API 定位、375×812 / 812×375 / 1280×800 响应式验收和无控制台错误检查。
- [x] 构建 v54 NSIS、静默覆盖安装并确认 Remote / Desktop / Host / Service Worker 均加载 v54，TCP 4545 / 46899 正常监听。

## 2026-08-29 电脑应用管理与安全关闭（v52）

- [x] 枚举有可见顶层窗口的 Windows 用户应用，按进程聚合多个窗口并返回标题、进程名、PID、窗口数和保护原因。
- [x] 实现“正常关闭”：重新校验 PID + 进程名后向目标进程的全部可见窗口发送 `WM_CLOSE`，保留应用自己的保存确认流程。
- [x] 实现“强制结束”：仅允许当前仍在可见应用列表中的目标，服务端再次校验身份并要求 `confirm=true` 后调用 `TerminateProcess`。
- [x] 保护 CAATV 服务 / 桌面壳、Windows Explorer 和系统关键进程；后台服务不进入可结束列表，不能通过猜 PID 绕过。
- [x] Remote、Desktop V2 和 Host Console 增加应用管理列表、正常关闭、强制结束、危险说明、二次确认、执行中禁用和错误反馈。
- [x] 完成 Windows 真实应用枚举及隔离测试窗口的正常关闭 / 强制结束集成测试；没有关闭任何用户现有应用。
- [x] 完成 Go 全量测试、发布构建、三端 JavaScript 检查、Tailwind 构建和 19 组移动端契约验证，结果写入 `result.md`。

## 2026-08-29 手表基础遥控适配（v53）

- [x] 增加手表专用紧凑界面，仅保留鼠标、控制器和其他常用媒体快捷键。
- [x] 支持左右滑动与可点击分页点切换功能，避免与鼠标触控板手势冲突。
- [x] 适配方形 / 圆形小屏、安全区、44px 触控目标、焦点状态和减少动态效果。
- [x] 补充前端契约与代表性手表尺寸验证，并把可复现命令和结果写入 `result.md`。
- [x] 与 v50 声音路由、v52 应用管理合并构建正式安装包，静默覆盖安装并确认 Remote v53、Desktop / Host v52 资源与 4545 / 46899 监听正常。

## 2026-08-29 按内容 / 按应用选择扬声器（v50）

- [x] 枚举 Windows 全部活动播放端点、默认 / 通信设备和跨设备音频会话，返回进程、当前扬声器、音量与静音状态。
- [x] 实现按应用切换声音去向；通过隔离的系统提示音进程完成真实路由、恢复系统默认和进程清理验证，不改现有用户应用的路由。
- [x] 直链媒体和本地文件支持在投屏前选择扬声器，选择结果贯穿当前播放、待播队列、历史、收藏、自动下一条和配置备份。
- [x] mpv 启动参数和运行中 JSON IPC 均支持切换 `audio-device`；指定设备不可用时明确报错，不静默降级到错误扬声器。
- [x] 手机 Remote、Desktop V2 和 Host Console 增加“声音去向 / 应用声音”界面，异步切换期间禁用控件，失败时回滚并显示原因。
- [x] 区分“当前实际输出”和“固定输出”：Audio Policy 持久路由为空时显示“跟随系统默认”，不再把默认扬声器误显示成手动固定。
- [x] 恢复手机与 Desktop V2 原有黑色视觉基调；复核 Bilibili 前台视频快进 / 快退 / 播放器全屏，以及 DLNA / FCast / 哔哩必连接收播放的会话级播控路径。
- [x] 网页内容明确按浏览器应用路由，不伪装成可按标签页选择物理扬声器；页面模式提交设备时返回可恢复的说明。
- [x] 完成 Go 全量测试、Windows 真实端点 / 应用路由与恢复集成测试、三端 JavaScript 检查、Tailwind 构建、18 组移动端契约和 375px / 横屏 / 1280px 浏览器实机验收，结果写入 `result.md`。
- [x] 将 Web/PWA 资源升级为 v50，强制淘汰早期 v49 Service Worker 缓存；重新构建、静默覆盖安装并确认 `/remote`、`/desktop`、`/host` 均加载 v50。
- [ ] 在包含 mpv 的正式桌面安装包上，用两个真实扬声器完成直链媒体播放中热切换听感复核；当前开发机未安装 mpv，参数生成与 IPC 路径已由自动化测试覆盖。

## 2026-08-29 PlayBridge 式投屏中心重构与 Windows 弹窗治理

- [x] 把投屏入口重构为单一 Cast Hub：接收目标和“正在播放”前置，发送、队列、收藏、历史、兼容诊断改为工作区标签，不再依赖旧二级分类和长页面滚动。
- [x] 保留现有 Cast、队列、收藏、历史、浏览器来源、显示器 handoff、DLNA / DIAL API，并让当前播放卡在空闲和播放状态都可见。
- [x] 修复桌面壳每次 sidecar 内容变化就释放新的 hash 文件名的问题，统一使用稳定的 `caatv-server.exe`，避免 Windows 防火墙把每次升级识别为新程序。
- [x] Windows NSIS 改为一次性管理员安装，安装 / 卸载时维护仅限 `LocalSubnet` 的 TCP 4545、UDP 1900、UDP 5353 规则，减少安全中心反复询问。
- [x] 完成 Go、Rust、JavaScript、Tailwind、NSIS 全量构建和 390×844 / 1280×900 浏览器视觉与交互验证，结果写入 `result.md`。
- [ ] 用新 NSIS 在干净 Windows 账户做一次真实升级安装与重启验证；当前账户已完成系统级覆盖安装、稳定 sidecar 哈希和接口验证，并补齐程序路径规则，仍需手动关闭第一次启动遗留的安全中心窗口后再重启确认不再出现。
- [x] FCast v3 接收端与 mpv 主播放后端已落地；go2tv“从 CAATV 投到电视”的发送端集成仍按用户要求暂缓。

## 2026-08-29 同类开源项目调研

- [x] 说明 `alexballas/go2tv` 的定位与 CAATV 的方向差异：它是 DLNA / Chromecast 发送端，CAATV 当前主要是 Windows 接收端与手机遥控编排层。
- [x] 按遥控输入、投屏接收、开放投屏协议、TV 媒体中心、连续桌面串流五个方向筛选同类项目，并记录活跃度、许可证和可复用边界。
- [x] 形成对比结论与建议，详见 `exp/opensource-landscape-2026-08-29.md`。
- [ ] 优先做 PlayBridge Desktop、FCast Receiver、Macast 的同局域网真机对测，记录发现成功率、首帧时间、拖动/续播、字幕和错误恢复。
- [x] 实现 CAATV 的 FCast v3 兼容层和 mpv JSON IPC 播放后端；保留现有 HTML5 接收页作为免依赖降级路径。
- [ ] 评估引入 go2tv 的“从 CAATV 投到真实电视”发送能力，优先复用 MIT 许可的设备发现、SOAP / Chromecast 与转码模块。
- [ ] 在继续扩展局域网控制前收紧安全基线：WSS/TLS、WebSocket Origin 校验、token 不进入 URL、Cookie 安全属性和配对限速。

## 2026-08-29 投屏与移动端遥控整体优化

- [x] 审查投屏链路，确认网页来源被第三方 `X-Frame-Options` / CSP 拒绝嵌入时会出现“状态已投屏但没有可用画面”。
- [x] 网页投屏改为桌面浏览器直接接管，媒体直链继续使用 CAATV Cast 接收页，并补充回归测试。
- [x] 收敛手机遥控首屏，固定展示播放、音量、显示器和关机等高频动作，把低频配置留在功能抽屉。
- [x] 降低触控板误触：默认关闭边缘快捷手势，隐藏手机端紧邻触控板的点击按钮，并缩紧轻点判定。
- [x] 复核显示器 / DDC/CI、音量和关机控制的错误反馈与操作入口。
- [x] 完成 Go / JavaScript / CSS 构建验证并记录到 `result.md`。

## 2026-07-17 当前打包任务

- [ ] 重新构建 Windows release 包，生成 `dist\caatv-windows-amd64.zip`。
- [ ] 重新构建 Tauri 桌面安装包，生成 NSIS installer。
- [ ] 对打包产物做最小健康检查，并把可复现命令、耗时和产物路径记录到 `result.md`。

## 2026-06-05 投屏接收页 / 桌面内嵌 / 自动连播

- [x] 定位“手机已连接但桌面端或网页内嵌不展示”：`/cast` page 模式原本没有给 iframe 设置 `src`，只显示外部浏览器降级面板；Tauri 外壳也缺少独立 Cast 状态轮询。
- [x] `/cast` 接收页改为 page 模式内嵌优先：先把目标 URL 加载到 iframe，2.5 秒内没有加载回执再显示外部打开降级并触发 `open_external`。
- [x] 桌面 Web 页新增轻量 `/api/cast/status` 轮询，投屏开始后无需等待 `/api/host` 重型刷新即可进入 `/cast`。
- [x] Tauri 桌面壳新增 Cast 路由监控：检测到 active cast 自动切到内嵌 Cast 视图；投屏停止后仅在自动切换场景返回原视图。
- [x] 浏览器助手上报 page 播放器 `ended` 时，后端同步推进 Host 待播队列，降低手机熄屏/关机后连续播放依赖手机端的概率。
- [x] Cast 会话 ID 生成补齐单调保护，避免 Windows 连续自动下一条时 `UnixNano()` 分辨率导致新旧会话 ID 复用。
- [x] 接收页 HTML video 自动播放失败时不再静默吞掉错误，会把浏览器 autoplay 拦截原因上报到 Cast 状态并显示 OSD。
- [x] `/api/cast/control` 补齐 `queue_next`、无浏览器助手时 `next_episode` 走待播队列、媒体模式 `prev_episode` 走投屏历史 / 回到开头。
- [x] `/cast` 接收页补齐本地 HTML video 的音量 + / 音量 - / 静音 / 上一集回开头 / 清晰度菜单无能力提示，并同步 OSD 音量状态。
- [x] 队列播放统一在 `playQueuedCast` 内发送 DLNA AVTransport 事件，手机、宏命令、DLNA Next 和直接 Cast 控制保持状态同步。
- [ ] 真机复核：Tauri 壳打开 Desktop 视图，手机端发起直接媒体投屏，应在 1 秒左右自动切到 Cast；page URL 能 iframe 的先内嵌，不能 iframe 的降级外部打开。
- [ ] 真机复核：手机锁屏/关机后，电脑端已打开的 `/cast` 直接媒体队列和桌面浏览器助手 page 队列继续自动下一条；受 DRM / App 私有链接 / iframe 禁止影响的页面单独记录边界。

## 当前 DLNA 排障增量（2026-06-01 晚）

- [x] `scripts/dlna-sniff.ps1` 增加服务端 SSDP 记录明细与 `Server response writes` 聚合，现场可同时看到 raw `M-SEARCH`、CAATV 是否记录搜索、是否写出 SSDP 响应、写回错误数和实际 `LOCATION`。
- [x] `scripts/dlna-watch.ps1` 将外部 DLNA 定向搜索、`ssdp:all` 泛搜索、DIAL 和 OTHER 分开计数，避免把泛搜索或网关探测误判成明确 DLNA MediaRenderer 搜索。
- [x] `scripts/dlna-field-test.ps1` 的最终判定加入 `serverResponseWrites` / `serverResponseErrors`，当 CAATV 已记录并成功写回 SSDP 但没有 `/dlna/description.xml` / SOAP 时，明确定位到控制端收不到响应或收到后过滤。
- [x] SSDP 搜索记录新增 `responseLocations`，保存实际写回响应里的完整 `LOCATION`；`ssdp:all` 现在能同时显示 `/dlna/description.xml` 和 `/dial/description.xml`，已刷新官方 sidecar 并验证运行态 JSON。
- [x] DLNA 设备描述新增 120px PNG 图标 `/dlna/icon-120.png`，严格控制端在图标预检时可获得更常见的大尺寸图标；本机控制端探针和诊断脚本均校验通过。
- [x] `scripts/dlna-diagnose.ps1` 默认跳过 Windows 同机 M-SEARCH 探针，避免诊断脚本本身扰动本机 UDP/HTTP 栈；需要主动 M-SEARCH 时改用 `dlna-field-test.ps1` 或显式传 `-RunMSearchProbe`。
- [x] DIAL 与 DLNA MediaRenderer 拆成独立稳定 UUID，DIAL SSDP / 描述使用 DIAL UUID，DLNA SSDP / 描述继续使用 DLNA UUID，避免严格控制端在 `ssdp:all` 下按同一 UUID 合并不同 `LOCATION` 后只保留 DIAL 描述。
- [x] 稳定 UUID 生成改为 RFC4122 v5 形态，显式设置 version / variant 位；当前 DLNA UDN 为 `476817b8-70c0-547d-ab23-a648fff0a908`，DIAL UDN 为 `d1fcd16d-0be1-5177-97b9-82f326ac9ef0`，避免严格控制端因 UUID variant 非标准而过滤设备。
- [x] DLNA 设备描述和 SSDP alive / `ssdp:all` 公告统一到 `MediaRenderer:2`，同时保留 `MediaRenderer:1` 定向 M-SEARCH 兼容响应，避免 v2 控制端拉描述后看到 v1 设备类型而过滤。
- [x] DLNA 核心服务描述、SSDP 和 SOAP 响应补齐 v2 兼容：AVTransport / RenderingControl / ConnectionManager 同时声明 v1/v2，`ssdp:all` 返回 v1/v2 服务目标，v2 `SOAPAction` 会返回 v2 命名空间，同时保留 v1 控制端兼容。
- [x] 2026-06-05 发现桌面壳仍在运行旧 AppData sidecar：旧进程 `/api/cast/compatibility` 返回 404，`/dlna/description.xml` 仍只有 v1 核心服务；停止旧桌面壳和 sidecar 后重新构建 release 桌面壳。
- [x] 2026-06-05 启动重新构建的 `caatv-desktop-shell.exe` 后，AppData sidecar 已刷新为 `caatv-server-fa9c124126a3e37d.exe`，`/api/cast/compatibility`、`MediaRenderer:2` 描述、v2 核心服务和诊断脚本均通过。
- [ ] 继续等待真实电视 / 控制端刷新后出现外部 `/dlna/description.xml`、DLNA SOAP 或 DIAL app HTTP；当前已证明 DIAL 和部分 `ssdp:all` 可到达，但尚未看到真实外部 DLNA HTTP。

- [x] 合并用户入口到 Tauri exe：把 Go server 作为内嵌 sidecar 资源释放运行，避免 release 目录外露第二个入口
- [x] Windows 桌面端内置服务无黑色 cmd 弹窗，并随 Tauri exe 启动 / 关闭（构建和启动 / 关闭联动已验证）
- [x] 修复 Tauri 桌面壳卡在启动页：重写损坏编码的 shell HTML/JS，并把就绪检测改为 Rust 命令避免 WebView 跨域 fetch 卡住
- [x] 汉化 Tauri 桌面壳：按钮、状态、开机自启、服务面板、诊断提示和 Rust 错误文案已切回中文并重新验证
- [x] 完成显示器专项控制：单屏休眠 / 唤醒、输入源切换、亮度 / 对比度 / 音量 / 通用 VCP 调节、独立控制接口和手机端 / Desktop 入口

> 详细的当前任务维护见 `todo-list.md`。这个文件保留整体里程碑和一期范围。

## 当前追加任务：DLNA 投屏搜不到

- [x] 定位 Windows 多网卡 / 虚拟网卡环境下 SSDP 发现容易只走默认出口的问题
- [x] 将 DLNA SSDP 监听与 alive / byebye 发送扩展为可用 IPv4 多播网卡优先，降低电视端搜不到 CAATV 的概率
- [x] M-SEARCH 响应按请求来源同网段选择 `LOCATION` Host URL，避免返回 Tailscale / loopback 等电视不可达地址
- [x] `LOCATION` 选择优先使用当前网卡 CIDR，非 /24 或特殊子网再回退到私网段启发式，避免真实 LAN 不在传统网段假设下时选错地址
- [x] 补充 SSDP 多 socket 写出和同网段 URL 选择测试，并把验证结果记录到 `result.md`
- [x] 构建并启动当前源码二进制，确认 Host API 显示 SSDP 网卡/IP，并抓到 CAATV SSDP alive 组播公告
- [x] 增强 DLNA 设备描述元数据（DMR-1.50 / presentationURL / modelDescription）并兼容常见 `MediaRenderer:2`、`AVTransport:2` 搜索目标，降低控制端拉取描述后过滤设备的概率
- [x] 新增 `scripts/dlna-diagnose.ps1` 一键诊断脚本，复用 Host API、DLNA 描述、SSDP alive 抓包和防火墙规则检查定位现场问题
- [x] 发现 `.caatv-verify` 临时验证二进制存在 Windows 防火墙入站 Block 规则；切回官方 Tauri sidecar 路径运行后已抓到 7 条 CAATV alive 公告
- [x] Windows SSDP socket 显式设置 `IP_MULTICAST_IF`、TTL 和 loopback，避免 alive 包仍按默认路由发到错误网卡
- [x] 修复 `prepare:sidecar` 在 Windows 上直接覆盖 `src-tauri\binaries` 目标 exe 时可能卡在链接/写出的问题：先在仓库临时目录构建，再复制替换
- [x] 扩展 `scripts/dlna-diagnose.ps1`，加入 M-SEARCH 探针和服务端最近 SSDP 搜索记录输出
- [x] 启动和手动重发改为 3 轮 SSDP alive burst，提高电视端临时丢包时发现 CAATV 的概率
- [x] Cast 兼容信息保留最近 12 条 SSDP 搜索记录，并在 Host / Desktop / 手机端报告和诊断脚本中展示，方便判断真实电视是否把 M-SEARCH 发到了主机
- [x] SSDP 响应写出错误计数字段 `responseErrors` 已以可构建方式重新加入；早期失败尝试保留在 `result.md` 作为 Windows Go 工具链不稳定记录
- [x] `ConnectionManager.GetProtocolInfo` 增补常见 DLNA profile entries（MP4 AVC / MP3 / AAC），降低控制端发现后按 SinkProtocolInfo 过滤掉设备的概率
- [x] 新增轻量 `GET /api/cast/compatibility`，诊断脚本不再依赖容易触发慢探测的 `/api/host`
- [x] `prepare:sidecar` 临时产物改到系统临时目录，避免输出到仓库临时目录时 Windows 偶发卡住
- [x] Cast 兼容信息新增 DLNA / DIAL HTTP 拉取记录，区分“控制端只发了 M-SEARCH”与“已经拉取描述但后续过滤”
- [x] SSDP 搜索记录新增响应 `LOCATION` 与写出错误数，便于确认是否返回了电视可达地址以及 UDP 响应是否写出失败
- [x] Windows SSDP socket 额外设置 `IP_UNICAST_IF`，让 M-SEARCH 单播响应也尽量从收到请求的网卡发出，而不只固定多播公告出口
- [x] SSDP 响应和公告补齐 `DATE`、`BOOTID.UPNP.ORG`、`CONFIGID.UPNP.ORG` 等兼容头，降低严格控制端丢弃响应的概率
- [x] `LOCATION` 选择补齐 100.64/10 Tailscale / CGNAT 场景：100.x 控制端返回 100.x Host URL，LAN 控制端仍返回 192.168.x URL
- [x] `scripts/dlna-diagnose.ps1` 防火墙检查区分已删除临时验证二进制的陈旧 Block 规则，避免误判当前官方 sidecar 被阻断
- [x] 源码层补齐按 HTTP Host / 来源选择 DLNA / DIAL 描述 `URLBase` 和设备本地服务 URL，避免 100.x 控制端拉到描述后被 192.x 服务地址误导
- [x] 通过 `-gcflags=all=-N -l` 构建并刷新官方 sidecar，验证 request-aware `URLBase` 在 100.x 和 192.x Host 下都正确；普通优化构建仍需后续恢复
- [x] 补齐 Microsoft `X_MS_MediaReceiverRegistrar` 服务公告、设备描述、SCPD、SOAP 授权响应和诊断脚本检查，兼容 Windows “投放到设备”和部分严格控制端预检
- [x] 主动 SSDP 扫描 `MediaRenderer` / `MediaServer` / `ssdp:all` / DIAL，当前局域网只收到本机 CAATV 回包，未发现外部 DLNA renderer 设备响应
- [x] 扩大最近 SSDP / DLNA HTTP 记录窗口并标记本机诊断流量 vs 外部控制端流量，三端兼容摘要、诊断脚本和 `/api/diagnostics` 均可直接显示外部搜索 / 外部 HTTP 数量
- [x] DLNA 描述补齐 `iconList` 和 `/dlna/icon.png`，诊断脚本会校验图标 HTTP，避免严格控制端在设备列表阶段因图标缺失降低兼容性
- [x] 2026-06-01 16:40 复跑 `scripts\dlna-diagnose.ps1`：SSDP、description、icon、ConnectionManager、Microsoft registrar 均通过，记录到 `result.md`
- [x] SSDP 兼容头继续补强：`CACHE-CONTROL` 提升到 `max-age=1800`，DLNA SSDP 包新增 `X_DLNADOC: DMR-1.50`，`SERVER` 改为更常见的 `UPnP/1.0` 形式
- [x] 最近 SSDP 搜索记录补充 `MAN` / `MX` / `User-Agent`，诊断脚本和三端报告可看到外部控制端来源；当前外部 DIAL 搜索来自 `Lark/109.0.5414.128...`
- [x] 手动重发 DLNA / DIAL 发现公告改为 500ms 内返回、后台继续发送，避免 Windows UDP 写包卡顿时拖挂 `/api/cast/compatibility/announce`
- [x] 清理孤儿 WebView2 后验证新 sidecar：`/api/cast/status`、`/api/cast/compatibility/announce` 和后续状态请求均能快速返回
- [x] 2026-06-01 17:29 复跑 `scripts\dlna-diagnose.ps1`：SSDP、description、icon、ConnectionManager、Microsoft registrar 均通过，抓到 8 个 alive target，其中 7 个 DLNA 包带 `X_DLNADOC=DMR-1.50`
- [x] 2026-06-01 17:31 观察到外部 `192.168.1.18` 拉取 `/dial/description.xml`，证明 DIAL SSDP 响应已能进入外部 HTTP 阶段
- [x] DLNA 设备描述改为 `URLBase` + `/dlna/...` 相对服务路径和图标路径，更贴近常见 UPnP / DLNA DMR 描述格式，同时保留按请求 Host 选择基址
- [x] `/api/diagnostics`、Host / Desktop / 手机兼容摘要和诊断脚本拆分 DLNA 与 DIAL 外部搜索 / HTTP 计数，避免把 DIAL 可发现误判成 DLNA 可发现
- [x] 2026-06-01 17:47 观察窗口显示 `DLNA 搜索/HTTP 外部 0/0，DIAL 搜索/HTTP 外部 8/0`，确认当前仍缺真实 DLNA 控制端流量
- [x] 诊断脚本新增服务端本机 MediaRenderer / Microsoft registrar 探针响应记录：即使 Windows 同机 UDP 收不到回包，也能确认服务端已匹配并写出响应、错误数为 0
- [x] README 补充 DLNA 搜不到排障说明：`DIAL 搜索` 或 `Lark/...` 只证明 DIAL 路线，不等于 DLNA MediaRenderer 控制端已发起发现
- [x] 新增 `scripts/dlna-controlpoint-probe.ps1` 外部控制端探针，可在另一台局域网 Windows 机器上发送 MediaRenderer / Microsoft registrar / `ssdp:all` M-SEARCH，并继续校验 DLNA 描述、SCPD 和 SOAP 预检
- [x] 本机 LAN 地址复跑外部控制端探针：收到 8 个 CAATV SSDP 响应，`/dlna/description.xml`、ConnectionManager 和 Microsoft registrar 校验通过，结果记录到 `result.md`
- [x] 新增 `scripts/dlna-watch.ps1` 主机侧观察窗口脚本，轮询外部 DLNA / DIAL SSDP 与 HTTP 新记录，方便一边打开电视/控制端投屏列表一边确认真实外部流量是否到达
- [x] `scripts/dlna-watch.ps1` 解析和短窗口验证通过；默认忽略历史记录后，8 秒窗口内没有新的外部 DLNA MediaRenderer 搜索或 DLNA HTTP/SOAP 证据
- [x] SSDP 针对 `MediaRenderer:2` / `AVTransport:2` 搜索改为返回匹配请求版本的 `ST` / `USN`，避免严格控制端因响应版本被降成 `:1` 而丢弃设备
- [x] `scripts/dlna-controlpoint-probe.ps1` 默认加入 `MediaRenderer:2` 和 `AVTransport:2` 探针，并显式检查匹配 v2 `ST` 响应；本机 LAN 探针收到 10 个 CAATV 响应，其中 v2 目标均通过
- [x] 刷新官方 sidecar 到包含 v2 SSDP 响应的构建，`/api/cast/status`、DLNA 描述、ConnectionManager、Microsoft registrar 和服务端 v2 搜索响应记录均通过
- [x] 删除本轮 `%TEMP%\caatv-ssdp-version-fast.exe` 临时构建产物，并让 `scripts/dlna-diagnose.ps1` 区分“阻断当前 sidecar”的防火墙规则和“只影响临时验证二进制”的陈旧规则
- [x] 修正外部 SSDP 计数：未匹配的非 DIAL 搜索（例如 `InternetGatewayDevice:1`）计入 `其他 SSDP 外部`，不再算作 DLNA 证据
- [x] 修正 `scripts/dlna-watch.ps1` 空历史处理，短窗口验证不再输出空白的伪外部 DLNA HTTP 记录
- [x] `/api/diagnostics` Windows 验收清单新增外部 DLNA / DIAL 分流摘要，最近 SSDP 搜索摘要显示 `ST=`，避免只看 `Lark/...` UA 时误判成 DLNA 搜索
- [x] 2026-06-01 19:09 重新构建并刷新官方 sidecar，最终本机 LAN 探针仍收到 10 个 CAATV SSDP 响应，v2 目标和 HTTP/SOAP 预检均通过
- [x] 2026-06-01 19:09 最终诊断显示 `DLNA=0; DIAL=8; OTHER=0`、外部 HTTP `DLNA=0; DIAL=0`；当前仍没有真实外部 DLNA MediaRenderer HTTP/SOAP
- [x] 新增 `scripts/dlna-firewall.ps1` 管理员防火墙 helper，显式维护当前 CAATV sidecar 的 TCP `4545`、SSDP UDP `1900` 入站和 SSDP UDP `1900` 出站 Allow 规则；普通权限会打印提升命令，不会修改系统规则
- [x] `scripts/dlna-diagnose.ps1` 防火墙段补充 `dlna-firewall.ps1` 提示；当前验证能识别官方 sidecar 路径，普通权限运行 helper 按预期提示需要管理员
- [x] 新增 `scripts/dlna-sniff.ps1` 原始 UDP 1900 抓包工具，现场可区分“电视/控制端没有发 M-SEARCH 到主机”“包到了但 CAATV 没记录”和“CAATV 记录到了但控制端没拉 HTTP”
- [x] `dlna-sniff.ps1` 与本机 `dlna-controlpoint-probe.ps1` 并发验证通过：raw 层抓到 8 条 DLNA targeted M-SEARCH 和 2 条 `ssdp:all`，服务端对照记录 10 条 DLNA/ALL 搜索
- [x] 新增 `scripts/dlna-field-test.ps1` 单命令现场测试，同时运行 raw SSDP sniff 和服务端 watch，输出 raw UDP、CAATV 记录、外部 HTTP 三段链路的 `Likely gap`
- [x] `dlna-field-test.ps1` 空窗口和本机探针模拟窗口验证通过：无刷新时 raw/server/http 均为 0；本机探针刷新时 rawDLNAOrAll=10、serverDLNA=10、externalDLNAHTTP=0，能明确定位到“已记录发现但未进入外部 DLNA HTTP”
- [x] `dlna-field-test.ps1` 细化 DIAL-only 决策：只看到 DIAL 时不再笼统判断组播/VLAN 问题，而是提示当前入口没有发送 DLNA MediaRenderer / `ssdp:all` 搜索，需要切到 DLNA / UPnP renderer 投屏入口
- [x] 源码层把 `/api/diagnostics` 兼容摘要从 `DLNA 搜索/HTTP` 拆为 `DLNA 定向/ssdp:all/HTTP`，避免把外部 `ssdp:all` 泛搜索误写成明确 DLNA MediaRenderer 定向搜索；测试断言已补充，后续通过 `go build -x` 成功刷新官方 sidecar 并验证运行态文案
- [x] 2026-06-01 19:36 真实外部流量显示 `192.168.1.18` 连续发送 `ssdp:all` 且 CAATV 返回 8 个响应，同时仍有 DIAL HTTP `/dial/description.xml`，但没有外部 `/dlna/description.xml` 或 DLNA SOAP
- [x] 2026-06-01 21:20 拆分 DIAL / DLNA UUID 并刷新官方 sidecar：`/dlna/description.xml` UDN 为 `476817b8-70c0-247d-eb23-a648fff0a908`，`/dial/description.xml` UDN 为 `d1fcd16d-0be1-e177-d7b9-82f326ac9ef0`，本机 SSDP 定向探针确认两类 USN / LOCATION 已分离
- [x] 2026-06-01 21:34 将稳定 UUID 修正为 RFC4122 v5 形态并刷新官方 sidecar：DLNA version=`5`、variant=`a`，DIAL version=`5`、variant=`9`；默认诊断验证描述、图标、ConnectionManager、Microsoft registrar 均通过
- [x] 2026-06-01 21:45 将 `/dlna/description.xml` 的 deviceType 和 SSDP alive / `ssdp:all` 最高设备版本统一为 `urn:schemas-upnp-org:device:MediaRenderer:2`，目标测试通过，官方 sidecar 已刷新；本机探针仍收到 10 个 CAATV 响应，v1/v2 MediaRenderer 均可匹配
- [x] 2026-06-01 21:57 补齐 AVTransport / RenderingControl / ConnectionManager v2 serviceType、SSDP 目标和 v2 SOAP namespace，官方 sidecar 已刷新；诊断捕获 11 个 alive target，本机控制点探针收到 12 个 CAATV SSDP 响应
- [x] 2026-06-05 排除旧桌面壳缓存干扰：运行中的 `%LOCALAPPDATA%` sidecar 仍是旧 hash，导致新 DLNA 改动只在仓库 sidecar 生效；重新 `cargo build --release` 桌面壳并启动后，当前运行 sidecar hash 更新，`/api/cast/compatibility` 和 v2 描述验证通过
- [ ] 用真实电视 / 控制端复核是否出现外部 `/dlna/description.xml`、`/dial/apps/CAATV` 或 SOAP HTTP 请求；当前日志已有外部 `/dial/description.xml`，但还没有外部 DLNA HTTP
- [ ] 在另一台局域网设备运行 `scripts/dlna-controlpoint-probe.ps1` 复核真实外部 DLNA 控制端侧能否收到 CAATV SSDP，并确认服务端出现外部 `/dlna/description.xml` 或 DLNA SOAP 请求；当前已有外部 DIAL HTTP，但还没有外部 DLNA HTTP

## 本轮目标

- [ ] 使用 Computer Use 做 CAATV 桌面端真机 UI 验证（当前阻塞：Computer Use native pipe path unavailable）
- [x] 完成显示器单独休眠、输入源切换、亮度调节和其他 DDC/CI 调节能力，并补齐测试与结果记录
- [x] 严格优化手机端整体入口交互：首屏放置高频入口、底部导航改为 5 个主入口 + 更多、命令面板改为移动端固定抽屉，减少为了找入口而上下滑动
- [x] 修复 Tauri 内置服务仅监听 127.0.0.1 导致局域网 Host 地址不可用
- [x] 修复 Host Console / Desktop 已配对设备状态徽标垂直居中对齐
- [x] 优化 Tauri 桌面端 UI，补齐打开 Web 端、Host/Cast 快捷入口、内嵌视图切换与诊断复制
- [x] 诊断 Windows Tauri 打包耗时来源，并记录可复现命令、耗时和优化建议
- [x] 打包并启动 Tauri 桌面壳，确认内置 sidecar 和桌面窗口可用
- [x] 打包当前 CAATV 项目并启动 release 服务，确认健康检查与访问入口可用
- [x] 修复手机端遥控器显示器控制：DDC/CI 检测不再误报主控权限，单屏亮度 / 电源动作会先探测能力并把 Windows `Access is denied` 归类为显示器或链路不支持
- [x] 从 PRD 抽出一期 MVP 闭环
- [x] 选择 `Go + 内嵌 H5/PWA + WebSocket`
- [x] 建立项目骨架与说明文档
- [x] 实现二维码配对
- [x] 实现单主控 WebSocket 会话（旧实现，已升级为多设备协同控制）
- [x] 实现 WebSocket 主控心跳与超时重连
- [x] 实现触摸板、点击、双击、滚动、拖拽锁定
- [x] 实现键盘文本输入与特殊键
- [x] 实现浏览器快捷控制
- [x] 实现媒体与音量控制
- [x] 实现系统动作二次确认
- [x] 实现启动器与 TV Mode 基础入口
- [x] 实现桌面 Host Console
- [x] 实现 Windows 托盘与开机自启
- [x] 实现 Tauri 非 Windows 平台开机自启不支持状态提示
- [x] 实现 Tauri sidecar 状态面板与手动重启
- [x] 实现 Tauri 桌面壳复用已有本地服务
- [x] 实现 Tauri 桌面壳本地服务健康检查与自动恢复
- [x] 实现 mDNS / Bonjour 自动发现
- [x] 实现 Bonjour / mDNS goodbye 离线公告
- [x] 实现多手机抢占时的桌面确认流程
- [x] 实现自定义面板与宏命令
- [x] 实现定时关机 / 取消与状态展示
- [x] 实现定时重启
- [x] 实现已配对设备管理 UI
- [x] 实现手机端历史主机列表
- [x] 实现 Wake-on-LAN 基础目标管理与发包
- [x] 实现轻量文件传输
- [x] 手机端多文件 / 文件夹上传改为每批最多 12 个文件提交，减少大文件夹连续请求并保留相对路径
- [x] 手机端文件传输支持选择文件夹上传，并在服务端保留安全清理后的相对路径
- [x] 手机端 / Host / Desktop 文件列表支持按相对目录筛选浏览，文件夹上传后可按目录缩小范围
- [x] 手机端 / Host / Desktop 文件列表新增目录导航条，可从全部、根目录和父级路径逐层浏览文件夹上传内容
- [x] 手机端 / Host / Desktop 已上传文件支持把选中文件移动到指定相对目录，移动后目录筛选与 ZIP 导出使用新路径
- [x] 实现已上传文件重命名，手机端 / Host / Desktop 与快速指令均可触达，并同步 Cast 当前播放、待播、最近和收藏标题
- [x] 已上传文件支持一键清空，手机端 / Host / Desktop 均可触达，并复用当前投屏、待播、最近和收藏清理逻辑
- [x] 已上传文件支持复制下载链接，手机端文件面板、快速指令、Host Console 与 Desktop 均可触达
- [x] 已上传文件支持复制选中下载链接，手机端 / Host / Desktop 均可一次复制多条链接
- [x] 已上传文件支持选中文件打包下载 ZIP，手机端 / Host / Desktop 均可触达，并保留文件夹上传相对路径
- [x] 已上传文件支持按文件名 / 上传人查找，并按视频 / 音频 / 其它类型过滤，手机端 / Host / Desktop 均可触达
- [x] 已上传文件支持最新 / 最旧 / 名称 / 大小排序，手机端 / Host / Desktop 均可触达
- [x] 已上传文件支持勾选后批量删除，手机端 / Host / Desktop 均可触达，并复用本地媒体引用清理
- [x] 已上传文件支持按当前筛选结果一键全选和取消选择，提升批量删除多文件时的可操作性
- [x] 手机端已上传音视频支持勾选后批量投屏、加入待播或收藏，方便目录筛选后连续播放
- [x] Host Console 与 Desktop 文件面板补齐已上传音视频投屏、待播、收藏和选中批量媒体动作
- [x] 实现手机端文件上传前选择摘要与超限预提示
- [x] 实现低频画面预览
- [x] 实现陀螺仪空鼠 H5 实验模式
- [x] 实现剪贴板投递与本机常用文本片段
- [x] 实现前台场景识别与手机端面板建议
- [x] 实现 Desktop / Cast 大屏 OSD 状态提示
- [x] 实现手机端 Flow Dock 自定义，并支持固定最近推荐、E 显示器、启动器、TV Mode、宏和投屏内容
- [x] 实现手机端主屏快捷操作条自定义
- [x] 启动入口、宏命令、投屏收藏、最近投屏和本地媒体卡片支持一键固定到 Flow Dock / 主屏快捷操作条
- [x] 宏命令动作库补齐 E 屏识别 / 移屏 / DDC/CI 亮度 / 单屏电源步骤
- [x] 宏命令动作库补齐投屏播控 / 停止 / 下一条 / 移到指定 E 屏 / 投屏收藏 / 最近投屏步骤
- [x] 主屏快捷操作条候选扩展到最近推荐、E 显示器下一屏 / 预览 / DDC / 亮度 / 电源、投屏下一条、TV Mode、启动器、宏命令和投屏内容
- [x] Flow Dock / 主屏快捷操作条候选补齐复制 E 屏映射，现场核对 E2 可固定为一键动作
- [x] 优化触控板轻点容错和启动器 / TV Mode 磁贴
- [x] 优化手机端启动器展示：移动端单列主动作，新增 / 编辑 / 排序收进可展开管理区
- [x] Desktop 大屏主页启动器 / TV Mode 改为整卡可点磁贴
- [x] 实现触控板轻点发送后的本地反馈
- [x] 点击类指针动作新增 HTTP 备用通道，主控 WebSocket 短暂未就绪时单击 / 双击仍可发送
- [x] 实现启动分类智能动作按最近 TV Mode / 启动器动态前置
- [x] 实现显示器预览屏就地识别入口
- [x] 实现手机端 / Host Console / Desktop 一键识别全部 E 屏
- [x] 实现手机端 / Host Console / Desktop 复制 E 屏映射，快速确认 E2 等编号、坐标、预览和投屏目标
- [x] 手机端显示器分组新增 E 屏核对条，减少确认 E2 时在拓扑图和大卡片之间来回扫视
- [x] 实现当前应用一键移动到下一显示器
- [x] 实现 TV Mode 启动后自动切到视频遥控布局
- [x] 实现 Cast handoff 到指定显示器
- [x] 实现手机端启动器配置管理
- [x] 实现手机端启动器排序管理
- [x] 实现启动器联动 TV Mode 配置
- [x] 实现 B 站 / 视频网站快捷控制分组
- [x] 实现手机端语音短指令 H5 渐进增强
- [x] 语音短指令补齐投屏下一条、投屏收藏 / 最近投屏 / 加入待播、启动器 / TV Mode / 宏命令直达、当前应用下一屏、复制 E 屏映射和 E 屏专项控制
- [x] 实现当前遥控入口复制 / 分享 / 固定到首屏 / 固定到快捷，快速指令和语音可复用当前面板深链接
- [x] 实现手机端辅助功能模式 H5 渐进增强
- [x] 实现手机端可关闭触感反馈
- [x] 实现手机端防息屏 Screen Wake Lock 渐进增强
- [x] 实现 Desktop / Cast 媒体与音量 OSD 状态条
- [x] 实现 PWA 分享链接快速投屏入口
- [x] 实现 PWA 分享本地音视频文件并自动上传投屏，多文件分享会首个投屏、其余加入待播
- [x] 实现 Host 级投屏待播队列、手动下一条与自动下一条
- [x] 实现 Host 级投屏待播队列手动排序
- [x] 实现 Host 级投屏待播队列一键清空
- [x] 实现 Host 级最近投屏与手机端重投入口
- [x] 实现 Host 级最近投屏删除与清空
- [x] 实现 Host 级投屏收藏与手机端常用投屏入口
- [x] 实现投屏开始自动拉起 `/cast` 接收页与空闲 presence 去重
- [x] 实现投屏前选择接收显示器
- [x] 实现 Host Console 本机运行日志查看
- [x] 实现服务启动致命错误同步 stderr 诊断
- [x] 实现临睡模式组合动作与内置宏
- [x] 实现上传音视频本地内容投屏与待播
- [x] 实现上传媒体投屏端点 HEAD 与 HTTP Range 支持
- [x] 已上传音视频可收藏为轻量本地媒体入口，并从收藏 / 快速指令 / 主屏快捷条重投
- [x] 删除已上传媒体时后端统一停止对应当前投屏，并清理待播、最近投屏和本地媒体收藏，避免 Host / Desktop 删除后残留失效入口
- [x] 清空已上传文件时复用本地媒体投屏引用清理，避免批量删除后残留失效入口
- [x] 勾选批量删除已上传文件时复用本地媒体投屏引用清理，避免部分删除后残留失效入口
- [x] 实现投屏链接解析与手机端粘贴 / 解析入口
- [x] 实现 CAATV Cast 接收页心跳与媒体接收页关闭检测
- [x] 实现投屏链接多候选解析与手机端候选源选择
- [x] 实现网页投屏外部打开降级
- [x] 实现桌面浏览器来源上报与手机端候选投屏入口
- [x] 实现 Host Console 投屏助手书签按钮与复制脚本入口
- [x] 实现 Host Console 投屏助手优先使用本机 loopback 地址
- [x] 实现 Host Console 投屏助手加载失败后自动尝试备用 Host 地址
- [x] 实现浏览器投屏助手上报 / 命令轮询端点失败后自动切换备用 Host 地址
- [x] 实现独立浏览器投屏助手脚本
- [x] 实现浏览器投屏助手播放器状态与更多媒体候选提取
- [x] 实现浏览器投屏助手首次上报失败后的持续重试
- [x] 实现 Bilibili 分 P / 剧集、YouTube 播放列表和常见视频站可见剧集网页候选解析与浏览器助手采集
- [x] 实现浏览器投屏助手 SPA 页面切换后的候选自动刷新
- [x] 实现浏览器投屏助手命令桥与播放器状态周期回报
- [x] 实现浏览器投屏助手命令桥页面级键盘降级
- [x] 实现 DLNA / UPnP 基础事件订阅
- [x] 实现 Cast 接收页状态变化触发 DLNA AVTransport 事件
- [x] 实现 DLNA / UPnP 常见查询动作基础响应
- [x] 实现 DLNA SCPD 常用动作参数表
- [x] 实现 DLNA RenderingControl 有状态音量 / 静音控制
- [x] 实现 DLNA AVTransport 下一条队列控制
- [x] 实现 DLNA Seek 兼容 `X_DLNA_SeekTime` / `npt=` 目标格式
- [x] 实现 Cast / DLNA 上一条已播历史
- [x] 实现 DLNA AVTransport 能力查询与基础 DIDL 元数据
- [x] 实现 DLNA DIDL 元数据具体 `protocolInfo`
- [x] 实现 DLNA ConnectionManager 与 GetProtocolInfo
- [x] 实现 DLNA SSDP 主动 alive 广播
- [x] 实现手机端手动重发 DLNA SSDP 发现公告
- [x] 实现 Host Console 复制 DLNA / DIAL 兼容摘要与重发发现公告
- [x] 实现手机端投屏发起区兼容边界状态条
- [x] 实现 DLNA SSDP `ssdp:all` 多目标发现响应
- [x] 实现 DLNA SSDP `ssdp:byebye` 退出公告与发现服务关闭
- [x] 实现 Bonjour / mDNS goodbye 离线公告
- [x] 实现 DIAL 轻量发现与 CAATV app 启停入口
- [x] 优化显示器卡片操作分层并为指定 E 屏关闭补齐按住确认
- [x] 当前应用移屏后立即同步手机端所在 E 屏，连续“下一屏”按新位置轮转
- [x] 实现 Host 级显示器备注，让 E1 / E2 可保存客厅电视等别名
- [x] 显示器备注同时绑定枚举编号、设备名和 MonitorID，降低重排后串名风险
- [x] Host Console 可直接编辑 / 清除显示器备注，方便桌面侧核对 E 屏
- [x] Host Console 显示器条目可直接预览和识别某块 E 屏，也可一键识别全部 E 屏
- [x] Host Console 显示器条目可直接把当前应用移到指定 E 屏
- [x] Host Console 显示器条目可检测并控制指定 E 屏 DDC/CI 亮度和电源
- [x] 快速指令、投屏目标和 handoff 反馈优先显示显示器备注
- [x] Desktop 大屏主页可识别、预览和移当前应用到指定 E 屏
- [x] Desktop 大屏主页可检测并控制指定 E 屏 DDC/CI 亮度和电源
- [x] 手机端投屏目标切换后立即同步所有相关显示器状态
- [x] 手机端区分默认投屏目标与当前投屏所在屏
- [x] 手机端待播队列条目可在排队后改投到自动 / 指定 E 屏
- [x] 手机端连续投屏在未设置默认目标时继承当前投屏所在屏
- [x] 手机端投屏收藏条目可直接改投到自动 / 指定 E 屏
- [x] 手机端最近投屏条目可直接改投到自动 / 指定 E 屏
- [x] 快速指令可搜索投屏收藏、最近投屏、待播队列、链接解析候选和桌面浏览器候选
- [x] 快速指令可搜索并执行 WOL 唤醒目标，也可保存 / 复制本机网卡唤醒信息
- [x] 快速指令可搜索投屏兼容排障动作，包括查看兼容状态、刷新、重发发现、复制兼容摘要、复制诊断报告和复制 Windows 验收清单
- [x] 快速指令可搜索已上传文件，支持直接投屏音视频、加入待播、打开下载或复制下载链接
- [x] 快速指令可搜索本机成员配置，支持一键启用、跳到保存当前配置、复制备份或打开导入
- [x] 实现 Host 配置备份与粘贴导入，Host Console、Desktop 和手机快速指令可复制 / 合并启动器、TV Mode、宏命令、WOL、投屏收藏 / 最近投屏和显示器备注且不包含配对 token
- [x] Host 配置备份导入新增 dry-run 预检，三端会先展示将合并的配置数量并确认后再写入
- [x] Host Console 和 Desktop 配置导入区新增页面内预检结果，持续展示来源、合并数量和错误状态
- [x] 手机设置页新增 Host 配置备份 / 迁移入口，支持复制、粘贴、页面内预检和按住确认导入
- [x] 手机设置页将 Host 配置备份 / 迁移拆成独立迁移分组，快速指令导入会打开同一页面内预检状态
- [x] 实现结构化诊断报告 `/api/diagnostics`，同时返回后端生成的 `validationChecklist` 现场验收清单
- [x] Host Console 与手机端可复制现场诊断报告，覆盖显示器 / DDC/CI / 投屏 / DLNA / DIAL / Bonjour / WOL / 日志状态
- [x] Desktop 大屏主页可运行真机自检、复制诊断报告、复制 DLNA / DIAL 兼容摘要并重发发现公告
- [x] Host Console 与 Desktop 可复制 Windows 现场验收清单，覆盖桌面壳、托盘、自启、E 屏、DDC/CI、投屏、DLNA / DIAL 和 WOL
- [x] 手机端投屏兼容卡与快速指令可复制 Windows 现场验收清单
- [x] Windows 现场验收清单补齐 Host 配置备份预检导入、token 排除、复制 E 屏映射、E 屏核对条和快捷入口固定核对项
- [x] 手机端投屏兼容卡操作区适配窄屏，状态独占一行，刷新 / 复制 / 报告 / 验收等按钮等宽排列
- [x] 手机端横屏遥控布局补齐短高度驾驶舱：左侧保留当前遥控模式，右侧并排展示视频遥控、睡前方案和场景动作
- [x] 手机端、Host Console 与 Desktop 支持从本机网卡建议一键保存 / 复制 Wake-on-LAN 唤醒信息
- [x] `castCompatibility` 新增结构化技术路线摘要，兼容报告可解释 CAATV Cast、浏览器助手、DLNA 和 DIAL 的用途与边界
- [x] `/api/diagnostics` 诊断报告与 Windows 现场验收清单同步输出投屏技术路线和边界
- [x] 手机端投屏兼容卡、Host Console 与 Desktop 自检列表可直接展开投屏技术路线状态，无需先复制报告
- [x] `/api/diagnostics` 的结构化 `checks` 同步返回每条投屏技术路线，运行完整自检后路线项不会从 Host / Desktop 列表消失

## 一期已落地范围

### 连接

- [x] 局域网 HTTP 服务
- [x] 配对码
- [x] 二维码访问入口
- [x] 手机端本地保存 token
- [x] WebSocket 主控会话（旧实现，已升级为多设备协同控制）
- [x] WebSocket 主控心跳与超时重连

### 遥控

- [x] 相对位移触摸板
- [x] 单击 / 双击 / 右键
- [x] 双指滚动
- [x] 拖拽锁定
- [x] 文本输入
- [x] 常用键与组合键
- [x] 浏览器快捷键
- [x] 音量 / 媒体控制
- [x] 显示桌面 / 任务切换

### 场景化面板

- [x] 通用桌面
- [x] 键盘面板
- [x] 浏览器面板
- [x] 视频 / 媒体面板
- [x] 文件传输面板
- [x] 文件上传前选择摘要与超限预提示
- [x] 启动器 / TV Mode 面板
- [x] 系统 / 设置面板
- [x] 低频画面预览
- [x] 陀螺仪空鼠 H5 实验模式
- [x] 剪贴板投递与本机常用文本片段
- [x] 前台场景识别与手机端面板建议
- [x] 大屏 OSD 状态提示
- [x] Flow Dock 自定义与动态高频入口
- [x] 主屏快捷操作条自定义
- [x] 快捷操作条动态候选：最近推荐、E 显示器、TV Mode、启动器、宏命令、投屏收藏和最近投屏
- [x] 触控板轻点容错与启动磁贴优化
- [x] TV Mode 自动切到视频遥控布局
- [x] Cast handoff 到指定显示器
- [x] 手机端启动器配置管理
- [x] 手机端启动器排序管理
- [x] 启动器联动 TV Mode 配置
- [x] B 站 / 视频网站快捷控制分组
- [x] 语音短指令 H5 渐进增强
- [x] 辅助功能模式 H5 渐进增强
- [x] 可关闭触感反馈
- [x] 手机端防息屏渐进增强
- [x] 媒体 / 音量 OSD 状态条
- [x] PWA 分享链接快速投屏入口
- [x] PWA 分享本地音视频文件并自动上传投屏，多文件分享会首个投屏、其余加入待播
- [x] Host 级投屏待播队列、手动下一条与自动下一条
- [x] Host 级投屏收藏与手机端常用投屏入口
- [x] 投屏开始自动拉起 `/cast` 接收页与空闲 presence 去重
- [x] Host Console 本机运行日志查看
- [x] 服务启动致命错误同步 stderr 诊断
- [x] Tauri sidecar 状态面板与手动重启
- [x] Tauri 桌面壳复用已有本地服务
- [x] Tauri 桌面壳本地服务健康检查与自动恢复
- [x] 临睡模式组合动作与内置宏
- [x] 上传音视频本地内容投屏与待播
- [x] 投屏链接解析与手机端粘贴 / 解析入口
- [x] CAATV Cast 接收页心跳与媒体接收页关闭检测
- [x] 投屏链接多候选解析与手机端候选源选择
- [x] 网页投屏外部打开降级
- [x] 桌面浏览器来源上报与手机端候选投屏入口
- [x] Host Console 投屏助手书签按钮与复制脚本入口
- [x] 独立浏览器投屏助手脚本
- [x] 浏览器投屏助手播放器状态与更多媒体候选提取
- [x] 浏览器投屏助手命令桥与播放器状态周期回报
- [x] DLNA / UPnP 基础事件订阅
- [x] DLNA / UPnP 常见查询动作基础响应
- [x] DLNA RenderingControl 有状态音量 / 静音控制
- [x] DLNA AVTransport 下一条队列控制
- [x] DLNA AVTransport 能力查询与基础 DIDL 元数据
- [x] DLNA ConnectionManager 与 GetProtocolInfo
- [x] DLNA SSDP 主动 alive 广播
- [x] 手机端手动重发 DLNA SSDP 发现公告
- [x] DIAL 轻量发现与 CAATV app 启停入口

### 安全

- [x] 高风险动作统一确认
- [x] 默认局域网访问
- [x] 单主控限制（旧策略，已由多设备无抢占协同控制取代）
- [x] 多个已配对设备同时保持 WebSocket / HTTP 控制，新设备加入不抢占旧设备

## 明确延期

- [ ] 蓝牙
- [ ] 外网远控
- [x] 陀螺仪空鼠 H5 实验模式
- [ ] 连续远程桌面串流
- [ ] 原生移动端直发 Wake-on-LAN

## 2026-08-29 多设备无抢占协同控制

- [x] 将单一 `activeToken` 主控租约改为按设备 token 维护独立在线连接数和标签。
- [x] 多个已配对设备同时通过 HTTP 发送动作，不再返回主控占用 `409`。
- [x] 多个已配对设备同时保持 WebSocket；新设备加入不发送 `control_lost`、不断开旧设备。
- [x] Host Console / Desktop 同时标记所有在线控制设备，并移除接管审批界面。
- [x] 保留旧接管 API 为无操作兼容端点，避免旧 PWA 缓存调用时报错或触发抢占。
- [x] 增加双设备 HTTP / WebSocket 自动化回归并在正式安装版做真实双连接验收。
- [x] 修复 Windows 下投屏队列以 `UnixNano()` 生成 ID 时的碰撞，改为随机 64-bit ID。
- [x] 构建 NSIS、覆盖安装并启动正式桌面端。

## 2026-08-29 投屏后自动全屏

- [x] mpv 投屏启动参数增加 `--fullscreen=yes`。
- [x] HTML5 Cast 接收页通过 TV Mode 启动并自动发送 F11。
- [x] 普通网页投屏通过 TV Mode 启动并自动发送 F11。
- [x] 更新投屏 / 宏测试记录器，明确断言 `cast-receiver:f11` 与 `cast-external:f11`。
- [x] 全量回归、NSIS 构建、覆盖安装和正式 FCast → mpv 实播验证。
## 2026-08-29 手机 Bilibili / 抖音投屏兼容

- [x] 修复 Cast 兼容面板 `externalDLNASearches is not defined` 运行时异常
- [x] 根据手机 `Platinum/1.0.5.13` 现场请求确认：SSDP 与描述拉取已通，失败点在控制端兼容筛选 / 哔哩必连能力缺失
- [x] 将设备描述收敛为手机 App 兼容性最高的标准 `MediaRenderer:1`，去掉重复 v2 service 声明
- [x] 增加哔哩必连 NirvanaControl 服务描述、SOAP 预检与 NVA/1.0 长连接握手
- [x] 增加 NVA 二进制播放、暂停、恢复、拖动、音量与停止命令，并支持 Bilibili TV 取流
- [x] 增加 NVA listener / frame codec / 服务描述与直链播放自动化测试
- [x] 重新构建 NSIS、覆盖安装并启动正式桌面端
- [ ] 用真实手机分别复核 Bilibili 与抖音设备列表、下发播放与电脑端出画
- [x] 参照 Macast / FCast：以 mpv 为媒体投屏主内核（HTML5 降级），实现 FCast v3 TCP 46899、mDNS、播控和多发送端状态同步，并完成 Windows 重装运行验证。

## 2026-08-29 PlayBridge 式桌面 / 手机交互重构

- [x] 研究 PlayBridge 的桌面目的地、动态 Now Playing、手机接收器选择和 Context / D-pad / Touchpad / Keyboard 遥控模型。
- [x] 审计现有界面：桌面首页混入运维控制台；手机存在顶栏模式、上下文建议、快捷区、底栏和正文面板五套互相冲突的导航。
- [x] 确定新信息架构：桌面只保留接收、正在播放、媒体库、设备和设置；Host Console 继续承载高级运维。
- [x] 确定手机四入口：首页、遥控、投屏、更多；投屏开始时仅在状态上升沿跳回正在播放，不持续抢走用户当前页面。
- [x] 重写桌面接收器界面与交互。
- [x] 重写手机配对、首页、上下文遥控、投屏和更多界面。
- [x] 完成桌面与手机响应式浏览器可视化验收。
- [x] 完成 Go / 前端静态检查、NSIS 覆盖安装并启动正式桌面端。
- [x] 将重构依据、复现命令、验收结果和耗时写入 result.md / exp。

## 2026-08-29 原生移动 App 与自动发现

- [x] 对齐 PlayBridge 的接收器 chip、mDNS 自动发现、首次配对和已配对自动重连模型。
- [x] 定义 CAATV Mobile discovery contract：`_caatv._tcp` + stable receiver ID + remote/api/path/version TXT。
- [x] 实现 Android App：NsdManager、Wi-Fi multicast、发现列表、手动地址、记住设备、自动重连和 WebView 文件选择。
- [x] 实现 iOS App：Bonjour、Local Network 权限、发现列表、手动地址、记住设备、自动重连和 WKWebView bridge。
- [x] 手机 V2 接收器 chip 调用原生设备选择器，浏览器模式继续进入“更多”。
- [x] 增加发现协议回归、Android 静态校验和 iOS project 生成配置校验。
- [x] 更新 README、`mobile/README.md`、架构记录和 `result.md`，重新安装启动桌面端并提交代码。
- [ ] 在 Android 8+ 真机与 iOS 16+ 真机完成权限弹窗、Bonjour 发现、手动连接、上传文件和冷启动自动重连验收；当前 Windows 主机没有 Android / iOS 构建工具链。

## 2026-08-29 移动端 UI 去 AI 化

- [x] 联网筛选 Codex 设计技能并安装 `ui-ux-pro-max`，生成后人工校准 CAATV Mobile 设计系统。
- [x] 用 390×844 真实页面定位紫色渐变、超大标题、悬浮胶囊导航、卡片堆叠、英文 overline 和解释性文案等 AI 痕迹。
- [x] 重构 Remote V2 为中性系统色、紧凑播放控制、平面分组、贴底导航和统一 SVG 图标。
- [x] iOS 设备选择器改为原生 NavigationStack / List / Section；Android 改为中性设备列表、48dp 控件和 ripple 反馈。
- [x] 完成 375px / 横屏 / reduced-motion / 触控尺寸检查、全量回归、正式重装、结果记录与提交。

## 2026-08-29 方向键与原色调修正

- [x] 在正式安装版 390×844 复现九宫格方向键，确认问题是五个独立方块缺少实体遥控器整体感。
- [x] 保留 CAATV 原黑灰底、蓝色主操作、绿色连接状态，不引入紫色或渐变。
- [x] 将方向键重构为连续圆形控制盘，中心 OK 独立突出，四向使用统一 SVG chevron。
- [x] 为五个方向补齐中文无障碍名称，并保持每个触控区至少 64px。
- [x] 增加短屏收缩规则，在 320×568 完整显示控制盘且不被底栏遮挡。
- [x] 升级 PWA 缓存至 v36，完成 contract、Go 回归、NSIS 构建、覆盖安装和安装版验收。

## 2026-08-29 手机常用屏幕 / 浏览器 / 多内容控制

- [x] 在手机“智能”遥控中展示当前窗口可移动到的其他显示器。
- [x] 增加扩展、复制、仅电脑、仅外接四种 Windows 投影模式，并提供执行中禁用和成功反馈。
- [x] 浏览器控制补齐后退、刷新、前进、上一标签、新标签、下一标签、关闭标签、恢复标签和全屏。
- [x] 修复 Remote V2 使用错误的 `processName` 字段导致浏览器场景识别不稳定。
- [x] 增加浏览器 / 应用的上一项、播放暂停、下一项、音量和静音系统媒体控制。
- [x] 将 CAATV 待播队列接入遥控页，支持从多个内容中直接切换播放。
- [x] 长网页标题限制为两行，完成 390×844 / 320×568 安装版验收。
- [x] 升级 PWA 缓存至 v38，完成全量回归、NSIS 构建、覆盖安装和提交。

## 2026-08-29 桌面原黑色恢复与当前播放控制

- [x] 桌面接收器从紫色渐变恢复为 CAATV 原有黑灰底、蓝色主操作、绿色在线状态。
- [x] 桌面首页降低超大标题和圆角强度，改为平面分组并保留接收器、配对和 TV Mode 主任务。
- [x] 桌面与手机智能遥控识别前台 Bilibili、YouTube、抖音和 Netflix 为“当前播放”，不再只显示普通浏览器控制。
- [x] 当前播放提供快退 10 秒、播放暂停、快进 10 秒和播放器全屏；Bilibili 额外提供弹幕、上一集、下一集和网页全屏。
- [x] 保留 CAATV 投屏会话的进度、待播队列、切换内容和投屏全屏控制，不与前台视频网站控制混淆。
- [x] 升级 Remote / Desktop / Service Worker 指纹至 v39，增加前端 contract、JS 语法和视频快捷键回归。
- [x] 完成 1440×900 桌面、390×844 / 375×812 手机、812×375 横屏验收，覆盖安装并启动正式桌面端。

## 2026-08-29 当前播放记忆与一键跨屏播放

- [x] 增加服务端当前播放观察器，持续记住最近的 Bilibili / 视频网站或本地播放器窗口，不再只依赖请求瞬间的前台窗口。
- [x] Windows 按 PID、标题和窗口类精确定位播放窗口；Desktop / Host 获得焦点后仍能把动作送回原播放器。
- [x] 视频动作使用独立 `video` 类型，快进、暂停、弹幕、选集和全屏不会误发给 CAATV 桌面壳。
- [x] 增加 `present_display` 场景动作：视频网站 / 本地播放器一键移到目标屏并进入合适的全屏模式。
- [x] 手机视频场景将普通“移到 E2”收敛成“投到 E2”；桌面当前播放卡和 Host Web 使用同一后端动作。
- [x] 修复 Host Web 1440px 下局域网唤醒表单导致的横向溢出。
- [x] 升级 Remote / Desktop / Host / Service Worker 指纹至 v41，完成全量回归、正式构建、覆盖安装与三端验收。

## 2026-08-29 Windows 系统媒体会话与多来源控制

- [x] 接入 Windows GSMTC，枚举浏览器、PlayBridge、音乐播放器等真实后台媒体会话。
- [x] 支持按会话独立执行播放 / 暂停、上一首、下一首、快退和快进，不再只向前台浏览器发送媒体键。
- [x] 手机仅在多于一个会话时展示“播放来源”，选择后上下文控制绑定该来源；单来源继续保持精简。
- [x] Desktop V2 与 Host Web 增加紧凑系统媒体列表和独立控制，保留 Bilibili 前台视频的快进、弹幕和播放器全屏能力。
- [x] 修复 Windows PowerShell 输出编码导致中文媒体标题乱码，并增加 UTF-8 contract 回归。
- [x] 升级三端静态资源与 Service Worker 至 v42，完成 390×844、812×375、1440×900 响应式验收。
- [x] 完成全量回归、NSIS 构建、覆盖安装和安装版双媒体会话只读验收。
- [x] 浏览器助手上报倍速、字幕和清晰度状态，并将现有快捷动作做成上下文控件。
- [x] 接入 Windows Core Audio 每应用音量，让多媒体来源可分别调音量而非调系统总音量。
- [x] 增加按站点固定目标屏幕与自动全屏规则，减少重复移屏操作。

## 2026-08-29 网页播放器精确控制与播放设置

- [x] 为每个浏览器助手标签生成并持久化独立 `pageId`，命令带目标页标识。
- [x] 浏览器助手上报当前倍速、页面静音、字幕可用 / 开关、清晰度可用 / 当前标签。
- [x] 增加页面级速度减、恢复 1×、速度加、静音、字幕切换和清晰度菜单动作。
- [x] 手机当前播放卡使用折叠“播放设置”，保持快进、播放和全屏等高频动作常驻。
- [x] Desktop 当前播放与 Host Web 投屏助手接入同一套折叠设置，并保留展开状态。
- [x] 用两个真实浏览器标签验证命令隔离：只改变目标页倍速和字幕状态。
- [x] 升级三端资源与 Service Worker 至 v43，完成全量回归、响应式验收、正式构建和覆盖安装。
- [x] 将服务器的单一最近浏览器来源升级为多标签来源列表，支持直接选择某个已连接网页。
- [x] 增加按站点记忆的默认倍速、字幕、目标屏幕和自动全屏规则。

## 2026-08-29 多网页来源与三端精确播放控制

- [x] 服务端按 `pageId` 保存浏览器助手来源，自动淘汰超过 20 秒未上报的标签，并保留最多 12 个活跃来源。
- [x] `/api/bootstrap` 与 Host API 同时返回兼容的最近来源和完整 `browserSources` 列表。
- [x] 播放、快进、选集、全屏、倍速、字幕和清晰度命令按目标标签独立路由，不会被另一个网页抢占。
- [x] 手机端在多个网页活跃时显示紧凑来源选择器；选中标签后当前播放卡及其全部动作绑定该 `pageId`。
- [x] 桌面接收器恢复黑色风格并显示每个已连接网页，提供独立快退、播放暂停、快进和折叠播放设置。
- [x] Host Console 同时展示多个网页助手来源及其独立设置，不再只显示最后一个标签。
- [x] 完成双网页来源三端可视化、Go / JS / 移动端 contract 全量回归、NSIS 覆盖安装与正式运行验证。
- [x] 增加按站点保存的默认倍速、字幕、目标显示器和自动全屏规则。
- [x] 接入 Windows Core Audio 每应用音量，让不同媒体来源可独立调音量。

## 2026-08-29 按站点记住播放习惯

- [x] 增加持久化 `playbackRules`：站点、默认倍速、字幕策略、目标显示器、自动全屏和更新时间。
- [x] 手机、Desktop V2、Host Console 都在现有“播放设置”内提供折叠规则编辑，不增加首页常驻入口。
- [x] 浏览器助手每次上报后读取匹配规则，自动恢复该站点的倍速和字幕开关。
- [x] Windows 仅在页面标题与播放窗口精确匹配时自动移到目标显示器并进入播放器全屏，匹配失败时不控制其他窗口。
- [x] 规则支持新增、更新、清除、Host 配置备份 / 导入，并同步出现在 Bootstrap / Host API。
- [x] 完成实际保存反馈、助手 1.75× 自动恢复、375px Host、桌面黑色主题与双来源规则面板可视化验收。
- [x] 升级三端资源与 Service Worker 至 v47，完成全量回归、NSIS 覆盖安装与正式运行验证。
- [x] 实现 Windows Core Audio 每应用音量，并在多个媒体会话旁提供独立静音 / 音量。
- [x] 增加最近自动执行记录，解释“为什么刚才自动移屏 / 全屏 / 调整倍速或字幕”，并保留部分失败；跨规则冲突优先级仍列入后续增强。

## 2026-08-29 多内容独立音量（v48）

- [x] 使用 Core Audio 枚举默认播放设备的音频会话，并通过 GSMTC 会话应用标识、进程名和 PID 关联真实播放器。
- [x] 新增原生应用精确音量与静音动作；PlayBridge、Chrome、Spotify 等来源互不抢占系统总音量。
- [x] 浏览器助手新增精确 `set_volume`，可按 `pageId` 调整单个 Bilibili / 抖音等网页媒体元素，不影响其他标签页。
- [x] 手机、Desktop V2 和 Host Console 在来源卡片中使用同一套紧凑音量条，并明确区分“网页音量”与“应用音量”。
- [x] 保持 CAATV 原有黑灰蓝视觉；完成 375×812 手机、375×812 Host、1280×900 Desktop 的无横向溢出与 44px 触控验收。
- [x] 使用真实 PlayBridge / Chrome 音频会话验证应用音量识别；浏览器助手完成 35% → 57% → 35% 精确写入与恢复。
- [x] 升级三端资源与 Service Worker 至 v48，完成 Go / JavaScript / CSS / 移动端 contract 全量回归、NSIS 正式构建、覆盖安装和安装态横屏验收。
- [x] 先实现显式的“压低其他 / 恢复音量”共享操作，保留画面并支持一键撤销、切换焦点和手动音量覆盖。
- [x] 后续已完成：音量聚焦已扩展为默认关闭的可选自动规则，显示触发原因、最近执行记录和共享撤销，手动操作始终优先。

## 2026-08-30 本集结束后暂停与队列断点（v65）

- [x] 核实 CAATV Cast 接收器与浏览器助手具有可靠 `ended` 信号，Windows GSMTC 通用媒体会话不承诺结束事件。
- [x] 在原播放定时弹层增加“本集结束后暂停”，只对已获得有限时长的 Cast / 精确浏览器页面显示，不增加新页面。
- [x] 本集结束时拦截自动下一条，停止当前会话并完整保留待播队列，让用户之后主动继续。
- [x] 使用 Cast ID、浏览器 `pageId + URL` 绑定目标；替换投屏或同标签跳转新 URL 时立即失效，不影响新内容。
- [x] 多设备共享同一个结束标记；Remote / Desktop 同时显示“末”角标、目标标题和取消入口，不产生控制权抢占。
- [x] 保持原 `#0B0B0C` 黑色、系统蓝和 8px 控件间距；四项预设改成 2×2，手机 54px、桌面 56px 高。
- [x] 完成定向 Go 回归、26 组前端契约、375×812 手机、667×375 横屏与 1280×820 Desktop 可视化验收。
- [x] 完成最终全量回归、Tauri / NSIS 构建、覆盖安装、正式服务检查和提交。

## 2026-08-30 原生当前播放、续播与手机手势（v67）

- [x] 将 DLNA / FCast / CAATV 投屏明确显示为“电脑播放器”，播放暂停、±10 秒、拖动进度、±30 秒、倍速和全屏直接走 mpv / Cast 控制，不再与浏览器标签混淆。
- [x] 当前播放补齐上一集、下一集、快退 10 / 30 秒、快进 10 / 30 秒、1× / 1.5×、拖动进度和播放器全屏；Bilibili 浏览器助手也支持 30 秒精确跳转。
- [x] 最近播放与收藏持久化内容级续播点；播放超过 30 秒后显示“继续 12:34”，接近结束或自然播完自动清除，暂停、停止、切换内容和退出时强制落盘。
- [x] 手机触摸板增加二指轻点右键，保留二指滑动滚轮与单指移动 / 点击 / 长按拖动。
- [x] 增加需用户显式授权的“摇晃找鼠标”：手机左右摇晃三次后，电脑光标左右摆动并回到原位；2.6 秒防重复触发。
- [x] Desktop / Remote 统一为 `#0B0B0C` 黑色、`#32D583` 绿色主色，不使用紫色或蓝色主操作；新增控件至少 44px，375px 无横向溢出。
- [x] 完成 Go 全量回归、26 组前端契约、375×812 / 812×375 / 1280×720 可视化与真实“继续播放”闭环。
- [x] 完成 Tauri / NSIS 0.1.1 正式构建、覆盖安装、启动检查和提交；修复 0.1.0 同版本安装只刷新卸载器、不覆盖主程序的问题。

## 2026-08-30 多设备待播队列管理（v68）

- [x] Remote 与 Desktop 在现有待播列表内提供“播放 + 管理”，不增加页面、导航项或常驻工具栏。
- [x] 队列管理动作包含设为下一条、上移一位、下移一位、移出队列和确认后清空队列；边界动作使用真实 disabled 语义。
- [x] 新增按队列项 ID 原子移动接口，服务端在锁内读取最新顺序，多个手机同时操作时不依赖客户端提交过期的完整 ID 列表。
- [x] 完成 Go / 前端契约、375px / 横屏 / Desktop 实页 QA、Tauri 0.1.2 构建、覆盖安装、启动检查和提交。

## 2026-08-30 不抢占当前播放的“接着播放”（v69）

- [x] 服务端支持原子的“接着播放 / 加到队尾”；相同内容已在队列时移动现有条目，不制造重复项。
- [x] Remote 的链接表单、收藏与最近播放都能选择立即播放、接着播放或加到队尾；列表只保留主操作与“更多”。
- [x] Desktop 媒体库和 Host Web 本地媒体使用同一队列位置语义，不建立第二套队列。
- [x] 完成并发与回归测试、三端响应式实页 QA、Tauri 0.1.3 构建、覆盖安装、启动检查和提交。

## 2026-08-30 多设备共享队列撤销（v70）

- [x] 为 Host 队列增加单调修订号、最近操作者和最近动作，所有真实变更路径统一更新。
- [x] 只允许撤销当前最新且可逆的队列编辑；自动下一条、开始播放或源文件删除后旧撤销立即失效。
- [x] Remote、Desktop 和 Host Web 原位展示最近队列动作与共享撤销，不增加页面或设备控制锁。
- [x] 完成冲突 / 自动播放 / 文件清理回归、三端响应式 QA、Tauri 0.1.4 构建、覆盖安装和提交。

## 2026-08-30 多设备队列添加者溯源（v71）

- [x] 队列条目保存原始 `addedBy`，同一内容被其他设备调整位置时保留原添加者，最近操作者继续单独记录。
- [x] 本机请求区分 Desktop 与 Host Web；带配对 token 的请求即使来自本机也使用配对设备名称，非法 token 不再借本机身份降级放行。
- [x] Remote 与 Desktop 在现有元信息行紧凑显示“设备名 添加”，来源相同则自动去重，不增加按钮或页面。
- [x] Host Web 在最近事件上方预览前三条待播内容、总数与添加设备，长标题和元信息均安全截断。
- [x] 完成回归、三端响应式 QA、Tauri 0.1.5 构建、覆盖安装、结果记录和提交。

## 2026-08-30 多设备队列实时协作提示（v74）

- [x] 使用共享修订号识别另一设备的新队列操作；首次加载与本机操作不产生误报。
- [x] Remote、Desktop、Host 在现有队列状态条原位提示外部更新，并以完整上下文写入无障碍状态区。
- [x] Remote / Desktop 已打开的队列管理弹层随最新顺序重算边界按钮；条目被移除时原位失效，不执行旧动作。
- [x] 保持黑色 + 绿色、固定信息高度、44px 触控目标与窄屏无横向溢出，不增加页面或控制锁。
- [x] 完成双设备真实闭环、回归、Tauri 0.1.6 构建、覆盖安装、结果记录和提交。

## 2026-08-30 队列直接定位移动（v75）

- [x] Remote / Desktop 的原队列管理弹层显示“第 X / N 条”，不增加页面或主界面按钮。
- [x] 增加原子的“移动到第 N 条”；服务端按条目 ID 在最新队列锁内定位，拒绝并发后已失效的目标索引。
- [x] 选择当前位置时移动按钮保持原生 disabled；另一设备改序后，打开的弹层同步最新位置、选项和边界按钮。
- [x] 保持黑色 + 绿色、8px 间距、44px 控件与安全区；完成 375×812、812×375、1280×820 和放大布局静态规则检查。
- [x] 完成 Tauri 0.1.7 正式构建、覆盖安装、安装态检查、结果记录和提交。

## 2026-08-30 队列批量管理（v77）

- [x] Remote 与 Desktop 仅在完整待播队列且至少两条时显示“批量”，主列表不常驻复选框，也不增加页面或导航。
- [x] 批量弹层提供全选 / 清除选择、完整“已选择 N 条”状态，以及放到接下来、移到队尾、移出队列三项原子动作；零选择使用原生 disabled。
- [x] 新增 `/api/cast/queue/batch`；按服务端当前顺序保留所选内容相对顺序，任一 ID 缺失或重复时整批拒绝且不改变修订、顺序或撤销链。
- [x] 一批操作只生成一个共享修订、操作者提示和可撤销快照；当前播放不停止，多台设备继续共同控制而不抢占。
- [x] 其他设备更新时弹层保持打开，已删除项退出选区、新增项默认不选中、计数同步；键盘 / 读屏焦点留在同一条目，条目删除时落到相邻条目。
- [x] 保持原 `#0B0B0C` 黑色 + `#32D583` 绿色；完成 375×812、812×375、1280×820、Host 375×812 实页验收和完整回归。
- [x] 完成 Desktop 0.1.8 / static v77 构建、静默覆盖安装、正式启动、结果记录和提交。

## 2026-08-30 共享播放方式与可靠自然下一条（v78）

- [x] 在 Remote、Desktop 与 Host 原队列上下文中增加“顺序播放 / 单集循环 / 列表循环”，保持主播放区精简，不新增页面或导航。
- [x] 保留原“本集结束后暂停”为一次性最高优先级；触发后停止当前内容并保留待播队列，不受循环方式影响。
- [x] 修复 mpv 自然结束只更新队列却未真正启动下一条的问题；浏览器页面单集循环在原标签从 0 秒重新播放。
- [x] 明确自然结束与手动下一集的语义：自然结束遵循播放方式；手动下一集始终前进，列表循环时把当前内容放回队尾。
- [x] 播放方式由所有已配对设备共享、后写生效且不抢占当前播放；修改方式不改变队列修订，不破坏已有撤销。
- [x] 播放方式持久化到本机状态，并进入配置备份 / 导入；服务重启与迁移后保持一致。
- [x] 三端使用黑色 + 绿色、原生 `aria-pressed`、至少 44px 触控目标；Remote / Desktop 采用渐进式弹层，Host 使用三枚紧凑按钮。
- [x] 完成 Go / Rust / 27 组前端契约、三端安装态响应式与控制台验收，构建并覆盖安装 Desktop 0.1.9 / static v78。

## 2026-08-30 播放失败自动恢复与可解释跳过（v80）

- [x] 将 mpv 非零退出、HTML5 receiver 错误和启动失败统一进入共享恢复状态；自然结束仍单独处理，不再把崩溃误判为播完。
- [x] 失败后按 2 秒、5 秒最多自动重试两次；仍失败且队列有内容时等待 5 秒后跳过，没有下一条时停留并给出手动恢复入口。
- [x] 多设备共享重试次数、失败原因、下一动作、操作者和倒计时；任意设备可立即重试、停止自动处理或跳过，不取得独占控制权。
- [x] Remote、Desktop、Host 在原当前播放 / 队列上下文内显示紧凑恢复卡；播放失败时禁用误导性的主播放键，保留明确的重试和跳过路径。
- [x] receiver 保留一次快速本地重载，随后交给服务端共享恢复；页面来源支持原地址重开并恢复播放位置。
- [x] 列表循环不会把已判定失败的内容再次放回队尾，避免坏链接形成无限故障循环。
- [x] 完成 29 组前端契约、Go / Rust 全量回归、三端实页响应式、跨设备重试 / 跳过和 0 控制台错误验收。
- [x] 升级 Service Worker 与静态资源至 v80，构建并覆盖安装 Desktop 0.1.10，确认正式服务、DLNA / DIAL、FCast、Bonjour 与 mpv 正常。
- [x] 下一轮候选：Bilibili NVA 已保存可刷新内容上下文，并在重试前换新签名地址；DLNA / 抖音当前只收到临时媒体 URL，缺少内容 ID 与授权上下文时明确引导回手机 App 重新投屏，不伪造不可用的刷新。

## 2026-08-30 Bilibili 临时播放地址换新与来源感知恢复（v81）

- [x] 解析 NVA `PlayUrl` 的 `nva_ext.content`，仅在内存保留允许字段 `accessKey / cid / oid / aid / epId / roomId / userDesireQn`；不进入队列 JSON、持久化状态或普通错误日志。
- [x] Bilibili 播放失败后先进入所有设备共享的 `refreshing_source`，请求新的 TV 播放地址，再以同一 Cast ID、当前进度和待播队列执行 reload；刷新失败安全回退旧地址并给出手机重投路径。
- [x] NVA 首次播放支持 `seekTs`、`userDesireSpeed`，并补充 `SwitchSpeed` 控制；自动刷新与手动刷新均异步执行，刷新 / 重试期间拒绝重复恢复动作。
- [x] DLNA 来源的抖音 / Bilibili 临时 URL 在无法恢复时显示“回到手机 App 重新投屏”，不把播放器重试误说成源地址已刷新。
- [x] Remote、Desktop、Host 复用原恢复卡，显示来源换新状态与建议；换新 / reload 期间主播放键使用真实 disabled + `aria-busy`，继续保持黑色 + 绿色和至少 44px 操作目标。
- [x] 修复 Windows 测试中后台播放观察器与测试直接替换执行器造成的接口并发撕裂，改为创建 App 前注入测试执行器；Go 全仓测试恢复稳定通过。
- [x] 完成 30 组前端契约、Go / Rust 全量回归、真实 Desktop 失败卡与手机宽度恢复卡浏览器验收；升级 static v81，构建、静默覆盖安装并启动 Desktop 0.1.11。

## 2026-08-30 统一当前播放常用遥控（v82）

- [x] 手机首页不再只把 Cast 当作“正在播放”；浏览器助手、前台 Bilibili / 抖音视频和 Windows 系统媒体会直接替换待机卡，用户无需先猜测“遥控”里的场景。
- [x] 浏览器标签、前台视频和系统媒体按真实能力提供上一项 / 下一项、快退 / 快进 10 秒与 30 秒、播放暂停；视频来源继续提供播放器全屏。
- [x] 浏览器助手对 30 秒跳转直接写媒体时间轴；助手未连接时 Windows / 页面键控降级为三次 10 秒，保持动作可用且不伪装成精确控制。
- [x] Desktop 的“正在播放”导航扩展到非 Cast 来源；点击跨页迷你播放条统一进入完整当前播放页，不再被强制退回接收页。
- [x] Host Console 的浏览器标签和 Windows 系统媒体补齐同一套常见传输控制，继续按 `pageId` / 会话 ID 定向，不影响其他内容来源。
- [x] 保持 `#0B0B0C` 黑色 + `#32D583` 绿色；375×812、390×844、844×390、1280×800 与 Host 390×844 均无横向溢出，手机按钮 54px、Desktop / Host 44px。
- [x] 完成端到端 `240s → 270s` 精确快进验证、30 组前端契约、JavaScript、Go、Rust、CSS 和安装态检查；构建、静默覆盖安装并启动 Desktop 0.1.12 / static v82。
- [x] 后续已完成：v84 长按连续预览、v85 选集 / 分 P、v86 原生锁屏媒体控制、v87 真实章节 cue；均按来源能力渐进显示。

## 2026-08-30 网页播放动作真实回执（v83）

- [x] 浏览器助手对当前播放的上下项、播放暂停、进度跳转、全屏、倍速、字幕、清晰度和音量动作统一回报 `applied / fallback / failed`，区分实际改变页面、快捷键兼容和未执行。
- [x] 服务端只接受当前最新命令且 `seq + action + pageId + URL` 全部匹配的回执；新指令立即清除旧结果，其他标签或迟到结果不会串台。
- [x] 普通页面心跳保留最近 20 秒的有效结果，回执提交失败由助手下一次心跳补交，不因短暂网络抖动丢失。
- [x] Remote、Desktop、Host 在原当前播放卡内增加一条紧凑结果，不新增页面或弹窗；发送期间显示等待状态，Host 操作按钮使用真实 disabled 与 `aria-busy`。
- [x] 保持黑色 + 绿色和按来源渐进显示；Remote 390×844、Desktop 1280×800、Host 390×844 实页无横向溢出，结果行不挤压既有 44 / 54px 控件。
- [x] 完成回执定向 Go 测试、30 组前端契约、JavaScript、Go、Rust 与 CSS 全量回归。
- [x] 构建、静默覆盖安装并启动 Desktop 0.1.13 / static v83，复核正式端口、资源版本、安装文件哈希及 375px / 横屏布局。
- [x] 后续已完成：v84–v87 依次交付长按预览、选集 / 分 P、原生媒体会话与真实章节，不向首屏增加固定按钮。

## 2026-08-30 长按连续进度预览（v84）

- [x] Remote、Desktop、Host 复用既有 ±10 秒按钮：短按语义不变，长按 420ms 后在按钮内显示目标时间，不新增固定操作或弹层。
- [x] 长按从 ±20 秒开始，每 260ms 继续 ±10 秒，5 次后加速到 ±30 秒；松手只发送一次绝对 `seek / video_seek / set_position`，避免连续网络命令乱序。
- [x] 指针移动超过 14px、页面隐藏、控件失效或被重新渲染时取消；长按后的合成 click 被抑制，移动取消不会误触短按。
- [x] 仅对 `duration > 0` 的来源开放精确长按；直播和未知时长内容仍保留普通 ±10 秒，不虚构可精确定位能力。
- [x] 手机长按开始只振动一次；三端都保留短按、进度条和键盘等显式替代路径，目标尺寸维持 Remote 54px、Desktop / Host 至少 44px。
- [x] 完成交互行为单测、33 组前端契约、JavaScript、Go、Rust 与 CSS 回归；Remote 真实短按、长按、加速和移动取消命令均通过，三端实页无横向溢出且控制台 0 error。
- [x] 构建、静默覆盖安装并启动 Desktop 0.1.14 / static v84，复核正式端口、资源与安装文件哈希。
- [x] 后续已完成：v85–v87 已交付 B 站分 P、原生锁屏媒体控制和真实章节跳转，复用折叠区渐进展示。

## 2026-08-30 浏览器选集 / Bilibili 分 P（v85）

- [x] 把页面级选集从直连媒体候选中分离；Bilibili 分 P、YouTube 播放列表及已有支持站点的真实剧集链接可独立上报，最多保留 48 项且只标记一个当前项。
- [x] Remote、Desktop、Host 仅在目标标签报告至少两项时，于原当前播放卡中渐进显示原生折叠选集；当前项使用原生 disabled 与 `aria-current`，不增加页面或首屏常驻按钮。
- [x] 服务端要求目标浏览器标签仍在线、有播放器，且所选 URL 精确属于该标签最近上报的选集；未上报地址、当前项和过期标签均不会入队。
- [x] 助手只点击页面中当前仍存在的精确剧集链接；Bilibili / YouTube 比较时忽略跟踪参数，但 DOM 失效时明确失败，不用任意地址强制导航。
- [x] 完成 helper 行为测试、Go 定向安全测试、35 组前端契约、JavaScript / Go / Rust / CSS 全量回归。
- [x] 完成 Remote 390×844 / 844×390、Desktop 1280×800、Host 390×844 实页验收；折叠状态刷新后保留，当前项唯一且三端顺序操作均定向同一标签、不互相抢占。
- [x] 构建、静默覆盖安装并启动 Desktop 0.1.15 / static v85，记录安装态版本、哈希和端口后提交。
- [x] 后续已完成：v86 接入原生系统媒体控制，v87 在现有选集视觉内接入真实章节 cue。

## 2026-08-30 移动原生系统媒体控制（v86）

- [x] 新增配对保护的 `/api/mobile/media`，把 Cast、浏览器助手和 Windows 系统媒体归一为一个当前来源，只返回真实可执行的播放、暂停、上下项和进度能力。
- [x] 所有原生动作携带 `kind + targetId` 并在服务端重新解析当前来源；内容已经切换时拒绝陈旧锁屏命令，多台手机继续共享控制且不引入租约或抢占。
- [x] Android 新增前台 `MediaControlService`、系统 `MediaSession` 和 MediaStyle 通知，覆盖通知栏、锁屏、耳机按键、精确进度与短暂网络抖动恢复；没有当前内容时立即退出。
- [x] iOS 新增 `MPNowPlayingInfoCenter` / `MPRemoteCommandCenter`，覆盖播放暂停、上下项、10 / 30 秒跳转和精确进度；不播放静音音频，也不伪造后台音频模式。
- [x] WebView 只把当前页面同源地址和内存配对 token 交给原生桥；Android / iOS 原生层直接请求电脑，后台系统按键不依赖 WebView JavaScript。
- [x] 统一移动原生发现页为黑色 + `#32D583` 绿色，并把“仅按真实能力显示”写入设计系统；当前播放首屏没有新增固定按钮或导航。
- [x] 完成 39 组移动契约、Go 定向控制与完整 Go / Rust 回归；明确记录 Windows 主机缺少 Android / Apple 工具链的真机构建边界。
- [x] 构建、静默覆盖安装并启动 Desktop 0.1.16 / static v86，复核安装态版本、哈希、端口与正式资源后提交。

## 2026-08-30 真实播放器章节跳转（v87）

- [x] 浏览器助手只读取当前媒体元素 `kind=chapters` 的真实 TextTrack cue，独立上报标题、起止时间；不从页面标题、描述或时间戳文本猜测章节。
- [x] 服务端清理空标题、NaN / Infinity、负数、超时长和重复起点，最多保留 64 章并按时间排序；章节按钮只能选择目标标签最近上报的真实起点。
- [x] 新增 `browser_chapter / seek` 到 `select_chapter` 精确定向链路，命令携带 `pageId + 精确起点 + 服务端标题`，陈旧或未上报时间点不增长命令序号。
- [x] Remote、Desktop、Host 复用现有选集视觉，在至少两章时渐进显示折叠章节；摘要显示当前标题和序号，条目显示起止时间，当前章用文字、`aria-current` 和原生 disabled 表达。
- [x] 保持黑色 + `#32D583` 绿色，不新增页面、导航或当前播放常驻按钮；展开状态在轮询重渲染后保留。
- [x] 完成 helper 真实 cue / 精确 seek 行为测试与 Go 服务端清理、定向和陈旧目标测试。
- [x] 完成前端契约、Go / Rust / CSS 全量回归，记录 Host 390×844、Desktop 1280×800 实页指标。
- [x] 升级 static v87 / Desktop 0.1.17，构建、覆盖安装、正式启动检查并提交。

## 2026-08-30 可撤销的网页自动声音聚焦（v88）

- [x] 在现有“本站默认”折叠设置增加默认关闭的声音聚焦，不新增页面、导航或当前播放首屏按钮。
- [x] 仅当 Windows 媒体会话与当前浏览器来源标题唯一匹配时，把其他可调音量应用降到 15%；匹配歧义时不猜测、不改音量。
- [x] 暂停、结束、切换内容、规则关闭、页面离线或服务退出时恢复原音量；恢复时保留用户已经手动修改的新值。
- [x] 已有手动声音焦点、后续手动媒体会话音量和手动播放组动作始终优先；自动规则不会抢回控制。
- [x] Remote、Desktop、Host 在最近自动操作中显示触发原因、影响应用和共享撤销；撤销后当前内容不再自动重获声音焦点。
- [x] 保持黑色 + `#32D583` 绿色、渐进披露、原生 disabled / busy 语义和至少 44px 操作目标。
- [x] 完成 Go / JavaScript / CSS / 前端契约与三端响应式回归。
- [x] 升级 static v88 / Desktop 0.1.18，构建、覆盖安装、正式启动检查、结果记录并提交。

## 2026-08-30 可撤销地打乱待播队列（v89）

- [x] 新增服务端原子打乱：在最新共享队列锁内重排，保证顺序实际变化且不丢失、不重复内容。
- [x] 打乱不停止或替换当前播放；至少两条才显示和执行，零条 / 一条失败时不改变顺序、修订或撤销链。
- [x] 一次打乱只产生一个共享修订、操作者记录与可逆快照；任意控制设备可用既有“最近队列操作”精确恢复原顺序。
- [x] Remote、Desktop 将入口收进既有播放方式弹层，Host 放在既有队列预览；不增加页面、导航或首屏常驻按钮。
- [x] 保持黑色 + `#32D583` 绿色、原生 disabled / busy、至少 44px 目标，并明确写出“随机重排、不影响当前播放、可撤销”。
- [x] 完成 Go 定向测试、41 组前端契约与三端响应式实页验收。
- [x] 完成 Go / Rust 全量回归、Desktop 0.1.19 / static v89 构建、覆盖安装、正式启动检查、结果记录和提交。

## 2026-08-30 共享待播队列重启恢复（v90）

- [x] 把待播顺序、来源、原添加者、播放模式、续播点、音频与目标屏自动写入 Host 状态；每次队列变更、撤销、文件重命名和服务退出均复用同一保存路径。
- [x] 桌面服务重启后按原顺序恢复；恢复动作成为新的共享修订，但重启前的撤销快照不会恢复，避免陈旧设备误撤销。
- [x] 恢复时重新校验 URL、重复项和本地媒体引用；已经删除的本地文件自动剔除并把清理结果写回磁盘。
- [x] Bilibili 临时取流刷新参数保持只在内存，不进入持久化结构；队列响应暴露真实 `persisted` 状态。
- [x] Remote、Desktop、Host 复用既有播放方式 / 队列预览显示“重启后保留”或“暂未保存”，不新增页面、导航或保存按钮。
- [x] 完成 Store 与 App 的真实重启、恢复顺序、清空不复活和失效本地媒体清理测试；完成 41 组前端契约与三端响应式实页验收。
- [x] 完成 Go / Rust 全量回归、Desktop 0.1.20 / static v90 构建、覆盖安装、正式启动检查、结果记录和提交。

## 2026-08-30 应用管理与电源回归修复（v94）

- [x] 保留 Remote 3.5s、Desktop 3s、Host 4s 后台轮询，仅在应用管理数据真实变化时重绘；Host 在焦点位于列表内时延后刷新。
- [x] 应用按进程名和 PID 稳定排序，浏览器标签或窗口标题变化不再让整列应用跳位。
- [x] Desktop 应用管理默认收起并显示数量与“自动更新”；Remote / Desktop 保留展开状态、操作焦点和滚动位置。
- [x] 三端执行关闭 / 强制结束期间暂停应用区域刷新、禁用相关按钮，并在动作完成后只主动刷新一次。
- [x] Remote、Desktop、Host 恢复打开 / 关闭屏幕、锁定、睡眠、立即关机 / 重启，以及 1–720 分钟自定义定时关机 / 重启；当前计划状态在三端同步显示并可取消。
- [x] 关屏、睡眠、重启、关机和定时任务恢复 1.2 秒长按二次确认；短按、移出或指针中断均不执行，服务端把 `display_off` 纳入强制确认。
- [x] 亮屏改为 Windows 显示电源恢复 + 可逆真实输入事件；指定显示器 DDC/CI 唤醒失败时回退全局唤醒，避免关屏后入口存在但屏幕仍醒不过来。
- [x] Host 改为四个任务入口与可记忆折叠区，仅已配对设备、电脑与电源、显示器默认展开；压缩首屏二维码并统一黑色 + `#32D583` 绿色。
- [x] 完成 JavaScript、Go、Rust、43 组前端契约和 Host / Remote / Desktop 真实页面回归；`go vet ./...` 同步修复历史显示器回调指针告警。
- [x] 构建、静默覆盖安装并启动 Desktop 0.1.21 / static v94，记录安装态版本、哈希和端口后提交。

## 2026-08-30 手机播放图标控制条（static v95）

- [x] 把快退 30、快退 10、快进 10、快进 30 固定为同一排，按时间方向与数字图标区分，不再使用四个纯文字按钮。
- [x] 统一正在播放与完整遥控中的上一项、播放 / 暂停、下一项、倍速、音量、弹幕和全屏视觉语言；主传输键使用圆形矢量图标，次级能力使用图标卡片。
- [x] 保留 10 秒长按预览、禁用状态和完整读屏标签；所有时间键至少 52px 高，按压反馈不改变布局。
- [x] 在 375×812 与 812×375 真实页面验证四列不换行、无横向溢出；完成 43 组静态契约、JavaScript、Go 与 vet 回归。
- [x] 升级 static v95 缓存键并提交；未混入同时进行中的 Desktop 0.1.22 原生控制中心改动。

## 2026-08-30 动作传感器原生兼容桥（static v97）

- [x] 修复局域网 HTTP 下浏览器把安全上下文限制误报成“手机不支持动作传感器”。
- [x] Android 原生壳通过 `SensorManager` 把加速度计数据桥接到共享遥控页，页面暂停 / 退出时停止采样。
- [x] iOS 原生壳通过 Core Motion 把加速度计数据桥接到共享遥控页，并补齐动作传感器用途说明。
- [x] 新版“摇晃找鼠标”优先使用原生桥，普通浏览器保留标准 `devicemotion` 与权限请求路径。
- [x] 完成 static v97 缓存升级、45 组前端契约、JavaScript、Go 回归和 Android 0.2.1 clean build，并把命令、耗时与结果记录到 `result.md`。
- [x] 现场复查发现已安装 Desktop 仍实际提供 static v95；重新构建、静默覆盖安装并启动 Desktop 0.1.22，确认 `:4545/remote` 已返回 v97 且脚本包含原生动作 bridge。
- [ ] 真机验证左右摇晃触发与后台停采样；当前 `adb devices -l` 无连接设备，iOS 构建仍需 macOS / Xcode，不阻塞本轮代码和 Android APK 交付。

## 2026-08-30 Web 内下载 Android App（static v98）

- [x] 把已验证的 Android 0.2.1 debug APK 纳入 Web/sidecar 静态资源，并提供固定下载端点与正确 APK/附件响应头。
- [x] 未配对页提供次级“下载 Android App”入口，已配对 Web 的“连接与偏好”提供同一入口；原生壳内隐藏，避免重复安装提示。
- [x] 下载入口保持 48px 触控高度、明确测试版/动作传感器用途，不新增导航或营销页。
- [x] 完成下载端点、Web 契约、Go 与 Android APK 校验，升级 static v98 / Desktop 0.1.23 并部署验证。

## 2026-08-30 Android 构建环境与可安装 APK

- [x] 按 AGP 8.7.3 / compileSdk 35 的兼容矩阵安装 Microsoft OpenJDK 17、Android Command-line Tools、Platform 35、Build Tools 34.0.0 与 Platform Tools / ADB。
- [x] 持久配置 `JAVA_HOME`、`ANDROID_HOME`、`ANDROID_SDK_ROOT`、`GRADLE_HOME` 与用户 Path；Android Studio 和模拟器保持可选，不增加真机调试的非必要体积。
- [x] 补齐并提交 Gradle 8.9 Wrapper，锁定发行包 SHA-256，并校验 Wrapper JAR 与 Gradle 官方校验值一致。
- [x] 修复 Android 14+ 普通安装包调用签名级 `MEDIA_CONTENT_CONTROL` API 的运行时风险；无特权权限时保留标准 MediaStyle 与全部真实播放动作。
- [x] 完成 `lintDebug`、`assembleDebug`、45 组移动契约与 APK v2 签名校验；产出 Android 0.2.1 Debug APK。
- [ ] 连接已启用 USB 调试的 Android 8.0+ 真机后，执行覆盖安装并验证同 Wi-Fi 自动发现、配对、通知栏 / 锁屏控制和摇晃找鼠标。
## 2026-08-30 播放来源与上方控制联动（static v99）

- [x] 用户显式选择网页或系统媒体来源后，上方完整控制立即切换到该内容，不被前台窗口或活跃 CAATV Cast 抢回。
- [x] 标题、来源、进度、播放状态、音量与上一项/下一项/快进能力全部来自当前选中来源；不支持的按钮保持语义化禁用。
- [x] 来源选择行补齐 `aria-pressed`，切换后同步顶部、迷你播放条和播放定时目标，并提供简短成功反馈。
- [x] 补齐回归契约、移动端实页验收、static v99 / Desktop 0.1.24 部署和实验记录。
## 2026-09-08 小猫主题图标与桌面服务启动诊断

- [x] 将 Web、Desktop 与安装包图标统一重绘为黑绿配色的小猫主题。
- [x] 修复桌面壳吞掉 sidecar 启动错误、等待 20 秒后只报“启动超时”的问题。
- [x] sidecar 被系统安全防护阻止或启动后立即退出时，立即显示可操作的具体原因，并停止无意义的自动重试。
- [x] 更新前端契约，完成 JavaScript、Rust、Go 定向与图标资源验证；Go 全量 / vet 在本机无输出挂起后按约定不阻塞。
- [x] 将原因、复现命令、结果和 Windows 安全防护边界记录到 `result.md` 与 `exp/`。
- [x] 安装态启动验收：0.1.30 sidecar 正常监听 4545 / 46899，API 与 Remote 返回 200，页面引用 static v106 与新版小猫图标；未绕过安全限制。

## 2026-09-08 Codex / ChatGPT Windows 本地资料提示诊断

- [x] 确认实际运行包为 `OpenAI.Codex 26.901.6511.0`，可执行进程仍名为 `ChatGPT.exe`，应用包状态为 `Ok`。
- [x] 确认 Chromium 用户数据目录为 `%APPDATA%\Codex\web\Codex`，目录归属与写权限正常，`Local State`、`Default\Preferences` 均可解析。
- [x] 未发现持续性 AppModel 启动失败；当前主进程及渲染、存储、网络子进程均已正常运行。
- [x] 给出由低风险到高风险的恢复顺序：完全退出后重开、Windows“修复”、官方“重置”，持续复现时再备份并重建 Web 配置目录。
- [x] 新增并校验 `exp/repair_codex_web_profile.ps1`：等待应用完全退出后，只移动 `Default`、`Local State` 与残留 `lockfile` 到时间戳备份目录，再自动重启 ChatGPT 桌面应用。
- [x] 已以隐藏窗口启动一次性修复器；检测到另有两个任务仍在运行，因此未强制结束共享桌面进程，旧配置尚未被移动。
- [ ] 其他任务结束后正常退出一次 ChatGPT/Codex；修复器将自动完成资料重建与重新启动，再确认启动不再出现提示。
## 2026-09-08 小猫图标视觉修正

- [x] 去掉绿色猫本体，改为暖白与橘色的小猫主题，并优化脸型、眼睛与小尺寸辨识度。
- [x] 同步 Web SVG、PWA、Desktop UI、PNG / ICO、static v107 与 Desktop 0.1.31。
- [x] 构建、覆盖安装并验证正式页面、服务和安装态 16px 图标，结果记录到 `result.md` 和 `exp/`。

## 2026-09-15 系统默认扬声器与高级管理简化

- [x] 增加 Windows 系统默认扬声器切换动作，同时更新控制台、通信与多媒体角色；保留按应用声音去向能力。
- [x] 在手机遥控和桌面设置提供清晰的“系统默认扬声器”选择器，并说明它影响所有跟随系统默认的应用。
- [x] 收拢手机遥控的低频管理入口；Host 高级工具默认隐藏、按三类切换，文件批量操作与定时/关机操作折叠。
- [x] 修复切换后旧音频快照覆盖新状态的竞态；完成 C#、Go 集成和安装版 HTTP 实机切换后恢复验证，升级 Desktop 0.1.32 / static v109 并记录结果。全量 Go 测试在本机测试链接阶段反复挂起，按约定不阻塞交付。

## 2026-09-17 遥控界面与功能复查

- [x] 将高级能力按用途移入更多，统一工具页并保留完整操作。
- [x] 屏幕扩展等投影设置移入更多；固定全屏入口并解释不可用状态。
- [x] 优化视觉、键盘操作与响应式布局，复查主要功能和来源切换。
- [x] 完成自动回归与页面验收，将命令、耗时和限制记录到 result.md / exp。

- 验证边界：本轮完成源码与运行时 UI 交付；新 Go 二进制构建挂起，安装版未覆盖。4562 使用已有服务二进制加载最新 UI。

## 2026-09-17 Cast 关闭后鼠标恢复与安装更新

- [x] 修复触控板取消/失焦/切换/断线遗留手势和鼠标按下状态。
- [x] 验证 Cast 停止后控制连接、移动与拖动释放仍正常。
- [x] 构建并覆盖安装新版，核验安装态版本、资源与服务。

## 2026-09-18 交互细节复查

- [x] 文字发送失败保留草稿、防重复发送、模式切换保留输入及快捷键。
- [x] 后台刷新更新全屏状态但不打断触控板、手表手势及表单编辑。
- [x] 修复断开后 Cookie 自动恢复连接，完成回归并更新安装版。

## 2026-09-18 播放控制图标统一

- [x] 通用媒体与手表播放、暂停、上一项/下一项、音量统一使用 SVG，保留读屏名称。
- [x] 回归验证并更新安装版 0.1.35 / static v113。
# 2026-10-01 Windows 投屏与 B 站连续播放

- [x] 快进更新到 origin/main 51eeed8，保留已有本地修改。
- [x] 修复 mpv 启动时的 Windows 控制台黑框，优先实际 exe 而非 com 包装器。
- [x] 补齐哔哩必连播放进度、暂停与结束反馈，支持发送端接力下一项。
- [x] 验证协议续播、停止/失败隔离与本地队列；真实 mpv 两段连播及主动关闭通过，构建 0.1.36 并记录结果。
- [ ] 安装 0.1.36 并用手机 B 站合集/分 P 验收：自动审批拒绝静默安装和重启，未改动现有安装版；当前没有手机端实测证据。
- [x] 2026-10-04 按用户要求整理本次投屏修复的 Git 提交，排除临时目录及无关 Codex 资料修复记录/脚本。

## 2026-10-05 同步、重新打包与运行

- [x] 获取 origin 最新代码：远端仍为 51eeed8，本地 4877f46 含投屏修复，合并提示 Already up to date。
- [x] 强制重建 Go sidecar，打包服务烟雾验证通过。
- [x] 完成 0.1.36 桌面安装包构建，Rust release 37.22s。
- [ ] 更新并重启：自动审批再次拒绝安装/重启命令；现有 0.1.35 保持运行，HTTP 200，sidecar 哈希确认尚未更新，等待手动安装。

## 2026-11-10 IP 吉祥物图标重设计

- [x] 检查现有品牌原图、平台导出脚本与资源引用；本机未找到用户指定的 ip-as-logo-skill，使用已安装 imagegen 完成设计。
- [x] 重设计奶油橘猫与电视融合的品牌图标，保留旧版原图及提示词。
- [x] 同步 Web、PWA、桌面、Android、iOS 的 17 份资源，图标与离线缓存更新为 v118。
- [x] 验证资源、平台引用和 16–256px 预览，保存有标注/无标注对比图与复现脚本，记录命令、结果与耗时到 result.md / exp。未重建或安装原生应用。

## 2026-11-10 品牌 UI 对齐与重新打包

- [x] 将共享深浅色主题、主操作和控件圆角对齐新版猫咪品牌。
- [x] 验证桌面/网页/手机布局、主题切换与对比度，更新截图。
- [x] 构建 Windows Desktop 0.1.39，核验安装包与内嵌资源并记录结果。

## 2026-11-11 本机覆盖安装新版

- [x] 先覆盖安装 Desktop 0.1.39，再按黑绿主题反馈升级 0.1.40，已重启本机应用。
- [x] 核验安装态版本、实际运行路径、服务与新图标/样式，记录结果。

## 2026-11-11 黑绿主题修正并覆盖安装

- [x] 按反馈改为近纯黑背景、深灰表面、绿色主操作，移除橘色界面强调。
- [x] 检查深浅色对比与布局，重新构建并覆盖安装 0.1.40，验证运行态。

## 2026-11-12 启动本机应用

- [x] 启动 Program Files 中已安装的 CAATV Desktop 0.1.40，确认桌面进程运行且 4545 健康接口返回 200。

## 2026-11-12 图标对齐黑绿风格

- [x] 使用内置 imagegen 将原猫咪图标改为黑、白、绿色，保留旧图与提示词。
- [x] 导出 17 份平台资源、验证缓存与尺寸，构建 0.1.41。
- [x] 缩小并折叠投屏左上面板与右上通知，通过 375/1440px 行为回归。
- [ ] 覆盖安装 0.1.41：自动审批拒绝安装/重启，本机仍为 0.1.40，需用户手动安装。

## 2026-11-15 软萌 IP 新方向

- [x] 找到并阅读上游 ip-as-logo-skill 和示例墙，参考文件保留在 exp/mascot-2026-11-15。
- [x] 按后续反馈统一为三个布偶猫处理方向，各生成浅/深两张，共 A1/A2、B1/B2、C1/C2；六张原图及提示词全部保留。

## 2026-11-15 布偶猫品牌与双色主题

- [x] 按最新反馈生成布偶猫眼影花纹候选，采用自然奶白/灰棕，提供浅色和对应深色。
- [x] 软件默认浅色布偶配色，深色对应深可可棕，验证对比度和截图并打包。

## 2026-11-15 C 方向微调
- [x] 缩小眼影毛色并集中于下半圈，放大圆眼睛；保存 C1-v2 原图及提示词。

- [x] 根据补充说明调整 C1-v4：毛色包围完整眼睛，左下延伸更多，上右较窄；保留过程中 C1-v3。

- [x] 按最新纠正回到最初 C1 花纹形状，面积约减半并保留大圆眼，保存 C1-v5。

- [x] C1-v6：眼周花纹略放大，左右分别向外下侧移动，保留柔和自然边缘和大圆眼。

## 2026-11-15 最终回归 C
- [x] 根据用户反馈放弃 C1-v2 至 v6，采用原始 C1；重新导出 17 份图标，缓存升级 v124。
- [x] 构建并核验 Desktop 0.1.43；尚未覆盖本机安装。

## 2026-11-15 用户附图定稿与安装
- [x] 以用户附图生成更实的可可毛色，保留原图与提示词并导出 17 份平台图标。
- [x] 构建、验证、覆盖安装并启动 0.1.44；注册表版本、已安装 sidecar、运行态图标和健康接口均已核验。

## 2026-11-15 中性深浅主题
- [x] 浅色改为近纯白，深色改为中性黑灰，去除棕色界面令牌，Logo 保持不变。
- [x] 20 项主题检查、49 组移动契约、离线缓存及资源检查通过。
- [x] 构建并安装启动 0.1.45，注册表版本及运行态主题资源一致，健康接口 200。
