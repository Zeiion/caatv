# 架构与边界

## 请求与执行

```mermaid
flowchart LR
    Remote[手机浏览器 / 原生 WebView] -->|HTTP / WebSocket| App[internal/app]
    Sender[局域网投屏客户端] -->|DLNA / FCast / DIAL| App
    App --> Store[internal/store · 本地状态]
    App --> Executor[internal/control.Executor]
    Executor --> Windows[Windows 系统能力]
    Executor --> Noop[其他平台演示实现]
    App --> Player[mpv / HTML5 接收页]
    Shell[Tauri 桌面壳] -->|进程生命周期| Server[cmd/caatv-server]
    Server --> App
```

HTTP 承担配对、状态、低频动作和文件传输；WebSocket 承担指针与触控事件。多个配对设备共享服务端状态，不以某一手机作为独占主控。断开连接时释放该连接按下的鼠标按钮。

`cmd/caatv-server` 管理监听、日志、信号和父进程退出。`app.New` 完成依赖注入并启动发现与观察任务；`App.Close` 负责停止服务持有的任务和接收器。测试通过 `DisableNetworkServices` 关闭 SSDP、mDNS 和 FCast 监听，避免占用真实局域网端口；需要真实监听的协议测试显式启动对应组件。

## 服务端模块

| 模块 | 职责 |
| --- | --- |
| `app.go` | 依赖、共享状态及初始化/关闭 |
| `routes.go`, `pages.go` | 路由、静态页面和 HTTP 错误边界 |
| `access.go`, `browser_security.go` | 配对身份、本机权限、浏览器来源及助手限权凭据 |
| `host_snapshot.go`, `api_types.go` | 客户端状态响应与协议模型 |
| `actions.go`, `scene_actions.go`, `power_actions.go` | 输入、场景和系统动作编排 |
| `media_sessions.go`, `system_snapshot.go`, `playback_snapshot.go` | 媒体与系统状态缓存、声音聚焦、播放观察 |
| `devices.go`, `device_handlers.go`, `websocket.go` | 配对设备、连接生命周期和指针通道 |
| `configuration_*`, `macro_actions.go` | 启动器和宏的验证、管理与执行 |
| `file_handlers.go`, `file_transfer.go` | 文件接口与磁盘操作 |
| `cast*.go`, `mpv*.go`, `dlna.go`, `dial.go`, `fcast.go`, `nva.go` | 投屏状态机、播放器后端与协议适配 |
| `mdns.go`, `network.go`, `events.go` | 网络发现、地址选择与诊断事件 |

模块保留在同一个应用包中，以共享现有会话与锁语义。协议状态机与 Windows 执行器有独立边界，不为拆目录而增加中间层。

## 修改路径与约束

新增系统动作先定义或复用 `internal/control` 的能力与数据类型，实现 Windows 行为和其他平台的明确降级，再接入 `internal/app` 的输入验证、权限检查与动作编排。页面根据响应中的能力显示控件，不通过页面平台判断代替服务端校验。

新增协议只适配发现、会话和命令语义；公共播放状态、队列与目标选择应复用现有投屏路径。修改当前播放目标时同时检查旧请求到达、播放自然结束、人工停止、来源切换和失败恢复，避免旧会话控制新内容。

`App` 内的领域锁保护各自状态，例如投屏、浏览器来源、系统媒体和音频路由。跨域改动必须核查调用链的锁顺序和外部 I/O，不能从字段名称推断对象可以无锁共享。持久化副本与运行中播放器状态有不同生命周期；磁盘保存失败必须明确反馈，不能把尚未保存的变更描述为已完成。

当前 `internal/app` 与前端入口体量较大。后续拆分以可独立测试的职责为依据，先提取纯转换、协议解析或明确生命周期的对象，再移动实现；迁移时保留行为测试和既有 API 兼容。文档中的模块表描述当前边界，不表示这些目录已经全部解耦。

## 持久化

`internal/store` 在互斥锁内修改状态。提交使用同目录的唯一临时文件，写入、同步、关闭后替换 `state.json`；失败清理临时文件并恢复上次提交的内存快照。配对令牌文件使用 `0600` 权限，已有文件在载入时收紧权限；Windows 的访问保护由用户目录 ACL 决定。

读接口返回副本，宏的步骤与修饰键也深复制。持久化层的失败恢复测试覆盖配对、配置、队列、宏、播放规则与导入。损坏的 JSON 会明确报错，不静默清空用户配置。

同一个数据目录由一个服务进程管理。不要让两个独立进程同时写同一份状态文件。

## 前端与原生壳

当前入口是 `remote-v2.js`、`desktop-v2.js`、`host.js` 和 `cast.js`。共享长按定位逻辑在 `hold-seek.js`，浏览器页面助手在 `cast-helper.js`。旧版未引用脚本已删除。`ui/embed.go` 将静态资源嵌入服务二进制；开发模式可从文件系统加载。

Tauri 负责桌面生命周期，不复制遥控业务逻辑。构建时按 Cargo 目标三元组选择 Go sidecar，运行时释放到用户数据目录的固定路径；Unix 设置执行权限，更新失败保留旧文件并清理临时文件。Android / iOS 使用发现协议选择主机，再加载同一 H5，并以配对令牌调用 `/api/mobile/media` 提供系统媒体控制。

浏览器助手使用独立的临时凭据，只能上报与读取浏览器来源和命令，不能充当配对设备令牌执行系统动作。服务重启后需要从 Host 页面重新复制助手脚本。

## 权限边界

HTTP 路由先经过浏览器来源与主机检查，再由对应处理器检查本机身份、配对令牌或助手凭据。局域网投屏协议和供播放器读取的媒体流有兼容性例外，不能套用“所有接口都需要配对”的假设。完整部署边界见 [SECURITY.md](../SECURITY.md)。

普通浏览器、手机原生壳与 Tauri 进程之间没有统一的系统权限模型。Native bridge 负责本地发现和系统媒体集成，Go 服务仍是电脑动作的授权边界；不能仅凭 WebView 发来的目标 ID 执行动作。

## 测试边界

Go 行为测试覆盖协议、状态与动作编排；竞态检测验证并发访问。Node 契约检查补充页面结构和原生桥接约定，浏览器测试覆盖真实 DOM、草稿、指针生命周期与响应式布局。契约检查不能证明 Windows 硬件、移动系统权限或第三方发送端兼容性，发布时仍需实机验收。

## 界面设计资源

`ui/static/assets/design-system.css` 定义跨页面的语义令牌；遥控和 Web 桌面样式引用它，Host 的 Tailwind 色表映射到同一变量。`scripts/sync-design.mjs` 将其复制到 Tauri 可打包的前端目录，资源检查核对二者一致。

`app.tailwind.css` 仅维护 Host 与 Cast 使用的组件，已移除旧遥控页的无引用样式。交互依然采用原生 JavaScript，不引入前端框架运行时。界面职责和清理依据见 [设计审查](DESIGN_REVIEW.md)。

产品图标的原始位图与提示词保存在 `docs/brand/`，派生尺寸由 `scripts/export-brand-icons.py` 生成。README 界面图通过浏览器渲染当前代码，来源与更新方式见 [截图维护](SCREENSHOTS.md)。生成的产品图标和实际界面截图分别记录来源，避免把视觉样稿当作功能证据。
