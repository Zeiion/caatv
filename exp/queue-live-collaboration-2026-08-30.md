# 多设备队列实时协作提示（2026-08-30）

## 用户意图

共享控制的目标不是给某台手机加锁，而是让每台设备都能基于最新状态安全操作。服务端已有按队列项 ID 的原子动作，但 Remote / Desktop 的管理弹层会保留打开瞬间的“首项 / 末项”按钮状态；另一设备在弹层打开期间改序或删除条目时，旧界面最多会持续到用户重新打开。

本轮只增强现有队列状态条和管理弹层，不增加新页面、控制权、全屏弹窗或额外确认：

- 每端保存已经观察到的队列 `revision`；首次加载只建立基线，不显示“外部更新”。
- 新修订的 `lastChange.actor` 与本机身份不同时，原状态条显示“设备名 已更新队列”12 秒；本机动作立即恢复普通“最近队列操作”。
- 无障碍状态区只在真实外部修订到达时写入“操作者 · 动作 · 内容”，不在每次轮询重复播报，也不移动焦点。
- 打开的 Remote / Desktop 管理弹层按最新 items 重新查找条目、位置和边界；条目不存在时移除全部旧动作并原位说明“列表已经刷新”。
- 提示复用 56px 状态条和弹层头部固定区域；长设备名使用 `min-width: 0`、单行省略，操作按钮保持 `shrink-0`。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test -count=1 ./...
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.6_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

## 真实双设备闭环

临时服务使用 Alice 手机、Bob 平板和“客厅里的超长设备名称平板用于布局验收”三个配对身份：

1. Alice 在 Remote 打开队首管理弹层：设为下一条 / 上移为 disabled，下移可用。
2. Bob 从另一设备把该条目移到队尾：Remote 修订 2 → 3，弹层不关闭，设为下一条 / 上移变为可用，下移变为 disabled。
3. Bob 删除该条目：Remote 修订 3 → 4，弹层动作数量变为 0，显示“这条内容已不在待播队列，列表已经刷新”。
4. Desktop 对另一条队首重复改序：修订 5 → 6，弹层同样从首项边界切换为末项边界。
5. Remote 与 Desktop 接收 Bob 的外部修订时均显示 `queue-change is-external`，live region 为“Bob 平板 · 下移一位 · 内容”；Alice 自己下移后 class 恢复为普通 `queue-change`，live region 清空。
6. 超长设备名提示在 375px 下可视列 242px、内容 256px，`overflow:hidden + text-overflow:ellipsis + white-space:nowrap`，状态条高度稳定为 57.6px，完整上下文仍保留在 live region。

## 结果

| 检查 | 结果 |
| --- | --- |
| CSS 与前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 108、Remote CSS 38、Desktop JS 76、Desktop CSS 24、Host JS 44、Host HTML 10、Host CSS 源 10；三份主 JavaScript 语法通过。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.371s、`internal/app` 2.537s、`internal/control` 0.244s、`internal/store` 0.277s。 |
| Rust | `cargo test` 1 项通过，编译与测试 4.22s。 |
| Remote 双设备 | 外部改序后弹层保持打开并重算边界；外部删除后旧动作数量为 0；本机动作不误报。 |
| Desktop 双设备 | 外部改序后修订与弹层同步到最新；375×812 下弹层 360px、内容 358.4px，关闭按钮 52×44px，动作按钮 155.2×52px。 |
| Host Web | 外部修订显示设备名、绿色外部状态和完整 live 文本；375×812 无横向溢出。 |
| 长设备名 / 窄屏 | Remote、Desktop、Host 文档横向溢出均为 0；Remote 状态条 57.6px，长标签真实省略。 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error。 |
| Tauri / NSIS | 0.1.6 release 22.25s；NSIS 8,235,064 bytes，SHA-256 `CCC6E592A363F46EA4BAB6E64292235C2C53F2870BB6D8979FAF8D948C1BA23A`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.6，23,196,672 bytes；PID 175296，已启动。 |
| 已安装服务 | PID 194408；14,193,152 bytes，SHA-256 `3244281E4719441E9D4A425C04E545867418CC47862A0FDC88168341C3C1EA2F`，与打包输入一致；TCP 4545 / 46899 正常监听。 |
| 接收器与资源 | SSDP、FCast、mpv、Bonjour 均可用；Remote、Desktop、Host 与 Service Worker 均加载 v74。 |

## 下一批精简候选

1. 管理弹层显示“当前第 2 / 8 条”，仅在弹层内帮助判断移动结果，不占主列表空间。
2. 支持多选后一次“移到下一条 / 队尾 / 移出”，沿用现有原子动作并保留单条按钮作为无障碍替代。
3. 对同一剧集连续内容做视觉分组，但底层保持一个共享队列，上一集 / 下一集继续复用当前播放能力。
4. 为访客手机增加可选的临时配对有效期，默认仍永久配对，避免聚会结束后遗留设备。
