# 不抢占当前播放的“接着播放”（2026-08-30）

## 问题

当前播放卡已经有上一集 / 下一集、±10 秒、±30 秒、进度、倍速和全屏，但收藏、最近播放以及 Host 本地文件仍以“立即播放”为主。用户在另一台手机上找好下一条内容时，只能立刻打断电脑上正在看的内容，或者先复制链接再绕到待播表单。

## 设计结果

- 链接表单明确区分“立即播放、接着播放、加到队尾”，不再用含糊的“加入待播”。
- 收藏与最近播放列表只常驻一个主播放按钮和一个“更多”，二级原生 `dialog` 提供从头播放（存在有效续播点时）、接着播放和加到队尾。
- Desktop 媒体库复用相同信息架构；Host Web 本地媒体提供“投屏、接着播、队尾、收藏”。
- 没有新增页面、导航项、队列副本或设备控制权；所有入口写入同一个 Host 队列。
- 继续使用 `#0B0B0C` 黑色与 `#32D583` 绿色主色。新增触控目标至少 44px，动作面板按钮 52px。

## 原子队列语义

`POST /api/cast/queue` 新增可选字段：

```json
{
  "url": "https://example.com/video.mp4",
  "queuePosition": "next"
}
```

- `next`：插入待播队首，即当前内容结束后的下一条。
- `end`：插入队尾。
- 如果相同规范化 URL 已在队列，显式位置请求会在服务端锁内移动并刷新原条目，不产生重复项。
- 不传 `queuePosition` 时保留旧兼容行为：重复 URL 仍返回错误。
- 队列已满时，移动已有条目仍允许；只有新增条目受 24 条上限约束。
- UI 成功或失败后都会刷新 Host 最新状态。多个手机连续操作只提交内容与目标位置，不提交过期的完整队列。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestCastQueue(Position|Move|Reorder|Clear)' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.3_x64-setup.exe' /S
Invoke-RestMethod http://127.0.0.1:4545/api/host
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 队列定向回归 | 通过，包内 0.157s；覆盖 next / end、新增、已有 URL 移动、ID 保留、续播点更新、旧重复行为和非法位置。 |
| Go 全量回归 | 通过：`cmd/caatv-server` 0.306s、`internal/app` 2.292s、`internal/control` 0.255s、`internal/store` 0.266s。 |
| 前端契约 | 26 组通过；Remote JS 100、CSS 35，Desktop JS 67、CSS 21，Host JS 36、Host CSS 源 7；三份主 JavaScript 语法通过。 |
| Rust | 1 项稳定 sidecar 路径测试通过。 |
| Remote 375×812 | 黑色背景；三项表单动作各 93×50px，列表主操作 / 更多 52×44px；底部面板 360×147px，动作 52px；无横向溢出，打开后焦点在关闭按钮。 |
| Remote 320×640 | 三项表单动作各 75×50px；底部面板 305×147px；文档宽 305px，无横向溢出。 |
| Desktop 1280×720 | 列表主操作 / 更多 58×44px；居中面板 460×156px，动作 52px；无横向溢出。 |
| Desktop 320×640 | 文档宽 305px；列表按钮 58×44px；贴底面板 305×155px，无横向溢出。 |
| Host 1280 / 375 | “接着播 / 队尾”均 44px 高；375px 下各 149×44px，文档宽 360px，无横向溢出；控制台 0 warning / error。 |
| 不抢占闭环 | 手机收藏、链接表单、Desktop 收藏与 Host 本地文件均完成 next / end；全程 `cast.active=false`，队列最多 4 条时唯一 URL 也是 4，已有内容只移动不重复。 |
| Tauri / NSIS | Desktop 0.1.3 构建通过；NSIS 8,214,482 bytes，SHA-256 `CD99C1BF7F952C36651D9D1C68E382A9E07CDCD752A056045B2D3B08DA6FDD00`。 |
| 已安装服务 | Desktop PID 174888、sidecar PID 182848；sidecar 14,138,880 bytes，SHA-256 `307FAD4043BA461C74F7D4211FE03B9E6E8B717EB8349FE3F5A02FB8C88D1BCC`，与打包输入一致。 |

## 下一批高价值候选

1. 队列播放方式：顺序播放、列表循环、单集循环；默认仍为顺序播放，只在队列设置中出现。
2. 最近一次队列操作的“撤销”与操作者提示，让多设备协作更透明，但仍不引入设备锁。
3. 浏览器助手的当前标签增加“接着播放”；只有可解析媒体源时入队，普通网页保持标签级控制，避免把不可播放页面塞入 mpv 队列。
4. 可选的自动音量聚焦规则：新内容开始后压低其他来源，必须显示触发原因并提供一键撤销，默认关闭。
5. 多选收藏 / 最近播放后批量“接着播放”；保持选中顺序，第一条入 next，其余依次接在后面。
