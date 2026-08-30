# 可撤销地打乱共享待播队列（2026-08-30）

## 用户意图与交互取舍

用户真正需要的是“换个播放顺序”，不是进入一套新的队列编辑页面。本轮把动作放进现有队列播放方式上下文：

- Remote 与 Desktop 只在待播至少两条时，于既有“播放方式”弹层显示“打乱待播”；Host 只在既有队列预览显示同一动作。
- 操作前直接写明“随机重排 N 条，不影响当前播放”和“可撤销”，避免把打乱误解成重启、换片或清空。
- 不增加页面、导航、首屏按钮或控制权租约；多台设备继续共享同一队列、修订号和撤销入口。
- Remote / Desktop 动作高约 56px，Host 最低 44px；请求期间使用原生 `disabled` 与 `aria-busy`，结果进入原有最近队列操作与状态提示。
- 沿用 `#0B0B0C` 黑色、灰色表面与 `#32D583` 绿色，不用紫色，不依赖颜色单独表达“可撤销”。

本地 UI 规则库没有命中“queue shuffle”的精确样例，因此采用已核验的通用规则：渐进披露、批量动作可撤销、异步按钮 busy / disabled、至少 44px、拖拽必须有按钮替代。对应原则同步写入 `design-system/caatv-mobile/MASTER.md`。

## 服务端语义与安全边界

`POST /api/cast/queue/shuffle` 在 `castMu` 同一把锁内读取并重排服务端最新队列：

- 少于两条返回 HTTP 400；顺序、修订与撤销链均不改变。
- 使用 Fisher–Yates 重排；随机结果若碰巧与原顺序相同，执行一次左旋，保证成功响应一定发生真实顺序变化。
- 只改变队列项顺序，完整保留 ID、URL、标题、来源、添加者、目标显示器与加入时间，不停止或替换当前播放。
- 一次打乱只生成一个 `revision`、一条 `lastChange` 和一个完整旧顺序快照；既有共享撤销接口能逐项恢复原顺序。
- 所有授权仍复用 `authorizeCastWrite`：已配对手机保留设备名称，本机 Desktop / Host 保留各自 actor，多设备没有抢占锁。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/app.go internal/app/cast.go internal/app/cast_test.go
go test -count=1 ./internal/app -run 'CastQueue(Shuffle|Undo|Batch|Move|Reorder)' -v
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
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.19_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe' -WindowStyle Hidden
Invoke-WebRequest -UseBasicParsing http://127.0.0.1:4545/sw.js
```

## 共享队列闭环

隔离服务使用 `127.0.0.1:4555` 与 `.tmp/shuffle-qa`；正式安装态继续使用 4545 / 46899。

1. 建立“测试第 1–4 集”，初始顺序为 `1, 2, 3, 4`，修订 4，当前投屏 `active=false`。
2. 已配对手机“选集验收”点击打乱，顺序变为 `2, 3, 4, 1`，修订 5，只产生“选集验收 · 打乱待播 · 4 条内容”一次共享事件。
3. Host 本机请求提交最新修订，精确恢复为 `1, 2, 3, 4`；随后再次用 Host Web 打乱并撤销，修订依次变为 7 / 8，内容和元数据逐项一致。
4. Remote 重新激活后显示“Host Web · 撤销上一步 · 4 条内容”与恢复后的原顺序，证明其他控制端看到同一个结果。
5. 零条和一条队列的定向测试均返回 400，前后修订和条目数不变；当前播放在整个闭环中保持未激活，没有被打乱动作启动或替换。

内置浏览器的 Host 页面请求经测试代理进入服务端时不是 loopback 且没有配对 token，因此按既有安全规则被拒绝；同一请求从真实本机 Host 入口成功。该边界没有通过放宽授权规避，正式桌面端仍走已验证的本机路径。

## 响应式与发布结果

| 检查 | 结果 |
| --- | --- |
| Remote 375×812 | 播放方式弹层无横向溢出；打乱动作约 244×56px，文案完整，点击后弹层关闭并显示可撤销反馈。 |
| Remote 844×390 | 内容宽 829px、滚动宽 829px，无横向溢出；打乱动作约 244×56px。 |
| Desktop 1280×800 | 内容宽 1265px、滚动宽 1265px，无横向溢出；打乱动作约 244×56px。 |
| Host 375×812 | 内容宽与可视宽一致，无横向溢出；队列预览内动作 44px，只在至少两条时出现。 |
| 前端 | Tailwind 1.162s；41 组契约通过，Remote JS 151 / CSS 49、Desktop JS 117 / CSS 37、Host JS 72 / HTML 20 / Tailwind 18；三份 JavaScript 语法通过。 |
| Go / Rust | Go 全仓 4.891s：server 0.301s、app 3.453s、control 0.228s、store 0.287s；Rust 1 项通过，2.499s。 |
| Tauri / NSIS | release 30.53s、完整构建 46.118s；安装包 8,353,126 bytes，SHA-256 `30D2C8B865CAA931B5E101B1C8646B588D18063EA6B861F26CB51AC4B2E3B188`。 |
| 覆盖安装 | 静默安装 exit 0，3.477s；桌面壳 0.1.19，23,589,376 bytes，SHA-256 `520B84230F8D26815316D9E0D198E79410C8ED4976E1254940DB8167E32449C6`，PID 245348。 |
| 已安装服务 | 14,585,856 bytes，SHA-256 `2324EA992AA575C2A182BD8AAB7A22CDE1D0BFCC24A01E044CF8F2BA8F46542E`，与打包输入一致；PID 240104。 |
| 正式运行态 | 4545 / 46899 正常监听；Remote、Desktop、Host、Cast 与 Service Worker 均为 static v89；新路由 GET 返回预期 405，三端正式资源均含 shuffle 动作。 |

## 后续精简候选

1. 队列超过约 20 条后再在现有弹层增加“仅打乱未播放分组”或按来源筛选，短队列不显示。
2. 允许用户保存一份临时顺序快照并在本次观影内恢复；仍限制为单级、明确的撤销，不建立复杂历史树。
3. 对连续剧季 / 播放列表提供按组打乱，但只有服务端拿到可靠分组元数据时出现，不从标题猜测。
