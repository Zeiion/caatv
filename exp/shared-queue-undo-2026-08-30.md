# 多设备共享队列撤销实验（2026-08-30）

## 目标

在不引入控制权抢占、设备锁或新页面的前提下，让多台手机、Desktop 和 Host Web 共享同一份“最近队列操作”，并安全撤销全局最新一次可逆编辑。

## 最终交互

- Remote 的“待播队列”、Desktop 的“接下来 / 媒体库”、Host Web 的“最近事件”原位显示 `操作者 · 动作 · 内容`。
- 只有全局最新修订仍可逆时才显示“撤销”；异步期间按钮使用原生 `disabled` 和 `aria-busy`。
- 清空或移出最后一项后仍保留状态条和撤销入口，不会因为列表为空而失去恢复路径。
- 状态条使用黑色界面上的 `#32D583` 绿色语义，按钮最小高度 44px；长标题截断但不挤压撤销按钮。

## 并发与安全语义

| 情况 | 结果 |
| --- | --- |
| 最新一次加入、移除、移动、重排、清空或换屏 | 保存变更前快照，可撤销一次 |
| 另一设备随后完成真实队列变更 | 修订号递增，旧修订返回 HTTP 409 |
| 开始播放队列项 | 记录“开始播放”，旧撤销立即失效 |
| 接收器 / 浏览器自然结束并自动下一条 | 记录“自动播放下一条”，旧撤销立即失效 |
| 队列引用的共享文件被删除 | 清理失效条目，旧撤销立即失效，不能恢复已不存在的文件 |
| 共享文件改名 | 同步当前队列与撤销快照标题，撤销不会恢复旧文件名 |
| 重复撤销 | HTTP 409，不产生第二次回滚 |
| 无效边界移动、空队列清空 | 不产生新修订，不抹掉仍有效的最近撤销 |

`GET /api/cast/queue` 和 bootstrap 中的 `castQueue` 增加单调 `revision` 与 `lastChange`。`POST /api/cast/queue/undo` 必须提交精确的当前修订号；服务端在同一把队列锁内校验、恢复快照、递增修订并注销撤销，客户端不能用过期队列覆盖别人的新操作。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(Undo|Automatic)|TestFileDeleteRemoves' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.4_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 定向队列 / 文件回归 | 4 项通过，0.183s；覆盖最新撤销、过期冲突、播放失效、自动下一条失效和文件删除失效 |
| Go 全量 | 通过；`cmd/caatv-server` 0.331s、`internal/app` 2.379s、`internal/control` 0.276s、`internal/store` 0.272s |
| 前端契约 | Tailwind 构建通过；26 组契约通过，Remote JS 104、Remote CSS 36、Desktop JS 71、Desktop CSS 22、Host JS 39；三份主 JS 语法通过 |
| Rust | `cargo test` 1 项通过；release 21.53s |
| Remote | 375×812 与 667×375 均无横向溢出；状态条 56–57.6px、撤销 58×44px；清空后空列表仍可恢复 |
| Desktop | 1280×720 与 375×812 均无横向溢出；撤销 58×44px；实际移动后撤销恢复原顺序 |
| Host Web | 1280×720 与 375×812 均无横向溢出；撤销 56×44px；最终计算色为 `rgba(50, 213, 131, …)`，实际撤销后按钮消失 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error |
| NSIS | Desktop 0.1.4；8,228,646 bytes；SHA-256 `E19765219E823D3EA83D91B53258772656DF9D7998910BCBEE983FAF47017E72` |
| 安装态 | Desktop PID 184932，sidecar PID 176212；sidecar SHA-256 `C1E64934D185CC50AF1BB4ED9DB527F929F8F42374172579437446C62904B302` 与打包输入一致；TCP 4545 / 46899 正常监听 |
| 安装资源与能力 | Remote / Desktop / Host / Service Worker 均为 v70；SSDP、FCast、mpv、Bonjour 发现均可用；修订 0 的撤销返回预期 HTTP 409 |

## 下一批值得做的功能

1. 队列项显示“由谁添加”，让多人协作时更容易理解来源；不把操作者变成所有者，任何设备仍可播放或调整。
2. 增加原子的“稍后再播”：把当前内容保存进队首并停止，适合临时切换内容后继续。
3. 为冲突提示补“已由某设备更新”的差异摘要，刷新后保留用户正在看的队列位置。
4. 为多内容播放增加“当前窗口 / 其他来源”快速切换，并把音量聚焦、屏幕目标和队列项关联起来。
5. 一次撤销已经覆盖最常见误操作；在真实使用数据证明需要前，不增加复杂的多步历史或设备锁。
