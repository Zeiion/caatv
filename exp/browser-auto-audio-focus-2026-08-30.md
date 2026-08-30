# 网页自动声音聚焦实验（2026-08-30）

## 目标

把既有手动“压低其他应用 / 恢复音量”扩展为按站点可选的播放规则，同时守住三条边界：默认不自动改变系统音量、标题匹配不确定时不猜、用户手动操作永远优先。

## 实现契约

- 入口复用 Remote、Desktop、Host 当前来源内的“播放设置 / 本站默认”，默认关闭，不新增页面或常驻按钮。
- 只有一个正在播放、支持应用音量且标题与浏览器来源精确或充分包含匹配的 Windows 媒体会话时才触发；相同最高分候选会直接拒绝。
- 自动动作只压低其他可调应用到 15%，不压低目标浏览器会话；保存原始音量快照。
- 暂停、结束、内容 URL 变化、站点规则删除、来源离线或服务退出都会恢复。若某个会话在自动期间被外部改成新音量，恢复不会覆盖该新值。
- 已有手动声音焦点不被自动规则替换；用户修改被压低会话的音量、执行手动播放组动作或点击撤销后，当前内容会被抑制，不再立即重获焦点。
- 最近自动操作包含原因、影响应用和共享撤销；撤销使用当前动作 ID 校验，陈旧客户端不能撤销已经变化的内容。

## UI 取舍

- 使用原生 `details` 渐进披露，规则标签为“播放时压低其他应用，停止后恢复”。
- 撤销是带文字的语义按钮，异步期间使用真实 `disabled` 与 `aria-busy`，Remote、Desktop、Host 均至少 44px。
- 颜色沿用 `#0B0B0C` 黑色与 `#32D583` 绿色；不靠颜色单独表达是否已撤销。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/app.go internal/app/cast_browser_source.go internal/app/playback_rules.go internal/app/playback_audio_focus.go internal/app/playback_audio_focus_test.go internal/store/store.go internal/store/playback_rules_test.go
go test -count=1 ./internal/app -run 'BrowserAudioFocus|PlaybackRule|MediaGroup' -v
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
cd desktop\tauri-shell
npm run tauri:build:windows
```

## 当前结果

| 检查 | 结果 |
| --- | --- |
| 定向 Go 行为 | 通过；覆盖唯一标题匹配、歧义拒绝、暂停恢复、共享撤销、手动焦点优先、手动恢复后不重抢、手动音量接管，以及服务退出时取消尚在获取的会话。 |
| 前端契约 | 41 组静态契约通过；Remote、Desktop、Host 均包含规则字段、最近自动操作和撤销语义。 |
| Host 手机竖屏 | 375×812 无横向溢出；上一项、下一项、±10 / ±30 秒、播放器全屏和保存规则均为 44px。 |
| Host 手机横屏 | 844×390 无横向溢出；8 个当前播放 / 保存操作最低 44px。 |
| Desktop | 1280×800 无横向溢出；当前播放常用控制完整，规则摘要、标签和保存按钮均为 44px。 |
| Go / Rust 全量 | Go 全仓通过：`cmd/caatv-server` 0.305s、`internal/app` 2.989s、`internal/control` 0.221s、`internal/store` 0.219s；Rust 1 项测试通过，测试编译 4.71s。 |
| Tauri / NSIS | Desktop 0.1.18；release 20.43s、完整构建 29.122s；安装包 8,349,172 bytes，SHA-256 `E7DD2F38C455B5F3E92ED7DC03F8C33D2D88FD4212D3122406FECB1068BBE091`。 |
| 正式安装 | 静默覆盖安装 exit 0、3.401s；桌面壳 0.1.18 / 23,570,944 bytes / PID 246424；服务 14,567,424 bytes / PID 243384。 |
| 正式运行态 | 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 均引用 v88，Service Worker 为 `caatv-shell-v88`，正式 Host JS 包含规则字段与撤销路由。 |

安装态桌面壳 SHA-256 为 `B4BE6F77EAE8FEF617952A21A3EAD2765EDECD6596B9C639CAA3D5D74D6A0156`；服务 SHA-256 为 `5EB5E637711283F5214FB1651B5C6DC43D64DFEBE87E70C45F8994407E7777A6`，与打包输入一致。
