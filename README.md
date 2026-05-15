# CAATV

CAATV（Computer as a TV）是一个面向大屏娱乐和沙发场景的局域网遥控 MVP。当前实现采用：

- 手机端：内嵌静态 H5 / PWA
- 电脑端：Go 本地 HTTP + WebSocket 服务
- 通信：扫码配对 + WebSocket 高频指针事件 + HTTP 低频动作指令
- 一期范围：局域网、单主控、Windows 优先

## 当前实现

- 二维码配对
- 手机端触摸板
- 单击 / 双击 / 右键 / 拖拽锁定 / 双指滚动
- 键盘文本输入与常用按键
- 浏览器快捷控制
- 音量 / 媒体控制
- TV Mode 启动入口
- 启动器
- 遥控盘 / 触控板双模式
- 三指拖动与控制端持久化触控配置
- 定时关机自定义分钟数 / 状态 / 取消
- 显示器亮度预设与开关屏幕
- 锁屏 / 睡眠 / 重启 / 关机二次确认
- 桌面 Host Console：二维码、地址、配对设备、主控状态、最近事件
- 桌面大屏页：`/desktop`
- Tauri 桌面壳骨架：`desktop/tauri-shell`

## 项目结构

```text
cmd/caatv-server/      Go 入口
internal/app/          HTTP / WebSocket 服务与动作路由
internal/control/      Windows 执行层与非 Windows 降级实现
internal/store/        配对设备、启动器、TV Mode 配置持久化
ui/static/             手机端 PWA 与桌面 Host Console 静态资源
TODO.md                需求拆解与迭代清单
caatv_requirements_for_codex.md
```

## 架构说明

### 技术栈选择

- `Go`：直接做本地常驻服务、配对、路由和静态资源托管，部署最轻。
- `原生 H5 / PWA`：本轮优先把 MVP 闭环做通，不引入前端构建链；后续可平滑迁移到 React。
- `WebSocket`：处理触摸板鼠标移动、滚动、拖拽等高频指令。
- `HTTP JSON API`：处理配对、快捷键、文本输入、启动器和系统动作等低频指令。

### 电脑端与手机端通信架构

1. 电脑端启动后开放本地 HTTP 服务。
2. Host Console 展示局域网地址、二维码和配对码。
3. 手机扫码打开 H5，输入或自动带入配对码完成首次绑定。
4. 手机保存 `token` 到本地。
5. 手机通过 WebSocket 建立主控会话。
6. 高频输入走 WebSocket，其他动作走 HTTP。

### 设备发现与配对方案

- 一期实现：二维码 + 手动访问局域网地址 + 配对码
- 当前未实现：mDNS / UDP 自动发现
- 配对成功后持久化到 `.caatv/state.json`
- 同时仅允许一个手机持有主控 WebSocket

### 核心页面清单

- 手机端：
  - 连接页
  - 遥控主页
  - 触摸板页
  - 键盘输入页
  - 浏览器控制页
  - 媒体控制页
  - 启动器 / TV Mode 页
  - 系统与设置页
- 电脑端：
  - Host Console（二维码、配对状态、设备列表、最近事件）
  - Desktop Page（大屏主页、启动器、TV Mode、本机系统动作）

### 关键交互

- 下半屏大触控区，适合单手拇指滑动
- 左缘右滑：浏览器后退
- 右缘左滑：浏览器前进
- 底部上滑：显示桌面
- 双指上下滑：滚动
- 双指轻点：右键
- 三指拖动：左键按住拖动
- 遥控盘模式：D-pad + OK，OK 可按住拖动鼠标

## 运行

```bash
go run ./cmd/caatv-server
```

默认监听 `0.0.0.0:4545`。

- 手机端入口：`/`
- 桌面 Host Console：`/host`
- 桌面大屏页：`/desktop`

可选参数：

```bash
go run ./cmd/caatv-server --addr :4545 --data-dir .caatv --name 客厅电脑
```

也可以直接用脚本：

```bash
./scripts/run.sh
./scripts/run-local.sh
```

- `run.sh`：监听 `:4545`，适合手机同局域网访问
- `run-local.sh`：监听 `127.0.0.1:4545`，适合只在当前电脑预览

Windows 源码运行脚本：

```powershell
.\scripts\run-windows.ps1
```

```bat
scripts\run-windows.bat
```

Windows 脚本默认会先构建 `.caatv\bin\caatv-local.exe`，再后台启动服务、写入 `.caatv\caatv.pid` 和 `.caatv\logs\`，并快速返回。需要前台调试时使用：

```powershell
.\scripts\run-windows.ps1 -Foreground
```

## Windows 打包 EXE

当前项目已经把前端静态资源内嵌进 Go 二进制，打包结果是单个 `caatv.exe`，不依赖额外前端文件。

### 在 Windows 上打包

```powershell
.\scripts\build-windows.ps1
```

或：

```bat
scripts\build-windows.bat
```

### 在 macOS / Linux 上交叉打包 Windows EXE

```bash
./scripts/build-windows.sh
```

默认产物：

- `dist/caatv-windows-amd64/caatv.exe`
- `dist/caatv-windows-amd64/start-caatv.bat`
- `dist/caatv-windows-amd64/start-caatv.ps1`
- `dist/caatv-windows-amd64/README.md`
- `dist/caatv-windows-amd64.zip`

## Tauri 桌面壳

桌面壳位于：

- `desktop/tauri-shell`

它的职责是：

- 启动本地 Go sidecar
- 载入 `http://127.0.0.1:4545/desktop`
- 把桌面主页作为电视端外壳使用

当前已提供：

- `desktop/tauri-shell/scripts/prepare-sidecar.mjs`
- `desktop/tauri-shell/src-tauri/*`
- `desktop/tauri-shell/ui/*`

从仓库根目录启动桌面壳开发模式：

```bash
./scripts/run-tauri-dev.sh
```

Windows 开发模式：

```bat
scripts\run-tauri-dev.bat
```

从仓库根目录打包桌面壳：

```bash
./scripts/build-tauri-app.sh
```

Windows 打包桌面壳：

```bat
scripts\build-tauri-app.bat
```

Windows bat 脚本仅在缺少 `node_modules` 时执行 `npm ci --no-audit --no-fund`；如需强制重装依赖，先设置 `CAATV_NPM_INSTALL=1`。随后会调用 `desktop/tauri-shell/scripts/prepare-sidecar.mjs` 生成 Tauri sidecar。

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

如需额外打 DMG 包，可在 `desktop/tauri-shell` 下执行 `npm run tauri:build:dmg`。

如果只使用 Go 常驻服务打包产物，在 Windows 机器上直接双击：

```bat
start-caatv.bat
```

Go 常驻服务也可以命令行启动：

```bat
caatv.exe --addr :4545 --data-dir .caatv --name 客厅电脑
```

## 配置

程序首次启动会自动生成：

- `.caatv/state.json`

其中包含：

- 已配对手机
- 启动器清单
- TV Mode 配置

当前支持的启动器类型：

- `url`
- `command`

## Windows 执行层

- Windows：执行真实鼠标、键盘、媒体和系统动作
- 非 Windows：进入 `noop` 演示模式，方便 UI 和协议联调，但不会实际控制系统

## 风险与规避

- Windows 输入模拟覆盖面有限：优先保证浏览器、常见视频站和基础系统动作。
- 当前无 mDNS：通过二维码和局域网地址兜底。
- 当前单主控策略无桌面确认弹窗：先以“谁连上 WebSocket 谁主控”的方式保证不会多人抢控制。
- 当前 TV Mode 以“启动目标 + F11”落地，不做复杂应用识别。

## 后续扩展

- mDNS / Bonjour 自动发现
- 桌面托盘常驻与开机自启
- 多布局自定义面板
- 外网访问
- 蓝牙辅助发现
- React / RN 前端重构
