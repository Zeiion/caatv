# 长按连续进度预览实验（2026-08-30）

## 目标

在不增加“20 秒、40 秒、连续快进”等常驻按钮的前提下，让 Remote、Desktop 与 Host 对有限时长内容提供可预览、可取消且只提交一次的连续快进 / 快退。普通短按必须继续保持 ±10 秒。

## 交互与协议

| 阶段 | 行为 |
| --- | --- |
| 按下 `< 420ms` | 不接管 click，沿用原 ±10 秒动作。 |
| 按住 `420ms` | 原按钮就地变为目标时间，从当前位置 ±20 秒开始；Remote 振动一次。 |
| 继续按住 | 每 260ms 增加 ±10 秒，第 5 次起每次 ±30 秒；到 0 或 duration 时钳制。 |
| 松手 | 仅提交一次绝对位置。Cast 使用 `seek`，浏览器助手使用 `video_seek`，系统媒体使用 `set_position`。 |
| 移动或失效 | 移动超过 14px、页面隐藏、控件 disabled / 脱离 DOM 时取消，不提交且不触发后续 click。 |

精确长按只在 `duration > 0` 时暴露。直播和未知时长来源仍保留短按 ±10 秒，避免界面承诺接收端没有的能力。进度条、短按和键盘操作继续作为手势替代路径。

## 自动化复现

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/test-hold-seek.mjs
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
```

行为测试覆盖短按透传、长按只提交一次、移动取消和 600 秒末端钳制。前端契约覆盖共享模块、三端挂载、有限时长门控、样式和 static v84 缓存。

最终结果：Tailwind 0.969s；33 组前端契约通过；Go 全量通过；Desktop 0.1.14 的 Rust 测试 1/1 通过。release 编译 20.75s，完整 NSIS 构建 29.497s。

## 真实页面验收

临时服务在 `127.0.0.1:4555` 注入一个 Bilibili 浏览器来源：`pageId=qa-hold-seek`、位置 120 秒、时长 600 秒。使用浏览器底层指针事件执行，避免脚本直接调用事件处理器。

| 场景 | 结果 |
| --- | --- |
| Remote 390×844 短按快进 | 仅生成 `seq=1, action=seek_forward`，带正确 `pageId`，没有绝对 value。 |
| Remote 约 1.08s 长按快进 | 仅生成 `seq=2, action=seek, value=160`。没有额外 `seek_forward`。 |
| Remote 加速长按 | 650ms 时按钮显示 `2:20`、辅助标签为“松手跳到 2:20”；松手仅生成 `seq=3, action=seek, value=210`。 |
| Remote 移动取消 | 按住后横移 30px，命令序号仍为 3；没有提交也没有合成短按。 |
| 三端可访问名称 | Remote 的两个按钮分别为“快退 10 秒，长按预览”“快进 10 秒，长按预览”；Desktop / Host 同样只对可定位来源增加提示。 |
| Remote 布局 | 390px viewport，`clientWidth=scrollWidth=390`；长按按钮高 54px。 |
| Desktop 布局 | 1280×800，内容宽与滚动宽均 1265px；2 个可用长按按钮，最低操作高度 44px。 |
| Host 布局 | 390×844，内容宽与滚动宽均 375px；2 个可用长按按钮，最低操作高度 44px。 |
| 控制台 | Remote、Desktop、Host 均为 0 warning / error。 |

## 设计取舍

- 使用现有 ±10 秒按钮承载渐进能力，保留黑色 + 绿色视觉体系，不增加首屏密度。
- 按下后即时使用既有 pressed 状态；进入长按时只替换按钮文字和绿色状态，不改变尺寸，避免布局跳动。
- 一次长按只振动一次，连续预览不连续振动或连续发网路请求。
- 多设备没有加锁：各设备都可以预览，最终释放的一次绝对跳转按共享控制的最后意图生效，不抢占控制权。

## 后续实验

下一步优先验证两项不增加常驻按钮的能力：播放器上报章节 / B 站分 P 后，从进度上下文渐进显示章节列表；移动原生 App 把当前会话映射到系统锁屏媒体控件。章节能力必须有真实元数据才显示，不能从时长猜分段。

## 安装态

- NSIS：`CAATV Desktop_0.1.14_x64-setup.exe`，8,297,662 bytes，SHA-256 `159315B32AFA68BEEA544B8B553F421B48E2712431DC141DB20AC28EC487F357`。
- 静默覆盖安装：exit 0，3.465s。
- 已安装 Desktop：0.1.14，23,425,024 bytes，PID 223080。
- 已安装 sidecar：14,421,504 bytes，SHA-256 `88CB5C1FF9BBD270FCB4BC6EC849F7D4E1350AD462044A7D300868E4E251EE79`，PID 226000。
- 正式服务：4545 / 46899 监听；三端 HTML、Service Worker 与共享模块均为 static v84。
