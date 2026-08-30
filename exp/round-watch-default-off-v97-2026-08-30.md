# 圆表模式默认关闭与生效反馈（static v97）

日期：2026-08-30

## 问题与根因

Remote 原实现使用：

```js
localStorage.getItem(WATCH_ENABLED_KEY) !== "off"
```

当本机从未保存过设置时，`getItem` 返回 `null`，而 `null !== "off"` 为真，因此首次打开反而默认进入圆表模式。另一个体验问题是圆表布局只在 `max-width: 451px` 且 `max-height: 500px` 时生效；普通手机切换开关后没有布局变化，也没有解释生效范围，容易被理解为功能失效。

## 修复

- 改为只有持久化值严格等于 `on` 才开启，缺失值和显式 `off` 都保持完整 Remote。
- 设置项根据当前视口显示状态：普通手机说明“仅在 451×500 以下的小屏生效”，圆表断点内显示“当前小屏可使用基础遥控 / 使用中”。
- 开启 toast 区分当前是否已经处于圆表断点；关闭统一确认“圆表模式已关闭”。
- 监听 `matchMedia` 断点变化，使旋转、窗口调整或跨设备 WebView 尺寸变化后，设置说明和紧凑播放条立即同步。
- 前端契约同时要求严格 `=== "on"`，并拒绝旧 `!== "off"` 写法。

## 状态矩阵

| 本机记录 | 视口 | 结果 |
| --- | --- | --- |
| 缺失 | 任意 | 默认关闭，显示完整 Remote |
| `off` | 任意 | 保持关闭，显示完整 Remote |
| `on` | 375×812 等普通手机 | 设置显示已开启，但继续显示完整 Remote，并说明只在小屏生效 |
| `on` | 320×320 等圆表小屏 | 显示鼠标 / 控制器 / 其他基础遥控，标准页面与底部导航隐藏 |

## 实页验证

用两个不同 origin 区分“已有明确选择”和“首次使用”，不读取浏览器 `localStorage`：

- `http://localhost:4553/remote`：全新 origin，320×320 下根节点带 `watch-mode-disabled`，圆表区域不可见。
- `http://127.0.0.1:4553/remote`：通过设置界面开启，375×812 下保持手机布局并给出范围说明；调整为 320×320 后立即显示圆表基础遥控。
- 320×320 开启态文档 `scrollWidth/clientWidth = 320/320`，`scrollHeight/clientHeight = 320/320`。
- 375×812 设置页文档 `scrollWidth/clientWidth = 360/360`；浏览器滚动条占用剩余宽度，不存在横向溢出。
- 812×375 普通手机横屏保持完整 Remote 与主导航，圆表区域隐藏，文档 `scrollWidth/clientWidth = 812/812`。
- 开启刷新仍为圆表界面；从“其他 → 返回完整界面”关闭后刷新，圆表区域仍隐藏。
- 全流程浏览器 console warning / error 均为 0。

## 可复现命令与结果

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go vet ./...
go run ./cmd/caatv-server -addr 127.0.0.1:4553 -assets-dir ui -data-dir .tmp/watch-default-off-v97 -name "CAATV Watch Default QA"
```

| 命令 | 结果 | 时间 |
| --- | --- | --- |
| `node scripts/verify-mobile.mjs` | 45 组通过；Remote JS 183 项及缺省关闭反向检查通过 | 1.656 秒 |
| `go test -count=1 -p 1 ./...` | 全量通过；`internal/app` 3.884 秒 | 7.780 秒墙钟 |
| `go vet ./...` | 通过 | 1.150 秒墙钟 |
| `git diff --check -- ...` | 通过；仅 Git 的 LF / CRLF 工作区提示 | 0.115 秒墙钟 |

本实验不生成图表；结果是离散交互状态与响应式尺寸测量，状态矩阵比统计图更直接。
