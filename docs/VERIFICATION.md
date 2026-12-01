# 验证记录

## 2026-12-01 遥控重连、托盘监督和 B 站弹幕

- Windows 日志从 5 月 31 日延续到 12 月 1 日，约 329 MB。668 条 WebSocket 断线记录包含系统返回的连接被强制关闭。12 月 1 日 13:05 的一条记录与当日持续运行的服务进程对应；单凭该记录无法区分锁屏、网络切换及其他客户端退出原因。
- 两个独立 Chromium 上下文配对同一回环 Go 接收器。关闭其中一个后，桌面快照仍列出另一个在线；结束接收器、使用原数据重启后，留下的页面恢复控制，仍有两条配对记录。
- Windows 及 macOS 使用真实隔离 sidecar 验证进程意外退出、连续失败退避、手动停止、其他进程占用端口。macOS 额外暂停服务进程，验证暂时卡顿能自行恢复，持续无响应时才替换。
- Android API 33 和 iOS 16.4 模拟器验证了无 mDNS、服务返回 503、同地址遇到错误设备、返回前台和手动选机再返回。物理手机跨 Wi-Fi 切换、不同版本 B 站 App 对第三方接收器的筛选仍需真机确认。
- 360 和 390 像素视口通过真实配对 API 向 HTML5 接收页发送弹幕，检查显示、自动消失以及分 P 和进度。MPV 使用隔离播放器验证 IPC 显示与清除。官方页面跳转测试在网络请求前拦截，未发布站内弹幕。

## 2026-11-18 动态 IP 恢复

- macOS arm64 执行 Go 全包竞态检查通过；新增接收器身份持久化、配置导入隔离、失败回滚，以及 DHCP 地址变化后 mDNS / bootstrap 更新行为检查。
- Android Gradle 8.9 / AGP 8.7.3、JDK 20、SDK 35：4 项重连单元测试通过，lint 为 0 errors / 13 warnings，Debug APK 构建成功。警告为现有 UI / 平台 API 等提示，未设置 lint baseline 或忽略错误。
- Mobile 0.2.2（4）APK 在 Windows 使用原 Debug 密钥重新签名；证书 SHA-256 与 0.2.1 一致（8117c1c0dd626cf42cbe3f99f7e75b8fd5915587d129e2f5e93b708797499ca6）。最终 APK SHA-256：`6ab49fda0824df6a30ad6b52e46a50129681949212a794f4380dd8c71820967f`。
- iOS Swift 重连策略行为检查通过；Xcode 14.3.1 / iOS 16.4 SDK 模拟器 arm64、x86_64 编译成功，无源码编译警告，未签名安装至真机。
- 最终 `npm test` 核心检查通过，含 Go vet / 全包测试、JS / 资源 / 文档、49 组移动契约、16 项桌面契约、恢复 / 触控 / Service Worker / 工具行为检查。
- Windows 原工作副本以 a3bbbbc 保存并推送。Desktop 0.1.46 x64 NSIS 构建成功（Rust release 34.55s）；验证 Desktop 确实嵌入新 sidecar，服务提供的 JS、SW 和 APK 与源文件逐字节一致，重启及监听端口变化后 hostId 不变。安装器 SHA-256：`1f01e27d13cb592bf37f7cdec0cbcb4d2ce36840653925cb1342b9d11c2fe8df`。
- Windows 下载文件夹已保存安装器与 APK；当前运行的已安装 Desktop 仍为旧版，未执行安装升级或中断用户现有会话。

没有连接可用的 Android adb 设备，未覆盖安装手机；没有主动切断用户 Wi-Fi 或更换 Windows DHCP 地址。自动化地址变化检查与编译不等同于手机真机验收。

## 2026-10-05 品牌与开源质量

Windows amd64、Go 1.22.3、Node.js 24.19.0、Chrome 154.0.8037.93。本轮执行：

- 核心检查通过（24.275s）：Go vet/test、JS 语法、49 组移动契约、17 组桌面契约、5 项触控生命周期、离线缓存边界与存储失败、9 项工具行为、文档/PNG检查。
- 浏览器回归27项通过（40.145s），无页面JS错误。新增3种手机竖屏的触控板手势说明遮挡回归。
- 原始猫咪品牌位图导出17项跨平台资源，哈希核验通过；5张文档截图来自当前页面源码和固定数据，人工查看并保留复现脚本。
- Windows sidecar、独立Go二进制与冒烟、Rust release的4项测试，以及NSIS安装包构建通过。安装器构建墙钟29.453s，未执行安装升级。
- 独立分发包首次Go并行编译停滞；app编译改为单线程后5.920s完成，重复构建4.168s，包内文档/图片/设计文件检查和二进制冒烟通过。命令与恢复参数见 `docs/TESTING.md`。
- Android构建因现有SDK元数据被其他进程占用失败（6.74s），未进入源码编译。Android五档图标和iOS 1024 RGB / Assets / XcodeGen引用静态通过；没有Android新APK或Xcode构建成功结论。
- npm根开发依赖仍有5条high，均来自同一未修复braces上游告警链；生产omit-dev和桌面npm审计为0。未执行强制大版本迁移，也未隐藏告警。

Go使用 `GOMAXPROCS=4` 和 `GOFLAGS=-ldflags=-linkmode=internal`。本机CGO关闭且缺所需C编译器，未执行race；CI配置已补跨平台检查，但本轮没有远端CI、签名、公开发布、移动真机或Windows硬件动作验收。详细命令、时间和失败原因见根目录 [result.md](../result.md)；审计资料位于源码仓库 `exp/open-source-quality-2026-10-05/`。

## 2026-10-01 界面升级

基于 `5e7a1b4`，保留现有技术栈。本轮执行：

- `npm test` 通过：Go vet / 测试、JS 语法、资源引用、49 组移动契约、17 组桌面契约、5 项触控生命周期。
- 系统 Chrome 浏览器通过 25 个场景，无 JavaScript 错误。新增浅色正文对比度、设置展开状态、空文件状态恢复、投屏表单与桌面壳视图检查。
- `npm run build:css` 通过，Tauri 设计令牌副本同步。Host / Cast 编译 CSS 由 208,929 字节降至约 69 KB。
- macOS Tauri release 构建通过，生成 `CAATV Desktop.app`。
- macOS 独立服务包构建与启动冒烟通过，验证内嵌共享样式、配对、持久化及限权浏览器访问。
- 包内设计文档、截图与许可证齐全；PowerShell 脚本语法、文档相对链接和 `git diff --check` 通过。
- 已查看手机首页、遥控、设置、文件、Host、Web 桌面、Cast 待机及原生壳浏览器截图。

使用 macOS arm64、Node.js 22.22.3 与系统 Chrome。桌面壳浏览器测试使用模拟 IPC，测试图片使用固定示例数据；不代表 Windows 系统控制或移动真机验收。此轮没有修改 Go 并发逻辑，未重复上轮竞态测试。未执行远端 CI、签名、tag 或公开发布。

截图：`artifacts/design-after`（本地回归产物）；README 的两张预览保存在 `docs/images`。

---

## 2026-09-18 开源整理验证

基于 `839b96f`；按要求等待至少 30 分钟后，从 `cdbe4da` 快进同步。任务与需求记录见根目录 todo-list 和 PRD。

## 已执行

| 项目 | 结果 |
| --- | --- |
| `npm ci`（公共 npm registry） | 通过，根项目审计 0 漏洞 |
| 桌面壳 `npm ci` | 通过，审计 0 漏洞 |
| `npm test` | 通过：Go vet / 行为、JS 语法、资源、49 组移动契约、17 组桌面契约、5 项触控生命周期 |
| `go test -race ./...` | 276 项通过 |
| 浏览器回归 | 通过：小屏、手机、横屏、桌面、草稿、错误反馈、触控、播放来源和工具页 |
| 浏览器助手单测 | 通过：报告与轮询凭据、选集、章节和精确定位 |
| Windows amd64 服务交叉编译 | 通过 |
| Windows `go vet ./...` 与控制包测试编译 | 通过；未运行 Windows 实机动作 |
| `npm run build` | macOS arm64 独立包生成成功 |
| 分发包检查 | 资源、文档、许可及相对文档链接通过；未包含运行时配置 |
| 构建服务冒烟 | 启动、内嵌页面、配对、持久化、外站拒绝和限权助手均通过，临时数据与进程已清理 |
| Tauri macOS release 构建 | 通过，生成 `.app` |
| Rust sidecar 行为测试 | 3 项通过：稳定路径更新、失败清理、内嵌服务实际启动 |
| PowerShell 打包脚本 | 语法解析通过 |
| `git diff --check` | 通过 |

## 环境与边界

本机使用 macOS arm64、Go 1.22.0、Node.js 22.22.3 和系统 Chrome。CI 使用 stable Go，并配置 Linux 核心检查及 macOS / Windows 桌面测试，但尚未推送触发托管 CI，不能声称远端流水线已通过。

未在此环境执行 Windows 硬件控制、Windows 安装器、Android / iOS 原生编译与手机实机验收。当前 Java 为 11，移动工程要求 JDK 17；原生与硬件边界在 README 和发布流程中明确保留。签名、创建 tag 和公开发布不属于本次已执行操作。

macOS 桌面壳可释放并运行服务，但系统控制执行器仍为 noop。测试和交叉编译不构成所有硬件、网站或第三方投屏 App 的兼容承诺。
