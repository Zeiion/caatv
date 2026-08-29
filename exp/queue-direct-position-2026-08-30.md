# 队列直接定位移动（2026-08-30）

## 用户意图与取舍

共享待播队列已有置顶、上移、下移，但长队列里把第 18 条移到第 3 条需要连续点击十几次，管理弹层也缺少当前位置上下文。本轮把位置判断与长距离移动收进原弹层，不增加导航、主页面按钮或另一套队列：

- 弹层固定显示“第 X / N 条”，选择器默认当前位置；选择未改变时“移动”保持原生 `disabled`。
- 选择目标后一次提交 `{ id, action: "position", index }`；`index` 是零基服务端协议，界面始终显示一基“第 N 条”。
- 服务端在队列互斥锁内重新按 ID 找到条目，并用最新队列校验索引；并发后目标已越界时明确要求刷新重试，不静默夹到错误位置。
- 成功移动继续产生共享 `revision`、`lastChange` 与可撤销快照；其他设备看到“移到第 N 条”。
- 另一设备改序时，已打开弹层不关闭，当前位置、选项、置顶 / 上移 / 下移边界一起按最新队列重算。

## 交互与视觉

- 位置行采用 `minmax(0,1fr) + 118px + 72px`，左侧文字可收缩，选择器与移动按钮不收缩。
- 继续使用 `#0B0B0C` 黑色和 `#32D583` 绿色；“移动”是该行唯一主动作，危险的“移出队列”保持红色。
- 选择器、移动、关闭和四个原动作至少 44px；间距使用 8px，弹层底部继续尊重安全区。
- 使用原生 `select`、`button disabled`、可见焦点环、`aria-describedby` 和描述性移动按钮名称；颜色不是唯一状态。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test -count=1 ./...
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.7_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

## 真实闭环

1. 临时 Host 创建 8 条内容，Alice 手机打开第 6 条管理弹层，初始显示“第 6 / 8 条”，移动按钮 disabled。
2. 选择“第 2 条”后按钮启用；一次点击后顺序变为 `1, 6, 2, 3, 4, 5, 7, 8`，共享事件为“Alice 手机 · 移到第 2 条”。
3. 手机打开第 8 条弹层，Host Web 在另一端把它移到队首；弹层保持打开并更新为“第 1 / 8 条”，选择值为 0，置顶 / 上移 disabled，下移可用。
4. Desktop 将当时第 6 位的第 4 集直接移到第 2 位，弹层关闭且提示“已移到第 2 条”，列表顺序立即刷新。
5. 手机 375×812、812×375，Desktop 1280×820 与 375×812、Host 375×812 均无横向溢出；三端控制台均为 0 warning / error。

## 结果

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 110、Remote CSS 39、Desktop JS 78、Desktop CSS 25；三份主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.324s、`internal/app` 2.316s、`internal/control` 0.235s、`internal/store` 0.243s。 |
| Rust | 0.1.7；1 项测试通过，3.23s。 |
| 手机竖屏 | 375×812 下文档 / 可视宽均为 360px；弹层 360px，位置行 322.4×56px，选择器 118×44px，移动 72×44px，关闭 52×44px。 |
| 手机横屏 | 812×375 下文档 / 可视宽均为 797px；弹层 460×271.6px，位置显示“第 2 / 3 条”，选择器与移动按钮均为 44px 高。 |
| Desktop | 1280×820 下弹层 460px；375×812 下弹层 360px、位置行 318.4×56px，无横向溢出。 |
| 多设备刷新 | Host 把打开弹层中的条目移到队首后，位置、选择值和三个边界动作同步到最新修订，弹层未关闭。 |
| Tauri / NSIS | release 21.21s；安装包 8,234,040 bytes，SHA-256 `017C94EC828F9E06574EAD1FFB6D6A624DBB9406EBEC0DEEFD8B9319573F5128`。 |
| 已安装桌面壳 | ProductVersion / FileVersion 0.1.7，23,204,352 bytes；PID 190144。 |
| 已安装服务 | PID 193532；14,200,832 bytes，SHA-256 `589D53BADFB43242FAB168E93E0C6F40A76328EB219C8AE35FF454CF48C24D69`，与打包输入一致。 |
| 安装态能力 | TCP 4545 / 46899 均由正式 sidecar 监听；SSDP、FCast、mpv、Bonjour 可用；Remote、Desktop、Host、Service Worker 均加载 v75。 |

## 下一批精简候选

1. 长队列多选后一次“移到下一条 / 队尾 / 移出”，仅在用户进入选择模式后出现工具条。
2. 对连续剧集做可折叠视觉分组，但底层仍保持一个共享队列，上一集 / 下一集不分叉。
3. 为访客设备增加可选“本次 / 2 小时 / 永久”配对时效，默认不改变现有永久配对。
4. 把“压低其他内容音量”做成默认关闭的站点规则，触发后沿用现有原因记录与一键撤销。
