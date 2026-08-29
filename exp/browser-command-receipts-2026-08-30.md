# 网页播放动作真实回执（2026-08-30）

## 目标

三端原本能向指定浏览器标签发送上一集、下一集、快退、快进、播放暂停、全屏、倍速、字幕和清晰度命令，但“请求已发出”不等于网页真的执行。多台手机共同控制时，这会让用户误以为页面已经响应，或把另一个标签的迟到状态当成当前结果。

本轮不增加按钮或页面，只在原当前播放上下文补齐可证明的执行闭环。版本为 static v83、Desktop 0.1.13。

## 状态语义

| 状态 | 触发条件 | 三端文案语义 |
| --- | --- | --- |
| `applied` | 助手直接改变媒体元素，或点到目标页面的明确控件 | “网页已确认”，精确进度动作同时显示实际位置 |
| `fallback` | 页面拒绝直接播放 / 全屏，或未找到元素但存在站点快捷键 | “已发送网页快捷键”，不承诺精确效果 |
| `failed` | 没有媒体、字幕或清晰度控件，且无可靠降级 | “未执行”并显示原因 |

服务端只接收与最新浏览器命令的 `seq`、`action`、目标 `pageId` 和 URL 全部匹配的结果。新命令入队时立即清除旧结果；普通播放器心跳会保留最近 20 秒结果，避免一秒轮询把反馈闪掉。助手网络提交失败时保留待发送结果，由下一次心跳重试。

## 交互取舍

- 点击后先通过既有单一状态区域提示“已发送，等待网页确认”，避免把排队伪装成成功。
- 确认结果只占当前播放卡的一行，不使用新弹窗、导航或第二个 `aria-live` 区域，避免周期刷新反复打断屏幕阅读器。
- 成功、降级、失败同时使用明确文字与语义色，颜色不是唯一信息。
- 回执行不是交互控件，不改变既有手机 54px、Desktop / Host 44px 操作目标。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
go test -count=1 ./internal/app -run 'TestBrowserCommandResultRequiresLatestTargetedCommand|TestCastBrowserSourceCommandBridge|TestThirtySecondVideoActionsMapToBrowserCommands' -v
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
```

## 当前验证结果

| 检查 | 结果 |
| --- | --- |
| 定向回执测试 | 3 项通过，包内 0.123s；覆盖精确回执、心跳保留、新命令清旧、过期序号拒绝和快捷键降级。 |
| 前端契约 | 30 组通过；Remote JS 132、Remote CSS 45、Desktop JS 102、Desktop CSS 31、Host JS 57、Host CSS 13、Cast helper 17。 |
| Go 全量 | 全部通过；`cmd/caatv-server` 0.343s、`internal/app` 2.706s、`internal/control` 0.314s、`internal/store` 0.328s。 |
| Rust | Desktop 0.1.13 的 1 项测试通过，编译与测试 4.36s。 |
| Remote 实页 | 390×844，结果为“网页已确认 · 进度已更新，当前 2:30”；`scrollWidth=clientWidth=390`，结果行 321×35px。 |
| Desktop 实页 | 1280×800，同一精确结果正确；`scrollWidth=clientWidth=1280`，结果行 820×35px。 |
| Host 实页 | 390×844，内容区 375px；结果行 322×40px，无横向溢出，控制台 0 warning / error。 |
| 安装态 Remote | 375×812 结果行 310×35px；844×390 结果行 35px；两种视口都无横向溢出，可见控制按钮最低 44px。125% 浏览器文字缩放下 `scrollWidth=clientWidth=360`。 |
| Tauri / NSIS | release 21.11s，完整构建 29.873s；安装包 8,296,959 bytes，SHA-256 `40763A4955A9CA22C2C5E3F908789153A7712FC2E045894DF919DB7B231D75FC`。 |
| 覆盖安装 | 静默安装 exit 0，3.435s；已安装 Desktop FileVersion / ProductVersion 0.1.13，23,410,176 bytes。 |
| 正式运行 | Desktop PID 219676、服务 PID 209120；TCP 4545 / 46899 正常监听，Remote / Desktop / Service Worker 加载 v83，浏览器控制台 0 warning / error。 |
| Sidecar 一致性 | 打包输入与已安装服务均为 14,406,656 bytes，SHA-256 `4F9738992A7459F8528D78AC732B72E997AA618695835297A14C2F3D174CDEA7`。 |

## 后续候选

1. 浏览器助手上报章节、分 P 或剧集结构后，在渐进式详情提供章节列表。
2. 移动原生 App 接入系统锁屏媒体控制，让熄屏后的播放暂停与跳转仍可达。
3. 长按快进进入连续预览，但必须保留单击 10 / 30 秒和键盘等价路径。
