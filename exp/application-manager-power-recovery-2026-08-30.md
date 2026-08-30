# 应用管理静默刷新与电源恢复实验

日期：2026-08-30

版本：static v94 / CAATV Desktop 0.1.21

目标：修复应用管理轮询打断操作、关屏后无法可靠亮屏、危险电源动作缺少长按二次确认、自定义关机时间消失，以及 Host Console 信息密度过高的问题。

## 实现与交互语义

- 应用列表继续使用已有 Remote 3.5 秒、Desktop 3 秒、Host 4 秒 Host 状态轮询，但只在进程集合、PID、保护状态或操作能力真实变化时重绘。标题变化不再改变按进程名和 PID 排出的稳定顺序。
- Remote / Desktop 保留应用管理展开状态、焦点与滚动位置；Desktop 默认收起。三端执行关闭或强制结束期间暂停该区域更新，结束后只刷新一次。
- Remote、Desktop、Host 都恢复打开 / 关闭屏幕、锁定、睡眠、立即重启 / 关机，以及 1–720 分钟自定义定时重启 / 关机。计划状态来自 Host API，已有计划才显示取消入口。
- 关屏、睡眠、重启、关机和定时电源任务均需持续按住 1.2 秒。短按、抬手、指针取消、失去捕获或关闭弹层只复位进度，不发送动作；服务端同时把 `display_off` 纳入危险动作确认，防止旧客户端绕过 UI。
- Windows 亮屏同时发送异步全局 `SC_MONITORPOWER=-1` 与一组 +1 / -1 可逆相对鼠标输入；指定显示器 DDC/CI 打开失败时回退全局唤醒。异步 `SendNotifyMessageW` 避免 `HWND_BROADCAST + SendMessageW` 被无响应窗口无限阻塞。
- Host 首屏改为连接设备、电脑与电源、显示与唤醒、网络与诊断四个任务入口；仅配对设备、电源和显示器默认展开，其余区块折叠并在本地记忆。二维码压缩到 184px，三端统一为 `#0B0B0C` 黑色与 `#32D583` 绿色。
- `ui-ux-pro-max` 的渐进披露、焦点保留、危险操作防误触、触控尺寸和状态反馈规则用于确定本轮结构与交互。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/app.go internal/app/display_power_test.go internal/control/windows.go internal/control/application_manager_windows.go internal/control/application_manager_windows_test.go
npm run build:css
node scripts/verify-mobile.mjs
go test ./...
go vet ./...
cargo test --release --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cargo fmt --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml -- --check
git diff --check
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.21_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:4545/api/host/action -ContentType application/json -Body '{"type":"system","action":"display_on","confirm":false}'
```

## 自动化、实页与安装结果

| 检查 | 结果 |
| --- | --- |
| 前端契约 | 43 组通过；Remote JS 164、Desktop JS 129、Host JS 80、Windows 唤醒 5 项静态契约，主 JavaScript、helper、长按进度与选集 / 章节行为检查全部通过。 |
| Go 全量 / vet | 全仓测试通过；`cmd/caatv-server` 0.326s、`internal/app` 3.426s、`internal/control` 0.248s，Store 使用缓存；`go vet ./...` 通过，并消除旧显示器枚举回调的 `unsafe.Pointer` 告警。 |
| Rust | Desktop 0.1.21 release 测试 1 项通过，编译 1.20s；`cargo fmt --check` 通过。 |
| Host 1280×720 | 黑色背景与绿色电源强调正确；二维码 184×184px；初始 3 个区块展开、13 个折叠，折叠状态刷新后保留；顶部任务入口可展开并滚动到电源区。 |
| Remote 390×844 | 电源卡顶部约 130.8px；无横向溢出；打开屏幕、关屏、锁定、睡眠、自定义分钟、定时与立即动作完整，长按确认使用底部 sheet。 |
| Desktop 1280×720 / 760×800 | 无横向溢出；电源卡完整，自定义分钟输入 453.2×48px；760px 宽时动作与计划仍为 3 列且无溢出。 |
| 长按防误触 | Host 17 分钟、Remote 45 分钟、Desktop 21 分钟均得到正确确认文案；Desktop 快速点按确认并等待 1.4 秒后弹层仍保持打开且未执行。三页控制台均 0 error / warning。 |
| 安装态关屏 → 亮屏 | 第一版安装态调用暴露同步 `SendMessageW` 会被窗口阻塞超过 30 秒；改为异步 `SendNotifyMessageW` 后，正式版实际关屏 2 秒再亮屏成功：关屏 475ms、亮屏 351ms，均返回 `{"ok":true}`，闭环后 `/api/host` 为 200。单独亮屏冷验收为 169ms；未带确认的 `display_off` 被服务端拒绝。 |
| Tauri / NSIS | 0.1.21；8,363,990 bytes；SHA-256 `03C6584A5C80196F9234AAE39869163B435AB742437D0353EA1AAE2C8E293D51`；最终构建约 29 秒，静默安装 exit 0。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.21；23,667,712 bytes；SHA-256 `CD525C0E989C98371BF763D06B8491CE3E5A59ED0EE11ECE5E976A9CB2D95FD5`；PID 240104。 |
| 已安装服务 | 14,664,192 bytes；SHA-256 `F32532FFE5A02E7C78BC4AAE5F010482E123BBB425EBCB0807F21143370A1552`，与打包输入一致；PID 256820。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；DLNA、FCast 与 mpv 为可用；Remote、Desktop、Host、Cast 均引用 `?v=94`，Service Worker 为 `caatv-shell-v94`。 |

## 失败与修复记录

- 正式安装后的首次 `display_on` 验收超过 30 秒没有返回，而 `/api/host` 仍正常，定位到只有该执行 goroutine 阻塞在同步广播。改用异步系统消息后重新构建、覆盖安装，重复调用 169ms 成功。
- 首次汇总安装文件时 PowerShell 把 `foreach` 结果直接接到管道导致解析错误；改为先保存 `$records` 再格式化输出，不影响安装与服务状态。
- 隔离 UI 服务因正式服务已占用 FCast 46899，仅用于 Web 页面和交互验收；正式覆盖安装后单独确认 FCast 46899、DLNA 与 mpv 均可用。

完整发布汇总同时记录在 `result.md`。
