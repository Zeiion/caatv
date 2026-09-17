# 交互细节复查 · 2026-09-18

## 调整

- 键盘文字作为本次页面会话中的草稿保存，切换到方向键/触控板后再返回不会丢失。不会将输入内容写入浏览器持久存储。
- 发送保留原文换行和首尾空格；空白输入会提示并定位输入框。发送中禁用按钮并显示状态，重复点击/快捷键只产生一次请求。
- 失败保留草稿并显示可重试说明；成功只清空该次提交的草稿，提交后新输入的内容仍保留。
- Ctrl / ⌘ + Enter 发送；中文输入法组合输入期间不拦截 Enter，普通 Enter 仍可换行。
- 后台刷新继续更新触控板模式下的全屏能力，不重建触控板；方向键按钮保持挂载，避免轮询抢走焦点。
- 智能遥控中的进度、音量和设置编辑期间不重建编辑控件；后台刷新不再无条件取消手表触控板手势。
- 断开连接同时清理 token、配对 Cookie 和内存连接状态，先释放触控板手势再关闭 WebSocket，避免 Cookie 让页面重新连接。
- 键盘图标补齐读屏名称，反馈使用可读取的状态区域；保留原有深色视觉风格。Desktop 0.1.34 / static v112。

## 验证

浏览器回归 20 组通过（27.47 秒），新增：模式切换保留原文；503 发送失败保留草稿；重复快捷键防重发；请求中继续输入不被清空；成功后清空旧草稿；Cast 停止时全屏状态更新且触控板节点不变；Cookie/token 双清理。结果保存在 results.json。

另有 5/5 触控板生命周期、50 组前端/移动契约、17/17 原生桌面契约通过。mock 请求只验证 UI 行为与请求，不将合成状态当成真实输入法/手机硬件的端到端验证。

```powershell
$env:CAATV_UI_REVIEW_OUTPUT='exp/interaction-review-2026-09-18'
node scripts/test-ui-review.mjs
node scripts/test-touchpad-lifecycle.mjs
node scripts/verify-mobile.mjs
node scripts/verify-desktop-shell.mjs
$env:CGO_ENABLED='0'
$env:GOTOOLCHAIN='local'
go build -x -ldflags='-linkmode=internal -H=windowsgui' -o desktop/tauri-shell/src-tauri/binaries/caatv-server-x86_64-pc-windows-msvc.exe ./cmd/caatv-server
cd desktop/tauri-shell
npm run tauri:build
```

本轮第一次 npm sidecar 构建长时间无进展；停止该 go 进程后直接运行上面的显式构建命令，6.46 秒完成，再执行 npm 打包复用已构建 sidecar。未修改操作系统安全设置。

截图与数据关系：scripts/test-ui-review.mjs 的合成 fixture → 本目录 results.json、more-375.png、remote-375.png、files-375.png。沿用真实 Chromium 页面截图，未生成新的风格模板或示意图。

## 安装态验收

- Desktop 0.1.34 NSIS 构建成功，Rust release 35.88 秒；静默覆盖安装 ExitCode 0，3.63 秒，已重启正式服务。
- 正式 4545 `/remote` HTTP 200，引用 static v112；正式脚本含 sendKeyboardText 和 Cookie 清理逻辑。
- 安装 sidecar 与构建文件哈希一致：`CF6F82521AB13161739B3B3B90533AA77BC10C1071161AE47615277E5C77468A`。
- 安装包 SHA-256：`08022CDA6E7D3D7522DFE87759D7A78111B9CCB3A3F72798CB8725F4B721A647`。
- `node exp/interaction-review-2026-09-18/capture-keyboard.cjs` 使用现有配对 Cookie，在独立浏览器会话打开安装态键盘并填写示例草稿，未发送文字；生成 `keyboard-installed-375.png`，已目视检查。页面保留播放器/底部导航的 144px 留白，完整内容可滚动；原有用户配置、配对和播放记录保留。
