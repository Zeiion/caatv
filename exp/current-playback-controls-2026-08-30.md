# 统一当前播放常用遥控（2026-08-30）

## 目标

把“当前播放”从只服务 CAATV Cast 的页面升级为三端共用的一等入口。用户的真实意图不是先区分 DLNA、网页助手、GSMTC 或前台窗口，而是先看到正在播放的内容，再执行上一项、下一项、播放暂停、10 / 30 秒跳转和全屏。

版本：static v82、Desktop 0.1.12。

## 来源能力矩阵

| 来源 | 上下项 | ±10 秒 | ±30 秒 | 全屏 | 路由与边界 |
| --- | --- | --- | --- | --- | --- |
| CAATV Cast / DLNA / FCast / NVA | 支持 | 支持 | 精确时间轴 | 播放器全屏 | 走接收端播放会话；沿用已有 Cast 控制与共享队列。 |
| 浏览器助手标签 | 支持；Bilibili 文案为上下集 | 精确媒体时间轴 | 精确媒体时间轴 | 播放器全屏 | 所有命令携带 `pageId`，多个标签互不误控。 |
| 前台 Bilibili / 抖音视频，无助手 | Bilibili 支持键控 | 页面键控 | 三次 10 秒键控 | 网页 / 播放器全屏 | 属于兼容降级；界面不声称精确进度。 |
| Windows 系统媒体会话 | 按会话能力启用 | GSMTC 跳转 | GSMTC 绝对定位 | 不展示 | 音频或后台媒体没有可靠通用全屏协议，不制造无效按钮。 |

## 交互取舍

- 手机：首页发现非 Cast 播放后直接显示当前内容卡；完整控制可见时隐藏重复迷你条。仍维持“首页 / 遥控 / 投屏 / 更多”四项，不增加导航。
- Desktop：只在存在任意可控播放模型时显示“正在播放”。网页、系统媒体或前台视频结束后，页面自动回到接收态。
- Host：保持诊断面板定位，在每个具体来源卡内增加传输控件，不新建全局媒体页面。
- 控件按能力启用。系统会话没有 `canSeek` 或有限时长时，跳转控件使用原生 disabled；视频来源才显示播放器全屏。
- 延续 CAATV `#0B0B0C` 黑色与 `#32D583` 绿色；操作层级由白色主播放键、深灰辅助键和绿色选中 / 在线态构成，不使用紫色或渐变。

## 端到端命令验证

1. 在临时 QA 服务向 `/api/cast/browser-source` 上报 `pageId=qa-bilibili`、位置 240 秒、时长 3600 秒。
2. 在 390×844 Host 页面点击“快进 30s”。
3. 读取 `/api/cast/browser-source?since=0&pageId=qa-bilibili`。
4. 得到 `browserCommand.seq=1`、`action=seek`、`value=270`，URL 与 `pageId` 均保持原目标。

这证明按钮不是只完成视觉补齐，而是精确进入既有浏览器助手命令桥。

## 响应式与可访问性结果

| 页面 | 尺寸 | 结果 |
| --- | --- | --- |
| Remote 小屏 | 375×812 | 当前播放所有 8 个常见动作可见，页面无横向溢出；键盘文字放大检查后 `scrollWidth=clientWidth=375`。 |
| Remote | 390×844 | `scrollWidth=clientWidth=390`；当前播放动作 54px 高。 |
| Remote 横屏 | 844×390 | 内容区 `scrollWidth=clientWidth=829`（15px 浏览器滚动条）；动作 54px，底部内容可滚动到达。 |
| Desktop | 1280×800 | `scrollWidth=clientWidth=1280`；浏览器来源 8 个动作均 44px，动作区自动换行。 |
| Host | 390×844 | 内容区 `scrollWidth=clientWidth=375`；2 列按钮各 157×44px。 |

Remote、Desktop、Host 页面控制台均为 0 warning / error。按钮忙碌时沿用现有 disabled 与反馈机制；没有用颜色作为唯一状态信号。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
```

## 失败记录

- 第一次 Go 全量回归的 `TestCastCompatibilityAnnounceSendsAlive` 未在测试窗口内收到 SSDP alive；该测试与本轮播放控制无代码交集。随后定向连续执行 3 次全部通过，再执行全仓也通过，因此记录为本机 UDP / 调度时序抖动，未修改产品逻辑来掩盖偶发测试。
- 临时 QA 服务的 FCast 端口绑定失败，因为正式安装态服务已经占用 46899；QA 使用 4555 验证 Web 与动作链路，正式 0.1.12 安装态另行确认 46899 正常监听。

## 后续候选

1. 浏览器助手或投屏协议上报章节、分 P、剧集元数据后，在当前卡的渐进式详情中提供章节 / 选集列表。
2. Android / iOS 原生壳接入系统 MediaSession / Now Playing，使锁屏、耳机键和通知中心也能控制当前电脑内容。
3. 长按快进 / 快退进入连续预览，并保留 10 / 30 秒为离散高频动作；只有来源能持续回报位置时才启用。
4. 助手回执增加“已实际跳到 04:30”，让多设备同时控制时能区分命令已排队和页面已执行。
