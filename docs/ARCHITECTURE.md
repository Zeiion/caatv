# 架构与边界

## 请求与执行

手机 H5 / 原生 WebView → HTTP 或 WebSocket → `internal/app` → `internal/control.Executor` → Windows。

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

## 持久化

`internal/store` 在互斥锁内修改状态。提交使用同目录的唯一临时文件，写入、同步、关闭后替换 `state.json`；失败清理临时文件并恢复上次提交的内存快照。配对令牌文件使用 `0600` 权限，已有文件在载入时收紧权限；Windows 的访问保护由用户目录 ACL 决定。

读接口返回副本，宏的步骤与修饰键也深复制。持久化层的失败恢复测试覆盖配对、配置、队列、宏、播放规则与导入。损坏的 JSON 会明确报错，不静默清空用户配置。

同一个数据目录由一个服务进程管理。不要让两个独立进程同时写同一份状态文件。

## 前端与原生壳

当前入口是 `remote-v2.js`、`desktop-v2.js`、`host.js` 和 `cast.js`。共享长按定位逻辑在 `hold-seek.js`，浏览器页面助手在 `cast-helper.js`。旧版未引用脚本已删除。`ui/embed.go` 将静态资源嵌入服务二进制；开发模式可从文件系统加载。

Tauri 负责桌面生命周期，不复制遥控业务逻辑。构建时按 Cargo 目标三元组选择 Go sidecar，运行时释放到用户数据目录的固定路径；Unix 设置执行权限，更新失败保留旧文件并清理临时文件。Android / iOS 使用发现协议选择主机，再加载同一 H5，并以配对令牌调用 `/api/mobile/media` 提供系统媒体控制。

浏览器助手使用独立的临时凭据，只能上报与读取浏览器来源和命令，不能充当配对设备令牌执行系统动作。服务重启后需要从 Host 页面重新复制助手脚本。

## 测试边界

Go 行为测试覆盖协议、状态与动作编排；竞态检测验证并发访问。Node 契约检查补充页面结构和原生桥接约定，浏览器测试覆盖真实 DOM、草稿、指针生命周期与响应式布局。契约检查不能证明 Windows 硬件、移动系统权限或第三方发送端兼容性，发布时仍需实机验收。

## 界面设计资源

`ui/static/assets/design-system.css` 定义跨页面的语义令牌；遥控和 Web 桌面样式引用它，Host 的 Tailwind 色表映射到同一变量。`scripts/sync-design.mjs` 将其复制到 Tauri 可打包的前端目录，资源检查核对二者一致。

`app.tailwind.css` 仅维护 Host 与 Cast 使用的组件，已移除旧遥控页的无引用样式。交互依然采用原生 JavaScript，不引入前端框架运行时。界面职责和清理依据见 [设计审查](DESIGN_REVIEW.md)。
