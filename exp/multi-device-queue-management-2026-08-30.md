# 多设备待播队列管理（2026-08-30）

## 目标

在不增加页面、导航项或常驻工具栏的前提下，让手机 Remote 与 Desktop 能共同管理同一台电脑的待播队列。当前播放的播放 / 暂停、上一集 / 下一集、±10 秒、±30 秒、进度、倍速与播放器全屏继续留在当前播放卡；本轮只补齐“接下来播放什么”的管理闭环。

## 交互与并发语义

- 队列行只常驻“播放”和“管理”两个高频入口；二级动作放入原生 `dialog` 管理面板，避免把五个按钮铺满列表。
- 管理面板提供“设为下一条、上移一位、下移一位、移出队列”；列表标题提供“清空队列”，清空前明确说明不会停止当前内容。
- 首项的“设为下一条 / 上移一位”和末项的“下移一位”使用真正的 `disabled`，既防误触，也给键盘与读屏软件正确状态。
- 新接口 `POST /api/cast/queue/move` 只提交 `id + action`。服务端持锁读取最新队列，再执行单项移动，因此两个手机先后操作时不会用旧的完整 ID 数组覆盖彼此。
- 边界移动按幂等成功处理；条目已被另一设备移除时返回明确错误，客户端刷新主机最新状态。
- 异步操作期间禁用同一区域的队列控件并设置 `aria-busy`；成功或失败后都刷新，不保留过期排序。

## 视觉与可访问性

- 延续 `#0B0B0C` 黑色背景与 `#32D583` 绿色主操作，不引入紫色或额外设计系统。
- 播放 / 管理至少 44px 高；管理动作 52px 高，按钮间距 8px。
- 375px 竖屏使用贴底面板并处理安全区；812×375 与桌面使用 460px 居中面板。
- 打开面板后焦点自动进入“关闭”；所有图标或省略语义动作均有可访问名称，没有依赖 hover 或拖拽。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(Move|Reorder|Clear)' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.2_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 队列定向回归 | `TestCastQueueMoveUpdatesOneItemAtomically`、重排与清空用例全部通过；覆盖 first / up / down、首尾幂等与非法动作。 |
| Go 全量回归 | 全部通过：`cmd/caatv-server` 0.273s、`internal/app` 2.260s、`internal/control` 0.230s、`internal/store` 0.232s。 |
| 前端契约 | 26 组通过；Remote JS 95、CSS 34，Desktop JS 62、CSS 21；三份主 JavaScript 语法检查通过。 |
| Rust | 1 项内嵌 sidecar 稳定路径测试通过。 |
| Remote 375×812 | 文档宽 360px、无横向溢出；播放 / 管理 52×44px；贴底面板 360×207px，动作 157×52px，打开后焦点在关闭按钮。 |
| Remote 812×375 | 文档宽 797px、无横向溢出；居中面板 460×208px，动作 52px 高。 |
| Desktop 1280×720 | 黑色背景、无横向溢出；播放 / 管理 58×44px；居中面板 460×216px，末项“下移一位”正确禁用。 |
| Desktop 375×812 | 文档宽 360px、无横向溢出；播放 / 管理 58×44px；贴底面板 360×215px，动作 52px 高。 |
| Desktop 812×375 | 文档宽 797px、无横向溢出；居中面板 460×216px；控制台 0 warning / error。 |
| 实际动作闭环 | Remote 完成“设为下一条、下移、移出”；Desktop 完成“设为下一条”，每次主机队列顺序都立即一致。 |

## 后续高价值候选

1. 队列顶部增加“循环方式”：顺序播放、单集循环、列表循环；仅在用户主动展开队列设置时显示。
2. 为剧集型内容增加紧凑的连续选集与“播完本季停止”，复用已有上一集 / 下一集能力，不建立第二套播放控件。
3. 增加“谁刚刚改了队列”的短暂状态提示与撤销最近一次移动；仍不引入控制权或设备锁。
4. 支持从浏览器助手一键把当前标签加入待播，而不是立即抢占正在播放的电脑播放器。
5. 对 50 条以上队列增加搜索 / 折叠与虚拟化；短队列保持当前的零配置列表。
