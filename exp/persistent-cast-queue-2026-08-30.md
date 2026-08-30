# 共享待播队列重启恢复实验

日期：2026-08-30

版本：static v90 / CAATV Desktop 0.1.20

目标：把待播从“当前服务内存里的共享列表”升级为可跨桌面重启和覆盖升级恢复的 Host 状态，同时保持多设备共同控制、不抢占、无需手动保存。

## 状态与恢复语义

- 每次新增、移动、批量、打乱、改目标屏、播放、自动下一条、撤销、文件重命名或失效文件清理后，最多 24 条队列自动原子写入现有 `state.json`。
- 保存内容包含稳定 ID、URL、标题、来源、原添加者、播放模式、音频设备、目标显示器、续播点和加入时间；运行时 Bilibili 地址刷新凭据故意排除，避免授权参数落盘。
- 重启恢复会重新规范 URL、去重并检查 `/api/files/media` 引用；本地文件已删除时剔除该项，再把清理后的队列写回。
- 恢复成功后创建 `电脑 · 恢复待播 · N 条内容` 的新共享修订。旧撤销快照不恢复，陈旧控制端不能跨重启撤销已经变化的状态。
- 后端返回真实 `persisted`；三端正常显示“重启后保留”，写盘失败才显示“暂未保存”。内存操作仍可继续，日志保留具体磁盘错误供 Host 排障。

## 交互取舍

- 不新增“保存队列”按钮、设置项、页面或导航；自动保存是数据安全能力，不让用户承担文件管理。
- Remote / Desktop 把状态放在已有“播放方式”摘要和弹层标题；Host 放在已有队列计数，仍按队列上下文渐进显示。
- 状态使用文字而非只靠颜色；保持 `#0B0B0C` 黑色、`#32D583` 绿色、原生 dialog 和至少 44px 操作目标。
- `ui-ux-pro-max` 的 autosave、error recovery、状态反馈、响应式与触控规则用于确定“真实写入结果 + 原地降级”的语义。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test -count=1 ./internal/store ./internal/app
npm run mobile:verify
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.20_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

## 自动化与实页结果

| 检查 | 结果 |
| --- | --- |
| Store / App 定向 | 通过；覆盖 24 条上限、清洗与复制隔离、磁盘重载、真实 App 停止再启动、顺序 / ID / 续播点恢复、清空不复活和失效本地媒体清理。 |
| 隔离服务真实重启 | 3 条队列重启后原顺序恢复；`persisted=true`、`revision=1`、`电脑 · 恢复待播 · 3 条内容`、`undoAvailable=false`。 |
| Remote 375×812 | 文档 `scrollWidth=clientWidth=360`；摘要 332×56px，弹层 358px；显示“多设备共享 · 重启后保留”，无横向溢出。 |
| Remote 812×375 | 文档 `scrollWidth=clientWidth=797`；摘要 648×56px，无溢出元素。 |
| Desktop 1280×800 | 文档 `scrollWidth=clientWidth=1265`；摘要 884.8×56px，弹层 458px，无横向溢出。 |
| Host 375×812 | 文档 `scrollWidth=clientWidth=360`；队列预览 340px，状态为“3 条 · 顺序播放 · 重启后保留”；播放方式按钮与打乱按钮均 44px。 |
| 前端契约 | 41 组通过；Store 5、Cast 20、Remote JS 153、Desktop JS 119、Host JS 73 项检查；Remote / Desktop / Host / helper JavaScript 语法和长按行为通过。 |

| Go 全量回归 | 通过；完整命令 4.759s，`cmd/caatv-server` 0.362s、`internal/app` 3.355s、`internal/control` 0.275s、`internal/store` 0.300s。 |
| Rust / release | Desktop 0.1.20 的 1 项 Rust 测试通过，4.099s；release 编译 21.14s，完整 NSIS 构建 29.866s。 |
| Tauri / NSIS | 8,358,028 bytes；SHA-256 `B898B019EF30BAE0BCB740959D37C76C62CB869DDDFAE73DB2591163069180AE`；静默安装 exit 0，3.445s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.20，23,605,760 bytes；SHA-256 `967160C2F1A1D5EE41A4E31552AB0E6FC9ADEF14759922982FCF332F81137D05`；PID 244468。 |
| 已安装服务 | 14,602,240 bytes；SHA-256 `02422A0C9E252B936F991E974A430E058D2DA74813B0B68CD1519C877B07688B`，与打包输入一致；PID 222536。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 均引用 `?v=90`，Service Worker 为 `caatv-shell-v90`；正式三端资源包含保存状态，正式 API 返回 `persisted=true`。 |

失败与修复记录：首次误用不存在的 `npm run verify:mobile`，按仓库脚本名改为 `npm run mobile:verify` 后 41 组全部通过；正式资源检查首次把 PowerShell 只读 `$Host` 当作变量名，改为任务专用 `$hostAsset` 后三端资源检查全部为 `True`。两次都未影响构建或正式运行状态。

完整发布汇总同时记录在 `result.md`。
