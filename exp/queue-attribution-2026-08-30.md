# 多设备队列添加者溯源（2026-08-30）

## 用户意图与取舍

多台手机可以共同管理同一台电脑的待播队列，但不应该靠“控制权”或设备锁阻止别人操作。真正需要补足的是可解释性：每条内容是谁最先加入的、最新一次队列调整是谁做的，以及另一台设备调整位置后是否仍能追溯原添加者。

本轮因此只增加紧凑元信息，不增加页面、常驻按钮或所有权限制：

- 队列条目持久化 `addedBy`，相同 URL 被另一台设备移动到下一条或队尾时保留原添加者。
- `lastChange.actor` 继续记录最新操作者，因此“谁加入”和“谁刚刚移动”互不覆盖。
- 本机 API 用受控请求头区分“桌面端”和“Host Web”；请求带 token 时优先验证并使用配对设备名称，非法 token 即使来自 localhost 也返回 401。
- Remote 与 Desktop 在原来源行追加“设备名 添加”；来源与设备名相同则去重。
- Host Web 只在最近操作附近预览前三条与总数，避免把管理页变成第二个媒体库。

UI/UX 规则对实现的具体影响：元信息列使用 `min-width: 0`、单行省略和固定操作区，长标题与长设备名不能挤压“播放 / 管理 / 撤销”；黑色 + 绿色设计令牌、44px 触控目标和既有信息层级保持不变。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(TracksOriginalAdder|Position|Undo)' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.5_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 队列添加者定向回归 | 4 项通过，包内 0.140s；Alice 加入后 Bob 调整位置仍保留 Alice，最新操作者为 Bob；Host Web 本机身份正确；localhost 非法 token 返回 401。 |
| Go 全量回归 | 通过；`cmd/caatv-server` 0.340s、`internal/app` 2.226s、`internal/control` 0.243s、`internal/store` 0.276s。 |
| CSS 与前端契约 | Tailwind 构建通过；27 组契约通过，Remote JS 106、Remote CSS 36、Desktop JS 74、Desktop CSS 22、Host JS 42、Host HTML 8、Host CSS 源 9；三份主 JavaScript 语法通过。 |
| Rust | `cargo test` 1 项通过，完整编译与测试 3.89s。 |
| Remote 375×812 / 667×375 | 文档横向溢出均为 0；长标题 `400/261px`、长设备元信息 `298/261px`，真实发生单行省略；横屏队列宽 620px，撤销按钮仍可见。 |
| Desktop 1280×720 / 375×812 | 三条添加者信息完整进入可访问文本；窄窗队列宽 326px、元信息列 248px，长设备名 `298/248px` 省略，文档横向溢出为 0。 |
| Host Web 1280×720 / 375×812 | 显示 `3 条`并预览前三条；手机宽度预览 340.4px、行宽 314.8px、标题列 263px，文档横向溢出为 0。 |
| 浏览器控制台 | Remote、Desktop、Host Web 均为 0 warning / error。 |
| Tauri / NSIS | 0.1.5 release 20.78s；NSIS 8,231,680 bytes，SHA-256 `20064928FC5D05726143438E51D74BF7551FAD88A2433A4F13D059ED58D38C20`。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.5，23,185,408 bytes；PID 187508，已启动。 |
| 已安装服务 | PID 189956；14,181,888 bytes，SHA-256 `14737A0EE5E63EA0D020848846D69AE6FF6E70B07ABEF16AB86010EDC650829F`，与打包输入一致；TCP 4545 / 46899 正常监听。 |
| 接收器与资源 | SSDP、FCast、mpv、Bonjour 均可用；Remote、Desktop、Host 与 Service Worker 均加载 v71。 |

## 后续候选

1. 当某设备打开队列管理面板期间队列修订发生变化，原位提示“队列已被另一设备更新”并刷新边界按钮，不引入锁。
2. 为配对设备提供简洁的别名管理，解决系统默认手机名称过长或重复的问题。
3. 将同一剧集 / 播放列表连续加入的内容视觉分组，但底层仍保持一个共享原子队列。
4. 最近队列操作可按需展开到最近 3 条，仅用于解释冲突，不常驻占用主界面。
