# 真实播放器章节跳转实验（2026-08-30）

## 目标

在不继续增加当前播放固定按钮的前提下，让 Remote、Desktop 和 Host 对播放器真实章节执行精确跳转。章节必须来自媒体元素的标准 `chapters` TextTrack cue，不从标题、描述或网页时间戳猜测。

## 数据与动作契约

- 浏览器来源新增独立 `chapters`，每项仅包含 `title / startSeconds / endSeconds`；最多 64 项，按起点排序，重复起点只保留一项。
- 助手只遍历当前最佳 `video / audio` 的 `textTracks`，且只接受 `kind=chapters` 的 cue。cue 文本取 `getCueAsHTML().textContent` 或标准 `text / id`，不执行 HTML。
- 服务端拒绝空标题、NaN、Infinity、负数、超过 24 小时、超出当前 duration 和未在最近上报列表中的起点；客户端传入时间允许 50ms 浮点误差，实际命令始终使用服务端保存的精确起点。`select_chapter` 不进入通用浏览器命令白名单，不能绕过专用校验链路。
- 控制请求使用 `type=browser_chapter / action=seek / targetId=<pageId> / value=<startSeconds>`；命令变为 `select_chapter`，携带服务端章节标题。helper 对目标媒体设置 `currentTime` 并回报 `applied / failed` 与最终位置。
- 多设备不使用租约；每次有效章节意图生成单调命令序号。来源超过 20 秒未心跳时，章节按钮从可操作状态退出。

## 交互取舍

- 章节少于两项时完全隐藏；达到两项后复用选集的 `<details>`、列表和黑绿视觉，不新增页面、弹窗或当前播放首屏按钮。
- 摘要显示“章节 / 当前标题 / 当前序号”，条目显示标题与起止时间；当前章用“当前”文字、绿色边框、`aria-current=true` 和原生 disabled，不仅依赖颜色。
- 展开键 Remote / Host 至少 44px；Remote / Host 单列，Desktop 双列；长列表继续使用既有受限高度和内部滚动。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/cast_browser_source.go internal/app/browser_chapters_test.go
node scripts/test-browser-episodes.mjs
go test -count=1 ./internal/app -run 'Browser(Episodes|Chapters)' -v
node scripts/verify-mobile.mjs
npm run build:css
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
```

## 当前结果

| 检查 | 结果 |
| --- | --- |
| helper 行为 | 通过；3 个真实 cue 按 0 / 90 / 240 秒上报，`select_chapter=240` 精确改变目标媒体时间并回报 `applied + positionSeconds=240`。 |
| Go 定向安全 | 通过；覆盖乱序排序、重复起点、负数、NaN、空标题、超出 duration 清理，90.02 秒请求匹配服务端 90 秒精确 cue，91 秒未上报目标及通用命令旁路均被拒绝且序号不增长。 |
| Host 390×844 | 内容宽 375px、无横向溢出；摘要 44px、章节项约 59.6px；当前“准备”禁用且文字 / aria / 黑绿状态一致。有效点击“深入”生成 `seq=1 / pageId=qa-chapters / value=240 / label=深入`，控制台 0 error。 |
| Desktop 1280×800 | 内容宽 1265px、无横向溢出；摘要 46px、章节项约 52.2px，双列宽约 425.6px；当前章 disabled 与辅助名称正确，控制台 0 error。 |
| Remote 真页边界 | 临时 Remote 正确要求配对，虚构占位码被拒绝；没有绕过配对。Remote 的渲染 / 动作 / 展开状态由同一数据契约、源码检查和行为测试覆盖，本次不把未完成的真页配对写成视觉通过。 |
| CSS / 前端契约 | Tailwind 构建通过（1.078s）；39 组契约通过，包含 Remote 145、Desktop 111、Host 67、helper 30 项静态检查，以及既有长按与选集行为；四份相关 JavaScript 语法检查通过。 |
| Go / Rust 全量回归 | Go 全部包通过：`cmd/caatv-server` 0.345s、`internal/app` 3.127s、`internal/control` 0.247s、`internal/store` 0.263s；Desktop 0.1.17 的 1 项 Rust 测试通过，测试编译 3.74s。 |
| Release / 安装态 | 最终 release 编译 19.21s、完整 NSIS 28.04s；安装包 8,324,781 bytes，SHA-256 `9D9A81C4D05F6B6F616D88CA56A579A94CD2F30E6811A126D620B38CB02D34A6`；静默安装 exit 0，3.32s。正式壳 PID 238044，服务 PID 238972，TCP 4545 / 46899 正常监听；Remote / Desktop / Host / Cast 与 Service Worker 均为 v87，安装 sidecar 哈希与打包输入一致。 |

## 后续候选

1. 标准 chapters track 没有 cue 时继续隐藏；若未来适配 Bilibili / YouTube，只接受播放器官方结构化章节数据，不解析用户评论或普通描述文本。
2. 长章节列表可在展开时把当前章滚入列表可视区，但必须只滚动章节容器，不移动整页或抢走键盘焦点。
3. 真实封面 URL 稳定可用后，可给原生系统媒体卡增加受限尺寸的封面；封面失败不能影响播控和章节。
