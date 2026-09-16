# 小猫主题图标与桌面服务启动诊断（2026-09-08）

## 问题与根因

- 安装态 Desktop 0.1.29 长时间停在“服务启动中”，20 秒后只显示启动超时。
- 直接启动 `%LOCALAPPDATA%\com.zeiion.caatv.desktop\sidecar\caatv-server.exe --help` 失败，Windows 返回系统错误 225：“文件包含病毒或潜在的垃圾软件”。
- Windows Defender 保护历史记录把该路径识别为 `Trojan:Win32/Bearfoos.A!ml`；同一时段桌面壳还出现 `Trojan:Win32/Bearfoos.B!ml` 记录。记录的是安全产品检测结果，本实验不把它推断为误报。
- 桌面前端用 `Promise.allSettled` 等待 `ensure_sidecar`，导致原始启动错误被吞掉；随后固定轮询 40 次才生成笼统的“启动超时”。错误状态下的 5 秒健康轮询还会继续尝试恢复，造成被拦截文件反复写入与隔离。

## 修复

- `ensure_sidecar` 失败现在直接终止启动等待并保留具体错误；错误清除前后台轮询不再自动拉起，用户仍可用“重启本机服务”显式重试。
- Rust 针对 Windows 错误 225 返回包含“Windows 安全中心 / 保护历史记录 / 检测代码 225”的操作指引。
- sidecar 成功创建但立即退出时，桌面前端会立即显示退出状态和日志路径，不再等待 20 秒。
- 诊断复制内容新增 `启动错误` 字段。README 记录核对流程，明确无需关闭实时保护或添加目录排除项。
- Web SVG、PWA、Desktop UI、托盘与安装包 PNG/ICO 统一为黑色背景、`#32D583` 绿色的小猫主题；缓存升级为 static v106，Desktop 升级为 0.1.30。

## 可复现命令与结果

```powershell
& "$env:LOCALAPPDATA/com.zeiion.caatv.desktop/sidecar/caatv-server.exe" --help
Get-MpThreatDetection | Where-Object { ($_.Resources -join ' ') -match 'caatv' }
Get-MpThreat | Where-Object { $_.ThreatID -in 2147731250,2147731849 }

node --check desktop/tauri-shell/ui/app.js
node scripts/verify-desktop-shell.mjs
node scripts/verify-mobile.mjs
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
go test ./internal/app -count=1 -timeout 90s
go test ./internal/control -count=1 -timeout 90s

cd desktop/tauri-shell
npm run tauri:build
Start-MpScan -ScanType CustomScan -ScanPath src-tauri/target/release
```

| 检查 | 结果 |
| --- | --- |
| 启动复现 | 失败，Windows 系统错误 225；确认不是 HTTP 健康检查慢，而是 sidecar 进程未创建 |
| Desktop 前端契约 | 17/17 通过，约 0.49 秒 |
| Mobile / Web 契约 | 50 组通过，约 2.78 秒 |
| JavaScript 语法 | 通过 |
| Rust 单测 | 2/2 通过，首次增量编译约 22.83 秒；覆盖稳定 sidecar 路径与 Defender 225 文案 |
| Go 定向 | `internal/app` 通过（3.557 秒）；`internal/control` 通过（2.053 秒） |
| Go 全量 / vet | 两次运行在本机长时间没有新增输出，手动终止；本轮未修改 Go 源码，不阻塞图标与桌面壳修复 |
| 图标 | PNG 256×256 RGBA；ICO 含 16/24/32/48/64/128/256 七档；人工检查可辨识为闭眼小猫 |
| Desktop 构建 | 0.1.30 release 与 NSIS 构建通过；Rust release 阶段 34.97 秒 |
| NSIS | 9,248,059 bytes；SHA-256 `778CDC25595E5667B6B87C4A73F453DC5C9AE93ECAE8DDD93935F037085B3F18` |
| Defender 自定义扫描 | 对 `src-tauri/target/release` 完成扫描，扫描后最近 15 分钟无新增检测记录 |
| 安装态 | 静默覆盖安装退出码 0；安装文件版本 0.1.30，SHA-256 `0D949EDA8A021E7EE04E3A1F6330C8C79E04281076F000CBEECE7A6DFCB5B478` |
| 安装态运行 | Desktop 与 sidecar 均在运行；4545 / 46899 正常监听；`/api/desktop-shell` 与 `/remote` 返回 200，Remote 引用 static v106 与 `icon.svg?v=106` |
| 安装态图标 | 从 `C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe` 提取关联图标并人工检查，16px 小尺寸仍可辨识为绿色小猫 |

## 当前边界

- Defender 中旧路径对应的 `Trojan:Win32/Bearfoos.A!ml` 仍显示活动。没有恢复被隔离文件，没有关闭实时保护，也没有添加排除项。
- 首次自动运行安装态桌面程序的调用被执行环境审批策略拒绝，没有绕过该限制。随后安装态进程成功启动并通过端口、HTTP、版本和资源检查；未额外控制窗口做视觉截图。
