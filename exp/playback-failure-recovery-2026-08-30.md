# 播放失败自动恢复与可解释跳过实验

日期：2026-08-30
版本：static v80 / CAATV Desktop 0.1.10
目标：让短暂网络抖动自动恢复，让永久失效链接不会卡死队列，并让多个手机和电脑端始终看到、控制同一恢复过程。

## 1. 问题与边界

此前 mpv 进程无论退出码都被当作 `ended`，导致解码失败、403、进程崩溃等异常可能错误触发自然下一条。HTML5 接收页虽有本地重试，但其他控制设备看不到重试次数、原因或即将发生的动作。

本轮统一处理以下信号：

- mpv 非零退出：播放错误；退出码 0：自然结束。
- HTML5 receiver `error`：播放错误；`playing` / `loaded`：恢复成功。
- 页面、音频输出或播放器启动失败：按是否可再次启动进入可重试或直接待跳过状态。
- receiver 重复上报同一错误只更新心跳，不重置计时器。

不在本轮承诺自动修复 DRM、必须登录的私有链接，或已经过期但缺少原页面信息的签名 URL。此类内容在两次尝试后解释原因并进入跳过路径。

## 2. 共享状态机

```text
playing / loading
  └─ error
      ├─ 2s → retry 1
      │          └─ error → 5s → retry 2
      │                              └─ error
      │                                  ├─ queue not empty → 5s → skip → next
      │                                  └─ queue empty → failed
      ├─ manual retry → retry immediately
      ├─ cancel → cancelled → manual retry / skip remains available
      └─ playing / loaded → recovered
```

共享字段包括 `state`、`attempt`、`maxAttempts`、`reason`、`message`、`actor`、`failedTitle`、`nextAt`、`updatedAt` 和可执行动作。所有设备后写生效，但不会获得独占控制权。

关键语义：

- 自动重试最多两次，延迟分别为 2 秒、5 秒。
- 重试不消耗队列，也不把当前内容当作自然播完。
- 两次仍失败且队列有内容时，5 秒后自动跳过。
- 无下一条时不清空当前失败上下文，保留手动重试。
- 列表循环不把已确认失败的内容重新放到队尾，避免无限错误循环。
- 启动新的投屏或主动停止时取消旧 timer，旧会话的延迟任务通过 Cast ID 校验后失效。

## 3. 三端交互

恢复信息复用现有播放上下文，不新增页面：

- Remote：当前播放卡内显示紧凑恢复卡；失败时中央播放键禁用并读作“播放失败，请先重试”。
- Desktop：当前播放大卡内使用同一层级；操作与 Remote 一致。
- Host：待播队列预览内显示恢复状态和动作，适合诊断但不增加常驻导航。
- 三端都使用固定 `role="alert"` / live region 宣告完整上下文，不移动键盘或读屏焦点。
- 立即重试是绿色主动作；跳过、停止自动处理为次要动作；失败原因同时用文本和红色语义，不只依赖颜色。
- 延续 `#0B0B0C` 黑色与 `#32D583` 绿色，按钮高度至少 44px。

设计检查依据 `ui-ux-pro-max` 的错误恢复、触控目标、动态状态播报和防布局跳动规则。stack 搜索没有返回可验证规则，因此没有把空结果当作实现依据。

## 4. 自动化与浏览器验证

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
```

自动测试覆盖：

- 第一次错误进入等待重试且队列不变。
- retry 后 `playing` 关闭恢复周期并显示恢复提示。
- 两次耗尽后跳到下一条；列表循环不重新加入坏内容。
- 一台设备停止自动处理后，另一台设备仍可手动重试。
- mpv 非零退出为 `error`，正常退出仍为 `ended`。

实页 QA：

| 页面 / 视口 | 结果 |
| --- | --- |
| Remote 375×812 | 页面宽 360px / 视口 375px，无横向溢出；恢复卡 288px；两个可见动作均 263×44px。 |
| Remote 812×375 | 页面宽 797px / 视口 812px，无横向溢出；恢复卡 606px；动作 286×44px。 |
| Desktop 1280×720 | 无横向溢出；恢复卡 467px；动作高度 44px；失败时主播放键为真实 disabled。 |
| Host 1280×720 | 无横向溢出；队列内恢复卡 580px；动作高度 44px。 |
| 三端控制台 | 0 warning / error。 |

跨设备闭环：

1. 创建失效页面和一条待播内容，receiver 上报 403 后停止自动处理。
2. `Recovery QA Phone` 在 Remote 点“立即重试”。
3. Remote、Desktop、Host 均显示操作者 `Recovery QA Phone` 和“网页已重新打开”。
4. 再次制造错误，由 Host 点“跳过，播放下一条”。
5. Remote 与 Desktop 同时切换为“可继续播放的下一集”。

## 5. 构建与正式运行

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv\desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.10_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

| 项目 | 结果 |
| --- | --- |
| 前端契约 | 29 组通过。 |
| Go | 最终全包通过；`internal/app` 2.351s。一次并行运行受本机 Chromium 同时发出的真实 SSDP 搜索影响，覆盖了测试专用的最近发现记录；重跑全包通过。 |
| Rust | 1 / 1 通过；测试构建 3.95s。 |
| Release | 最终 release 编译 19.65s；完整 NSIS 构建 28.69s。 |
| 安装包 | 8,265,844 bytes；SHA-256 `6A8A2F43173A8141069B96B620BFE022D9E90457437FF2FB80410EC92F900154`。 |
| 安装态 | Desktop 0.1.10，PID 211508；sidecar PID 196200，SHA-256 `6B5C2C59DC3115EA901E04BD8EFAF44D3D98ED69B441683FE8CB0B0DC9D76570`，与打包输入一致。 |
| 服务 | TCP 4545 / 46899；Bonjour、DLNA / DIAL SSDP、FCast v3、mpv 正常。 |

## 6. 后续候选

按价值排序：

1. 签名 URL 刷新：保存 Bilibili / 抖音原页面、内容 ID 和必要上下文；遇到 403 / 410 时先重新解析源地址，再计入播放器重试。
2. 按剧集记忆片头 / 片尾区间：用户明确设置后，下一集复用；必须提供一键撤销与当前集关闭。
3. 队列结束动作：最后一条播完后可选保持全屏、退出全屏、关闭显示器或什么也不做；默认保持现状。
4. 智能乱序：优先避免同来源、同作者或刚播过的内容相邻，并保留可解释的当前排序。
5. 故障历史：Host 只保留最近若干次内容、原因、重试结果和耗时，便于区分源站过期、网络错误与本机解码问题。

下一轮优先做第 1 项，因为真实 Bilibili / 抖音投屏最常见的永久失败并非播放器本身，而是短时签名媒体地址过期。
