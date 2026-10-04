# Windows 投屏与 B 站接力 — 2026-10-01

基线：`origin/main` / `51eeed8`。`git fetch origin` 后 `git merge --ff-only origin/main` 成功；保留原有 TODO/result 与临时文件。产出 Desktop 0.1.36，未提交/推送。

## 根因与行为

1. PATH 的 mpv 解析到 mpv.com 控制台包装器，包装器再启动实际 mpv.exe。关闭包装器不能可靠清理实际播放器。优先同目录 exe，并使用 Windows CREATE_NO_WINDOW；不设置会隐藏视频窗口的 HideWindow。
2. `shouldLaunchCastReceiver` 原本对所有后端套用 HTML5 心跳复用逻辑。刚播完或正在播放的 mpv 有新鲜心跳，新投屏被跳过启动。mpv 现在每次新会话均启动；HTML5 仍复用轮询接收页。
3. NVA 之前只发播放初始状态。新增 500ms 状态同步，发送秒级 OnProgress 和状态 3/4/5/6/7；同一自然结束只通知一次，重连不重放旧 EOF。已有本地队列/循环先按既有状态机推进，否则手机决定下一项。串行执行发送端命令避免慢取流覆盖后到的停止/换片；支持 SwitchQn 别名。
4. mpv 正常退出也可能是用户关闭窗口，不能当作 EOF。使用 keep-open=yes 保持 EOF 可观测，由 IPC eof-reached 确认结束，清理进程并推进。无 EOF 的成功退出映射 stopped；异常退出沿用 error 恢复逻辑。本集结束定时保留内部禁止连播标记。

协议字段依据：[Macast 作者的原始 NVA 抓包分析](https://www.xfangfang.cn/028)。这里只实现发送端接力通知，不爬取推荐列表，不承诺没有下一项或手机断开后仍能自动播放。

## 复现命令与结果

在仓库根目录 PowerShell：

```powershell
$env:CGO_ENABLED='0'
$env:GOTOOLCHAIN='local'
$env:GOMAXPROCS='4'
$env:GOFLAGS='-ldflags=-linkmode=internal'
npm test

# 可选实机测试：会打开播放器，播放两段本地生成的 2 秒静音 WAV，第三段提前退出。
$env:CAATV_MPV_EOF_TEST='1'
go test -ldflags=-linkmode=internal ./internal/app -run TestMPVRealEOFAndUserClose -count=1 -v -timeout=40s
Remove-Item Env:CAATV_MPV_EOF_TEST

$env:PATH="$env:USERPROFILE\.rustup\toolchains\stable-x86_64-pc-windows-msvc\bin;$env:PATH"
npm run tauri:build
node scripts/smoke-server.mjs desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe
git diff --check
```

| 验证 | 结果 | 时间/范围 |
| --- | --- | --- |
| Go vet / 全包单元测试 | 通过 | 最终 app 1.930s、cmd 0.283s、control 0.176s、store 缓存 |
| 页面 JS 语法 / 资源引用 | 通过 | 11 个资源、4 个页面 |
| 移动 / 桌面契约 / 触控生命周期 | 通过 | 49 组 / 17 项 / 5 项 |
| NVA 实际二进制帧编解码测试 | 通过 | PlayUrl→进度→暂停→EOF→下一项、重复 EOF、重连、停止、过期会话 |
| 状态映射 / 定时结束 / Windows 启动 | 通过 | error 不作 EOF，定时结束禁止发送端连播；exe 优先及控制台标志 |
| 真实 Windows mpv | 通过 | 6.05s；连续两段 ended、第三段主动 quit 为 stopped；Go 包总计 6.193s |
| 最终 Tauri / NSIS | 通过 | release 编译 18.26s，0.1.36 x64 安装包 |
| 打包服务烟雾 | 通过 | 启动、内嵌页面、配对、持久化、助手权限；命令总计约 2.7s |
| 安装更新 | 未执行 | 自动审批策略拒绝关闭旧版、静默安装和重启命令 |
| 手机 B 站真实列表接力 | 未验证 | 没有连接手机进行该项验收，不把模拟协议当真机结果 |

测试脚本就是 `internal/app/nva_playback_test.go`、`mpv_process_windows_test.go`、`mpv_playback_integration_test.go`，另扩展 `mpv_backend_test.go` 和 `playback_timer_test.go`。真实 mpv 测试在本机临时 HTTP 服务生成 WAV，不下载外部媒体，不保存媒体，不输出图表。本次不涉及论文 NSDiff 实验。

## 失败与修复记录

- 默认 Go 测试曾无输出挂起；停止本轮对应 go 进程后，使用上述 GOMAXPROCS/内部链接参数完成。未修改系统安全设置。
- 首次 npm test 的源码契约仍匹配单独 SwitchQuality 分支；已更新为包含 SwitchQn 别名的实际语法，最终通过。
- 首次 Tauri 无法从 rustup shim 启动 cargo metadata，报 os error 5；使用已安装 stable 工具链的 bin 路径后成功。
- 首轮真实播放器测试 EOF 通过，但第二项无法连接 IPC。排查确认旧 mpv 心跳阻止新启动，同时发现 mpv.com 导致实际视频进程遗留。修复启动条件、直接启动 exe，清理仅本次测试生成的两个 silence.wav 残留进程后，三段场景通过。
- 自动审批拒绝安装/重启，仅返回 blocked by policy，未给出更具体原因。没有改用其他路径绕过，也未停止现有正式服务。

安装包：`desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.36_x64-setup.exe`。仅构建成功，现有 Program Files 安装与 AppData sidecar 未被本次更新覆盖。

大小 9,176,474 bytes；SHA-256 `2AC11526CB6A4988A8DDE1047F824BB509FEBAB2263321FDC8A30769CDD3D682`。
