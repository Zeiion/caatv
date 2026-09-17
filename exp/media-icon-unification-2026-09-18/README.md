# 播放控制图标统一 — 2026-09-18

通用媒体控制与手表的“其他”模式仍使用文字按钮，导致切换播放器场景时视觉不一致。统一为内联 SVG，保留 aria-label。已知播放状态显示对应播放/暂停；通用媒体键未知状态使用组合播放/暂停图标。移除桌面上下文中重复媒体按钮。

浏览器测试首次发现手表导航被父容器 pointer capture 截获。已让按钮不参与滑动捕获，重跑全部通过。

## 可复现验证及产物

```powershell
$env:CAATV_UI_REVIEW_OUTPUT='exp/media-icon-unification-2026-09-18'
node scripts/test-ui-review.mjs
node scripts/test-touchpad-lifecycle.mjs
node scripts/verify-mobile.mjs
node scripts/verify-desktop-shell.mjs
git diff --check
```

浏览器 21/21，29.697 秒；触控板 5/5；移动契约 50 组；桌面契约 17/17；diff 检查通过。浏览器使用脚本中的模拟配对/播放器状态与实际前端，results.json 为结果；同脚本生成本目录截图，其中 fallback-icons-375.png、watch-icons-360.png 展示本次图标修复。自动化验证图标、可访问名称及导航；不宣称测试了真实外部播放器。

## 构建与安装

```powershell
$env:CGO_ENABLED='0'
$env:GOTOOLCHAIN='local'
$env:GOMAXPROCS='4'
go build -x -ldflags='-linkmode=internal -H=windowsgui' -o desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe ./cmd/caatv-server
Set-Location desktop/tauri-shell
npm run tauri:build
```

前两次 Go 构建停滞，停止本轮相关进程后，设置 GOMAXPROCS=4 的构建在 1.56 秒完成；这是本次有效的绕过方式，未确认根因。Rust release 19.80 秒。NSIS 0.1.35 静默覆盖安装退出 0，用时 3.61 秒，已重启正式安装。

正式服务 4545 HTTP 200，static v113、图标代码和手表点击修复均验证。安装 sidecar 与构建文件 SHA-256 一致。安装包 9,258,314 bytes，SHA-256 87429F4BDF29E42EA2601A52CEFD235C9E6DD2BBAF81067E97A5A3ECFFE7F07F。安装检查结果见 install-verification.json。
