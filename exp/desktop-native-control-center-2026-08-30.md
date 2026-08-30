# 桌面原生控制中心实验（2026-08-30）

## 目标

旧 Tauri 窗口同时展示桌面壳导航、服务运维栏、Web / Host / Cast 地址栏和完整网页 iframe。用户进入桌面端后仍然面对一套网页产品，且外层青绿色与内层 CAATV 黑绿色视觉不一致。本次目标是让主窗口承担真正的桌面职责，而不是继续包装网页。

## 信息架构

| 桌面任务区 | 主职责 | 不再承担的职责 |
| --- | --- | --- |
| 总览 | 本机服务、投屏接收、手机在线、协议状态、最近事件、常用桌面动作 | 不展示网页自身的接收 / 媒体库 / 设备 / 设置导航 |
| 接收与配对 | 当前投屏、6 位配对码、二维码、已配对手机、DLNA / FCast / mpv / 局域网发现 | 不复制完整 Host 管理功能 |
| 桌面设置 | 服务守护、PID / 重启、开机自启、托盘、全屏、诊断 | 不把本地 URL 当浏览器地址栏 |
| 网页工具 | Remote、Host Console、Cast 三个用途明确的系统浏览器入口 | 不在主窗口 iframe 内切换 |

视觉继续使用 CAATV 的 `#0B0B0C` 背景、`#1C1C1E` 表面与 `#32D583` 状态 / 主动作色。组件只使用轻量边框、11–20px 分层圆角和线性 SVG 图标，没有渐变、emoji 图标或大面积阴影。

## 实现与安全边界

- 删除 `iframe`、旧路线标签栏、URL 条、页面重载和自动 Cast iframe 跳转。
- 新增只供桌面壳读取的 `GET /api/desktop-shell`。响应只包含设备身份、配对摘要、Cast、待播数量、接收协议、发现数量和最近 6 条事件，不枚举完整应用 / 显示器 / 媒体管理数据。
- 接口只接受本机请求；只对 `http://tauri.localhost` 与 `tauri://localhost` 返回 CORS 许可；配对设备 token 继续由 Store 层清除。
- Rust 健康检查由约 20KB 的 `/api/host` 改为约 3KB 的 `/api/desktop-shell`，避免健康轮询触发完整 Windows 状态枚举。
- Web / Host / Cast 仍经过 Rust 的本机 URL 白名单并交给系统浏览器打开。

## 安装态问题与修复

首次 0.1.22 安装后，Windows 实页一直显示“服务启动中”。服务日志表明旧 Rust 健康检查每次请求 `/api/host` 约需 0.7–0.85 秒，而 TCP 超时为 0.75 秒，因此接口虽然返回 200，桌面壳仍会误判超时。改用轻量 `/api/desktop-shell` 后重新构建、覆盖安装，安装实页在启动后正确显示“本机接收已就绪”，并加载 11 台已配对设备及 DLNA / FCast / mpv 状态。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check desktop/tauri-shell/ui/app.js
npm run desktop-shell:verify
go test -count=1 ./internal/app -run DesktopShell -v
go test -count=1 ./...
go vet ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cargo fmt --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml -- --check
git diff --check

cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.22_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/api/desktop-shell -Headers @{Origin='http://tauri.localhost';Accept='application/json'}
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 桌面壳静态契约 | 13 / 13 通过；确认 0 个 iframe、三任务区、外部网页工具、桌面操作、黑灰绿令牌、44px 操作目标、焦点与减少动态效果。 |
| 状态接口单测 | 通过；覆盖本机 200、可信 Tauri CORS、恶意 Origin 不授权、外部地址 403、设备 token 清除与最多 6 条事件。 |
| Go 全量 | 通过；总用时 5.515 秒，`internal/app` 3.216 秒。`go vet ./...` 通过。 |
| Rust | 0.1.22 的 1 项测试通过；首次完整测试 3.840 秒，最终增量测试通过。 |
| 响应体 | Desktop Shell 3,244 bytes；Host 20,855 bytes，完整 Host 响应约为轻量接口的 6.4 倍。 |
| 本机请求 5 次 | Desktop Shell 0.9–158.2ms，平均 32.5ms；Host 6.3–855.0ms，平均 176.7ms。 |
| 浏览器视觉 | 1600×960：文档与 body 宽 1600px、0 iframe、无横向溢出；760×800：侧栏 76px、主区 684px、无横向溢出，复用同一套内容。控制台 0 error / warning。 |
| Windows 安装实页 | 总览、接收与配对、桌面设置三页真实可切换；状态为 ready，局域网地址、11 台配对设备、二维码、DLNA / FCast / mpv、开机自启、PID 和诊断均正确显示。 |
| NSIS | 0.1.22；8,384,302 bytes；SHA-256 `8DCCC61C1066BA5A3E27F58AB324761F3CF5E93645C515DBCF64CBBE04AF51CC`；最终构建 27.624 秒，静默安装 4.124 秒、exit 0。 |
| 已安装桌面壳 | 0.1.22；23,691,776 bytes；SHA-256 `E036B0D1565BEDB570B38A3D5848CD364256AE701B919512331C2C476FD684EA`；PID 35112。 |
| 已安装服务 | 14,681,600 bytes；SHA-256 `75D7B8EFBCF632D56FFCFF0802FB3BBBC4ABB99FB0867FFB20482A7DFFABE834`；PID 270784；TCP 4545 / 46899 正常监听。 |

## 后续候选

如果继续增加桌面专属能力，优先在总览中加入“当前投屏的小型原生播放状态”和 Windows 通知 / 托盘菜单，不恢复 iframe，也不复制网页端完整控制台。
