<p align="center">
  <img src="docs/images/icon.png" width="112" height="112" alt="CAATV 应用图标">
</p>

# CAATV · Computer as a TV

[English](README.md) · **简体中文**

在 Mac、Windows 或 Linux 电脑上运行影音接收服务，用同一 Wi-Fi 下的手机投屏和管理播放队列。

CAATV（Computer as a TV）提供手机网页和原生 App。Windows 接收端还支持用手机移动鼠标、输入文字、控制系统媒体和应用音量。无需云账户，配对和配置保存在电脑本地。

[快速开始](#从源码启动) · [使用与排障](docs/USAGE.md) · [架构](docs/ARCHITECTURE.md) · [参与贡献](CONTRIBUTING.md) · [安全](SECURITY.md) · [GPLv3 许可](LICENSE)

**项目状态：持续开发中。** Windows 是实际系统控制的目标平台；移动原生工程、不同硬件和第三方投屏客户端的验证范围各不相同。仓库中的构建脚本不表示对应安装包已经公开发布，具体检查以 [验证记录](docs/VERIFICATION.md) 和 [result.md](result.md) 中的日期、环境和命令为准。

## 能做什么

- **Windows 系统遥控**：方向键、触控板、键盘和按当前播放来源显示的控制。支持多台已配对手机共同操作。
- **内容投屏**：提交媒体链接、上传本地音视频、维护待播队列、收藏和历史记录；支持播放进度、音量、倍速及来源实际提供的能力。
- **Windows 媒体与声音**：查看系统媒体会话，按应用播控、调节音量、选择声音输出，并在声音聚焦结束后恢复先前音量。
- **大屏和设备管理**：显示器识别与移屏、启动器、宏命令、定时电源操作、文件传输和 Wake-on-LAN。
- **B 站弹幕**：在支持的投屏中，使用手机遥控页向接收屏发送本地弹幕。观看视频已有弹幕时可在电脑打开 B 站官方播放器；向站内发弹幕可在手机打开同一视频。
- **接收协议**：CAATV Cast、DLNA / UPnP、FCast，以及 DIAL 的 CAATV 应用入口。协议和站点兼容性见 [使用与排障](docs/USAGE.md)。
- **原生壳**：桌面窗口关闭后，托盘继续管理服务，意外退出时按退避间隔重启，并支持 Windows 开机自启；Android / iOS 工程提供局域网发现、WebView 和系统媒体控件。

手机界面采用“首页 / 遥控 / 投屏 / 更多”四个入口。复杂配置从“更多”进入 Host 工具页。项目已移除手表专用模式，小屏和横屏使用同一套完整遥控界面。

## 界面与设计

网页界面默认浅色，可通过顶部主题按钮切换暗色并记住选择。常用遥控直接可达，屏幕、声音和维护设置按需展开。手机网页、接收器、Host 工具和桌面壳共用设计令牌。

[产品原则](PRODUCT.md) · [设计规范](DESIGN.md) · [界面整理记录](docs/DESIGN_REVIEW.md)

<table>
  <tr>
    <th>手机首页</th>
    <th>触控与遥控</th>
  </tr>
  <tr>
    <td><img src="docs/images/remote-home.png" width="280" alt="CAATV 手机首页：已连接电脑、打开遥控和投屏入口"></td>
    <td><img src="docs/images/remote-controls.png" width="280" alt="CAATV 手机遥控：方向键、触控板和键盘入口"></td>
  </tr>
</table>

![CAATV 桌面接收器：接收就绪、示例配对码与连接入口](docs/images/receiver-desktop.png)

<details>
<summary>查看电脑上的 Host 控制台</summary>

![CAATV Host 控制台：连接、设备和系统工具](docs/images/host-console.png)

</details>

截图由当前页面源码在浏览器中渲染，使用固定示例数据，不包含私人媒体、真实配对凭据或硬件验收结论。复现命令、数据来源与图片元数据见 [截图维护](docs/SCREENSHOTS.md)。

## 支持范围

| 环境 | 当前用途 |
| --- | --- |
| Windows | 实际电脑控制、媒体会话、显示器和音频功能的主要目标平台 |
| macOS | 可运行 CAATV Desktop.app 或独立服务，供手机配对、提交媒体和管理队列。鼠标、键盘、显示器和系统音频控制尚未实现 |
| Linux | 可运行独立接收服务与网页；系统控制使用演示执行器 |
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

`Local` 只绑定 HTTP 到本机，仍会启动局域网发现与 FCast。完全关闭网络发现和 FCast 的页面开发方式见 [仅本机 HTTP 模式](docs/USAGE.md#仅本机-http-模式)。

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
5. 在“投屏”提交链接或上传音视频。连接 Windows 时，还可以在“遥控”使用触控板和键盘。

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

浏览器截图与结果写入 `artifacts/ui-review/`；测试使用临时目录和固定示例数据。实际检查记录见 [验证记录](docs/VERIFICATION.md) 与 [result.md](result.md)，变更见 [CHANGELOG](CHANGELOG.md)。更多运行方式和验证边界见 [贡献指南](CONTRIBUTING.md) 与 [测试说明](docs/TESTING.md)。README 图片通过 `npm run docs:screenshots` 单独生成。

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

模块职责与数据流见 [架构说明](docs/ARCHITECTURE.md)。当前任务维护在 [TODO.md](TODO.md)，可复现验证和实验汇总在 [result.md](result.md)；产品需求见 [PRD](caatv_requirements_for_codex.md)，较早的任务记录见 [todo-list.md](todo-list.md)。`exp/` 保留按日期归档的调查、脚本和证据，历史记录不代表当前版本的功能或验收结果。

## 贡献与许可

欢迎提交可复现问题和完整功能修复。请先阅读 [贡献指南](CONTRIBUTING.md)，为实际行为提供测试，并同步变更涉及的需求和文档。

- 使用问题与缺陷：先查阅 [使用与排障](docs/USAGE.md)，然后在 [仓库 Issues](https://gitee.com/Zeiion/caatv/issues) 提供版本、复现步骤和脱敏日志。
- 界面问题：附上屏幕尺寸、浏览器版本、操作步骤，以及不含私人信息的截图。
- 安全问题：遵循 [私下报告方式](SECURITY.md#报告问题)，不要在公开 issue 上传可用凭据或漏洞利用细节。
- 社区交流：遵循 [行为准则](CODE_OF_CONDUCT.md)。项目不承诺固定回复时限。

Copyright © 2026 Zeiion 和 CAATV 贡献者。当前项目代码按 [GNU GPL 第 3 版](LICENSE)（`GPL-3.0-only`）分发。自本次许可变更起，分发本项目或其修改版的安装包时，须按 GPLv3 向接收者提供对应源码及许可。此前按 MIT 发布的版本继续适用[原 MIT 条款](licenses/CAATV-MIT-legacy.txt)。第三方组件保留各自许可证，说明见 [第三方组件](THIRD_PARTY_NOTICES.md)。
