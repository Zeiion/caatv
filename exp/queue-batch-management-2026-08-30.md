# 队列批量管理（2026-08-30）

## 用户意图与交互取舍

长队列里逐条设为下一条、移到队尾或删除，会把共享队列管理变成重复劳动；但把复选框永久铺进主列表又会让手机端像后台管理系统。本轮采用渐进式批量模式：

- 只有完整“待播队列”且至少两条时，在“清空队列”旁显示小型“批量”；首页、当前播放和普通队列条目保持原样。
- 点击后复用原有 dialog / bottom sheet，不增加页面或导航；弹层内才出现原生 checkbox、全选 / 清除选择、完整“已选择 N 条”和三项动作。
- 零选择时三项动作使用原生 `disabled` 和 `aria-disabled`；“移出队列”继续使用红色危险语义，其余保持黑色 + 绿色。
- 每一行整块可点，手机触控行至少 62px；关闭按钮 44px、动作按钮 48px；列表独立滚动，底部动作一直可达。
- 另一设备更新队列时不关闭弹层、不清空仍有效的选择；删除项退出选区，新项默认不选中。重绘前后的同一 checkbox / 动作按钮保持键盘焦点，删除当前焦点项时落到相邻条目。

## 服务端并发语义

`POST /api/cast/queue/batch` 请求体为 `{ ids, action }`，其中 `action` 只接受 `next`、`end`、`remove`。

- 服务端在同一个队列锁内校验全部 ID，再完成变更；空列表、重复 ID、非法动作或任一 ID 缺失都整批拒绝。
- 请求 ID 的排列不决定结果，所选内容永远按服务端当前队列中的相对顺序组成一个块，避免多设备提交顺序不一致。
- `next` 把所选块放到队首，`end` 放到队尾，`remove` 整块移出；当前播放会话不受影响。
- 一批成功操作只产生一个 `revision`、一条 `lastChange` 和一个可撤销快照；无实际顺序变化时不伪造新修订。
- 失败请求不会改变顺序、修订或撤销链。实页探针用一个有效 ID 加一个缺失 ID 请求删除，得到 HTTP 400；修订保持 14，前后顺序完全相同。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
npm run mobile:verify
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.8_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

## 真实多设备闭环

验收时间：2026-08-30 04:35–04:50 CST。临时服务使用独立 `127.0.0.1:4563` 与隔离数据目录，正式安装态仍使用 4545 / 46899。

1. Host Web 建立第 1–8 集；Alice 手机选择第 2、5 集并执行“放到接下来”，顺序变为 `2, 5, 1, 3, 4, 6, 7, 8`，只产生“Alice 手机 · 2 条设为接下来”一次共享事件。
2. 手机重新打开批量弹层并选择第 3、4 集；Host Web 移出第 3 集并加入第 9 集。弹层保持打开，选择数从 2 变 1，第 4 集仍选中，第 9 集出现但未选中。
3. 手机聚焦并选中第 6 集，Host 再加入第 11 集；同步后焦点仍在第 6 集 checkbox，选中状态与“已选择 1 条”均保持，新项未选中。
4. Desktop 选择第 2、5 集并执行“移到队尾”，顺序变为 `1, 4, 6, 7, 8, 9, 10, 11, 2, 5`，弹层关闭且显示“2 条已移到队尾”。
5. Desktop 聚焦第 7 集，Host 加入第 12 集；弹层、焦点、选中计数保持，新项未选中。
6. 使用一个现存 ID 加 `queue-missing` 调用整批移出，返回 HTTP 400；修订前后均为 14，ID 顺序逐项相同。

## 响应式与无障碍实测

| 场景 | 结果 |
| --- | --- |
| Remote 375×812 | 文档宽 360px，无横向溢出；弹层 358×666px；队列行 64px；关闭 52×44px；三项动作均 48px 高。 |
| Desktop 375×812 | 文档宽 360px，无横向溢出；弹层 358×666px；队列行 62px；关闭 52×44px；零选择时三项动作均为原生 disabled。 |
| Desktop 812×375 | 弹层 458×308px；列表可视 69px / 内容 620px，内部滚动；底部操作区下沿 321px，小于 375px 视口；三项动作 48px。 |
| Host 375×812 | 文档宽与可视宽均为 360px；Remote、Desktop、Host 与 Service Worker 均加载 static v77。 |
| 多设备重绘 | 手机与 Desktop 均验证弹层不关闭、选区求交、新项不选、完整计数更新、同一条目焦点不跳离。 |
| 视觉 | 原 `#0B0B0C` 黑底、灰色表面与 `#32D583` 绿色主操作；危险动作红色；没有紫色，也不依赖颜色单独表达状态。 |

## 自动化与发布结果

| 检查 | 结果 |
| --- | --- |
| CSS / 前端契约 | Tailwind 构建通过；27 组契约通过；Remote JS 116、Remote CSS 41、Desktop JS 84、Desktop CSS 27；三份主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.312s、`internal/app` 2.623s、`internal/control` 0.266s、`internal/store` 0.278s。 |
| Rust | Desktop 0.1.8；1 项测试通过；编译与测试 4.26s。 |
| Tauri / NSIS | release 编译 21.03s；安装包 8,240,251 bytes，SHA-256 `222AC979ABB8769A371CECCA65BF7EB793837D1725D93112B430ED3ACE3F6CED`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.8，23,237,632 bytes；PID 182612；已启动。 |
| 已安装服务 | PID 199952；14,234,112 bytes，SHA-256 `E32775AAF28E1E1AE7C8CD5EE57C80C3360FF0CDB32D87463C9B22649640FE63`，与打包输入一致。 |
| 正式能力 | TCP 4545 / 46899 均由正式 sidecar 监听；DLNA / DIAL SSDP、FCast、mpv、Bonjour 均可用。 |

## 下一批精简候选

1. 队列超过 20 条后才显示弹层内搜索与“仅看已选”，短队列不增加控件。
2. 对连续剧集做可折叠的视觉分组与“选中本组”，底层仍保持一个共享线性队列。
3. 为多选块增加“一次移动到第 N 条”；继续用原生选择器和按钮，不依赖拖拽。
4. 增加访客设备的可选配对时效与权限范围，默认仍保持当前永久、共同控制语义。
