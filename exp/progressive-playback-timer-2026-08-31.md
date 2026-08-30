# 渐进式播放定时中心（2026-08-31）

## 目标与交互决策

- 主播放界面继续只保留一个 44px 的“定时”图标；动作、触发条件和取消操作全部收进同一弹层。
- 到时动作分为“暂停播放”和“停止播放”。暂停保留进度；停止结束当前投屏、网页媒体或 Windows 媒体会话。
- 触发条件包含 15 / 30 / 60 分钟、自定义 1–360 分钟，以及 Cast / 浏览器助手提供可靠时长时的“本集结束”。
- 弹层固定说明“只控制当前播放 · 不关机、不睡眠电脑”，避免与系统电源定时混淆。
- 定时绑定设置时的来源 ID 和内容指纹；标签切换、媒体换集或投屏替换后拒绝影响新内容。

## 可复现命令与结果

```powershell
go test ./internal/app -run 'Test(PlaybackTimer|EndOfContentTimer)' -count=1
node scripts/verify-mobile.mjs
go test ./...
go vet ./...
cd desktop/tauri-shell/src-tauri
cargo check
```

- 定向 Go 测试：通过；覆盖暂停、停止、非法 effect、共享取消、来源指纹和本集结束。
- 前端契约：50 组通过；Remote 203 项、Desktop 144 项，包含动作选择、自定义表单和浏览器 `stop` 命令。
- Go 全仓：通过，`internal/app` 3.352s；`go vet ./...` 通过。
- Rust：`cargo check` 通过，13.22s。
- Windows NSIS：Desktop 0.1.29 构建通过；安装包 9,257,265 bytes，SHA-256 `00CD1E1341F97F1F8A679A8B315E2CE261492B3FF77DFDB694956F25D757EADE`。
- 静默覆盖安装退出码 0；安装文件版本 0.1.29，正式 `:4545/remote` 与 `/desktop` 均返回 200，Service Worker 为 static v105，安装态脚本包含 effect、自定义时长与“不关机、不睡眠电脑”安全说明。

## 实页验收

| 页面 | 视口 | 结果 |
|---|---:|---|
| Remote | 375×812 | 弹层宽 351px；动作、预设和自定义表单完整可见；无控制台 warning/error |
| Remote 横屏 | 844×390 | 页面 `scrollWidth=clientWidth=829`；弹层 360×312px，内部 `overflow-y:auto`，无横向溢出 |
| Desktop | 1280×800 | 页面 `scrollWidth=clientWidth=1280`；弹层宽 370px、高约 351px；与桌面黑灰绿体系对齐 |

真实链路设置了“17 分钟后停止播放”，主机状态、顶部角标和迷你播放条均显示 `17 分钟后停止`；随后立即取消验收定时，未执行停止，也未触发任何关机、睡眠或锁屏动作。后台轮询期间自定义分钟输入保持为 `17`，弹层不再重建输入节点。

## 能力边界

- 浏览器“停止”由助手对精确标签页执行 `pause + currentTime=0`；助手离线时不会退化成可能影响其他窗口的快捷键。
- Windows 媒体会话使用系统 `TryStopAsync`；应用拒绝停止时保留可解释错误。
- “本集结束”只在可确认内容时长的 Cast / 浏览器来源显示；普通 Windows 媒体会话不伪造结束事件。
- 所有倒计时归主机所有，多台 Remote 与 Desktop 共享、覆盖和取消同一状态。
