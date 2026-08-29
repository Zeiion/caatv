# 多来源播放编组实验（2026-08-29，v56）

## 目标

让 Chrome、PlayBridge、Spotify 等 Windows 系统媒体来源既能独立控制，也能作为一个临时播放组操作；多个手机、Desktop 和 Host Console 共享同一状态，不通过“最后连接者”抢占控制权。

## 语义

| 动作 | 行为 | 安全边界 |
| --- | --- | --- |
| 全部暂停 | 暂停当前所有 `playing` 且支持暂停的来源 | 只记录实际暂停成功的来源 |
| 恢复 N 个 | 恢复上一动作中由 CAATV 暂停的来源 | 操作前原本暂停的来源不会被启动 |
| 只播当前 / 只播此项 | 暂停其他正在播放来源，再播放目标来源 | 目标不存在或能力不足时返回明确错误 |
| 单来源播放 / 暂停 / 停止 | 继续沿用原会话控制 | 手动控制的目标从自动恢复集合移除 |

编组集合位于 Go 服务端，并由互斥锁保护。编组动作和普通 `media_session` 动作使用同一串行入口，所以两个手机同时点击时不会把暂停、恢复步骤交错执行。这里没有 owner 或抢占锁；任意已配对控制端都能读取和接续同一 `restoreCount`。

## 并发问题与修复

真机第一次验证时，Windows 执行层已经把 Chrome 暂停，但一个更早开始的媒体枚举请求稍后完成，把旧 `playing` 快照重新写入了 8 秒缓存。修复后每次失效都会递增 `mediaSessionGeneration`；查询完成时若代际已经变化，就丢弃该结果，不允许旧查询重新建立缓存。

前端也存在同类响应乱序风险：定时轮询可能早于操作后的强制刷新发出，却更晚返回。Remote `bootstrapSeq`、Desktop `refreshSeq` 和 Host `hostRefreshSequence` 现在都只允许最新请求更新 UI。

若 Windows 媒体枚举临时失败，API 会保留现有恢复集合；只有一次没有错误的权威枚举确认来源已消失时才清理它，避免短暂系统错误吞掉用户待恢复的播放组。

## 交互设计

沿用原纯黑 Remote / Desktop 视觉，不增加导航层级。编组控制直接放在“播放来源”标题旁或来源列表上方；每个来源保留独立控制，并增加“只播此项”。UI/UX 设计 skill 影响了以下实现：

- 用现有分组和 `flex-wrap` 承载功能，避免新建一个拥挤页面。
- 一组内只突出当前最重要动作，恢复按钮只在存在可恢复来源时出现。
- 异步操作期间禁用相关按钮并设置 busy 状态，完成后给出明确 toast / 状态文案。
- Remote、Desktop、Host 三端相关按钮均至少 44px；360px 竖屏不产生横向滚动。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'Test(MediaGroup|InvalidatedMediaFetch)' -v -count=1
go test ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

安装版 API 可用以下主体复验：

```json
{"type":"media_group","action":"pause_all","targetId":""}
{"type":"media_group","action":"resume_paused","targetId":""}
{"type":"media_group","action":"focus_session","targetId":"Chrome"}
```

发送到 `POST http://127.0.0.1:4545/api/host/action`，再读取 `GET /api/host` 的 `mediaSessions` 与 `mediaGroup.restoreCount`。

## 结果

| 检查 | 结果 |
| --- | --- |
| 编组单元测试 | 通过；覆盖暂停 / 恢复 / 独播 / 手动覆盖 / 原本暂停不恢复 |
| 失效竞态测试 | 通过；动作前已开始的慢查询无法覆盖动作后的新快照 |
| Go 全量回归 | 通过；无缓存运行 `internal/app` 2.249s，命令墙钟 3.55s |
| 前端 / 移动端契约 | 22 组通过；App 7、Remote 56、Desktop 34、Host 25 项，三份 JS 语法通过，0.63s |
| 真实 Chrome + PlayBridge | 最终安装版暂停状态在 1682ms 内可见，恢复状态在 1646ms 内可见；PlayBridge 全程保持原本的 paused，Chrome 恢复 playing |
| Remote 操作 | “全部暂停 / 恢复 1 个 / 只播当前”均成功；连续 250ms 采样没有从新状态回跳到旧状态 |
| 布局 | Remote / Desktop 为 `rgb(11, 11, 12)`；三端按钮 44px；360px 竖屏和 812×375 横屏无相关控件溢出 |
| 安装 | v56 静默覆盖安装退出码 0，4.13s；Desktop PID 154916，sidecar PID 156416；TCP 4545 / 46899 监听 |
| 安装包 | 8,142,036 bytes；SHA-256 `3A1A2E7FCE63B4B24D4569A8FF53F596FD7F2A06DFCCA99740E12F3A9C4C745E` |
| 已安装 sidecar | 13,897,216 bytes；SHA-256 `6848D57E3A4E4F4C4FA4250A0B93406E5F9B27780A7E621E95C3EA470672CB1B`，与打包输入一致 |

## 后续可做

- 为编组增加可命名的临时组，例如“客厅音乐”和“视频比较”，但默认界面仍只显示当前活跃组。
- 允许对组做统一音量归一化，而不是简单把不同应用都设置成同一个百分比。
- 在出现三个以上来源时增加“仅静音其他来源”，适合视频会议与音乐之间快速切换。
- 记录最近一次组操作的控制设备和时间，仅用于解释状态，不作为独占权限。
