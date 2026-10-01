# CAATV

把连接大屏的 Windows 电脑变成可以用手机操控的影音终端。

CAATV（Computer as a TV）在电脑上运行本地服务，手机通过同一局域网打开网页或原生 App，完成触控板操作、键盘输入、媒体控制和内容投屏。无需云账户，配对和配置保存在电脑本地。

## 能做什么

- **手机遥控**：方向键、触控板、键盘和按当前播放来源显示的控制。支持多台已配对手机共同操作。
- **内容投屏**：提交媒体链接、上传本地音视频、维护待播队列、收藏和历史记录；支持播放进度、音量、倍速及来源实际提供的能力。
- **Windows 媒体与声音**：查看系统媒体会话，按应用播控、调节音量、选择声音输出，并在声音聚焦结束后恢复先前音量。
- **大屏和设备管理**：显示器识别与移屏、启动器、宏命令、定时电源操作、文件传输和 Wake-on-LAN。
- **接收协议**：CAATV Cast、DLNA / UPnP、FCast，以及 DIAL 的 CAATV 应用入口。协议和站点兼容性见 [使用与排障](docs/USAGE.md)。
- **原生壳**：Tauri 桌面壳负责服务启动、托盘和 Windows 开机自启；Android / iOS 工程提供局域网发现、WebView 和系统媒体控件。

手机界面采用“首页 / 遥控 / 投屏 / 更多”四个入口。复杂配置从“更多”进入 Host 工具页。项目已移除手表专用模式，小屏和横屏使用同一套完整遥控界面。

## 界面与设计

暖白界面以手机操作为先，常用遥控直接可达，屏幕、声音和维护设置按需展开。手机、接收器、Host 工具和桌面壳共用设计令牌，不依赖外部字体或在线样式服务。

[产品原则](PRODUCT.md) · [设计规范](DESIGN.md) · [界面整理记录](docs/DESIGN_REVIEW.md)

<p><img src="docs/images/remote-light.png" width="250" alt="CAATV 手机首页，暖白背景与遥控入口"></p>

![CAATV 桌面接收器](docs/images/receiver-light.png)

截图来自浏览器回归的固定示例数据。

## 支持范围

| 环境 | 当前用途 |
| --- | --- |
| Windows | 实际电脑控制、媒体会话、显示器和音频功能的主要目标平台 |
| macOS / Linux 服务 | 开发、协议与页面验证；系统动作使用 noop 演示执行器，不会实际遥控这些系统 |
| 手机浏览器 / PWA | 主要遥控入口，无需安装 App；部分浏览器能力依赖 HTTPS 或系统支持 |
| Android / iOS | 原生发现与媒体控制工程；构建和设备限制见 [移动端文档](mobile/README.md) |

投屏是让电脑播放内容，不是手机屏幕镜像。DRM、付费内容、登录态、临时链接及网站改版可能限制播放。mpv 可用时用于直链媒体播放；缺少 mpv 时降级到 HTML5 接收页，其格式支持取决于浏览器。显示器 DDC/CI、应用声音路由和原生系统媒体需要目标设备验证。

## 使用独立服务包

解压对应平台压缩包后，在该目录运行 Windows 的 `caatv.exe`，或 macOS / Linux 的 `./caatv`。默认监听 4545 端口，随后在电脑打开 `http://127.0.0.1:4545/host`。独立包已内嵌页面，无需安装 Node.js 或 Go。关闭终端中的服务使用 Ctrl+C；后台启动可用包内 `caatv.ps1` / `caatv.sh` 的 `package-start` 和 `stop` 命令。

下文源码开发命令需要完整 Git 仓库，不在独立运行包中执行。

## 从源码启动

需要 Go 1.22 或更新版本、Node.js 22 或更新版本和 npm。生产构建建议使用仍受维护的 Go 工具链。

```bash
git clone https://gitee.com/Zeiion/caatv.git
cd caatv
npm ci
npm run dev -- --local
```

上述 `--local` 参数用于 macOS / Linux 本机开发。Windows PowerShell 使用：

```powershell
npm ci
npm run dev -- -Local
```

打开 [本机控制台](http://127.0.0.1:4545/host)。需要手机连接时，去掉 `--local` / `-Local`，服务默认监听 `:4545`；允许系统防火墙在家庭专用网络接收连接，然后在手机打开控制台显示的局域网地址或扫描二维码。

也可以直接运行 Go 服务，静态资源会嵌入二进制：

```bash
npm run build:css
go run ./cmd/caatv-server -addr :4545 -data-dir .caatv
```

macOS / Linux 上启动成功不代表 Windows 控制功能已经通过实机验证。

## 第一次连接

1. 电脑和手机连接同一可信局域网。
2. 在电脑打开 `/host`，确认地址与接收状态。
3. 手机扫码，或输入 `http://电脑IP:4545/remote`。
4. 默认可信局域网模式允许免码配对；关闭后，新设备必须输入电脑上显示的配对码。
5. 在“遥控”操作电脑，在“投屏”提交链接或上传音视频。

配对设备拥有控制电脑的权限。请只在可信网络运行，不要把服务端口映射到公网。关闭免码配对、设备解绑、浏览器助手凭据及协议边界见 [安全说明](SECURITY.md)。

| 页面 | 用途 |
| --- | --- |
| `/remote` | 手机日常遥控和投屏 |
| `/desktop` | 大屏接收状态与当前播放 |
| `/host` | 本机配对、设备、文件、显示器和诊断工具 |
| `/cast` | HTML5 投屏接收页 |

## 开发和检查

```bash
npm test                 # Go vet、Go 测试、JS 语法、资源引用和功能契约
npm run test:race        # Go 并发检查，需要支持 race 的本地工具链
npx playwright install chromium
npm run test:ui          # 手机、小屏、横屏与桌面的浏览器回归
npm run build:css        # 修改 Tailwind 源文件后重新生成 CSS
```

浏览器截图与结果写入 `artifacts/ui-review/`。测试不会修改真实用户配置。本轮实际检查记录见 [验证记录](docs/VERIFICATION.md)，变更见 [CHANGELOG](CHANGELOG.md)。更多运行方式和验证边界见 [贡献指南](CONTRIBUTING.md) 与 [测试说明](docs/TESTING.md)。

## 构建

```bash
npm run build           # 当前平台的独立 Go 服务压缩包
npm run package:start   # 启动打包产物
npm run status
npm run logs
npm run stop
```

Windows 默认生成 `dist/caatv-windows-amd64/caatv.exe` 和 `.zip`；macOS / Linux 生成 `dist/caatv-<goos>-<goarch>/caatv` 和 `.tar.gz`。

Tauri 桌面壳还需要 Rust 及平台构建依赖：

```bash
npm run tauri:dev
npm run tauri:build
```

Windows 桌面用户入口为 `caatv-desktop-shell.exe`，内嵌 Go sidecar 由桌面壳释放和管理。更新服务代码后需要重新构建整个桌面壳。发布前检查、签名及移动端打包见 [发布流程](docs/RELEASING.md)。

## 项目结构

```text
cmd/caatv-server/       服务进程、日志和退出管理
internal/app/          路由、访问控制、动作编排、投屏与发现协议
internal/control/      Windows 系统实现与非 Windows 演示实现
internal/store/        配对、配置和播放记录持久化
ui/static/             手机、Host、大屏与接收页面
mobile/                Android / iOS 原生工程
desktop/tauri-shell/   桌面壳与 sidecar 构建
scripts/               开发、打包和验证入口
docs/                  架构、使用、测试与发布说明
```

模块职责与数据流见 [架构说明](docs/ARCHITECTURE.md)。需求维护在 [PRD](caatv_requirements_for_codex.md)，任务记录在 [todo-list.md](todo-list.md)。历史实验记录位于 `exp/`，不代表当前版本的功能或验收结果。

## 贡献与许可

欢迎提交可复现问题和完整功能修复。请先阅读 [贡献指南](CONTRIBUTING.md)，为实际行为提供测试，并同步变更涉及的需求和文档。

项目源码使用 [MIT License](LICENSE)。第三方组件保留各自许可证，说明见 [第三方组件](THIRD_PARTY_NOTICES.md)。
