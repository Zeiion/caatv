# 多网页来源精确控制实验（2026-08-29）

## 目标

验证两个浏览器助手页面同时上报时，CAATV 能在 Remote、Desktop 和 Host 展示完整来源列表，并把播放命令只送到用户选中的页面。

## 夹具

- `page-one`：Bilibili 番剧第一集，暂停，1.25×，字幕开，1080P。
- `page-two`：YouTube Music Live，播放中，1×，字幕关，720P。
- 两页每 4 秒向 `/api/cast/browser-source` 上报，服务端活跃窗口为 20 秒。
- Noop Windows 执行器提供 2 个显示器、2 个系统媒体会话和 Bilibili 前台窗口，避免视觉实验操作真实桌面。

## 复现

```powershell
go test ./internal/app -run "TestBrowserSourcesExposeAndTargetMultiplePages|TestCastBrowserSourceReportAppearsInBootstrap|TestCastBrowserSourceCommandBridge|TestVideoActionTargetsRememberedPlaybackAfterDesktopTakesFocus" -count=1
npm run mobile:verify
go test ./... -count=1
```

## 结果

| 场景 | 指标 | 结果 |
| --- | --- | --- |
| API 来源发现 | 活跃来源数 | 2 |
| API 定向路由 | 目标页 / 非目标页命令 | 1 / 0，通过 |
| Remote 390×844 | 来源按钮 | 2 |
| Remote 选择 `page-two` | 当前标题 | YouTube Music Live |
| Remote 选择 `page-two` | 携带目标 ID 的动作 | `page-two` 10 个，`page-one` 0 个 |
| Remote 布局 | 横向溢出 / 小按钮 | false / 0 |
| Desktop | 网页来源行 | 2，无横向溢出 |
| Host | 网页播放设置 | 2；两个标题与实时摘要均存在，无横向溢出 |

## 结论

多页助手已经从“只隔离命令但服务器只记最后一页”升级为可选择的活跃来源模型。显式选择的网页来源优先于前台窗口猜测，且与 Windows 系统媒体会话选择互斥，因此不会出现 UI 显示 YouTube、命令却发给 Bilibili 的状态分裂。

下一阶段适合在该稳定 `pageId` 模型上增加按站点保存的默认倍速、字幕、目标屏幕和自动全屏规则。每应用独立音量仍需要 Windows Core Audio 会话层，不能由网页助手替代。
