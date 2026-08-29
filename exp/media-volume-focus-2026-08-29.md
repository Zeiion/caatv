# 多来源音量聚焦实验（2026-08-29，v57）

## 目标

多个视频、音乐或投屏来源可以同时保留画面，但用户能用一次操作突出当前想听的来源；任意手机、Desktop 或 Host Console 都能看到和撤销同一状态，不用争夺“主控设备”。

本轮选择“把其他应用降到 15%”而不是暂停或直接静音：它保留了其他内容的视觉连续性，也让用户仍能察觉会议、直播或下一段内容已经开始。自动规则默认不启用，避免 CAATV 在用户没有明确操作时改变声音。

## 动作语义

| 动作 | 行为 | 安全边界 |
| --- | --- | --- |
| 压低其他 | 保留目标应用的当前音量，其他符合条件的播放应用降到 15% | 目标必须正在播放；不处理已静音、已低于 18% 或无独立音量能力的来源 |
| 切换声音焦点 | 若新目标之前被 CAATV 压低，先恢复其原音量，再压低原目标 | 同一应用的多个会话按 `audioProcess` 去重，避免重复写应用级音量 |
| 恢复音量 N | 恢复 CAATV 记录的原音量 | 只恢复仍接近 15% 的来源；检测到用户或外部修改时保留新值 |
| 手动调节来源音量 / 静音 | 继续走原 `media_session` 精确音量动作 | 成功后该来源立即退出自动恢复集合，用户意图优先 |

`mediaGroupDucked` 与 `mediaGroupAudioTarget` 存放在 Go 服务端，使用现有媒体组互斥锁保护；`media_group` 和普通 `media_session` 动作继续通过同一串行入口，两个控制端同时点击不会把恢复和压低步骤交错。状态没有 owner，只描述 CAATV 当前还负责恢复哪些音量。

Windows Core Audio 的独立音量本质上是应用 / 音频进程级能力，而不是浏览器标签级能力。因此同一 Chrome 进程下的两个网页不会伪装成可独立压低；Bilibili、抖音等标签页级精确音量继续由 CAATV 浏览器助手按 `pageId` 控制。

## 交互设计

沿用 v56 的“播放来源”区域，不新增页面、底栏入口或紫色主题：

- Remote 在当前所选来源旁显示“压低其他”，聚焦稳定后改为“声音已突出”，并用 `aria-pressed` 表达状态。
- Desktop 与 Host 在每个来源操作行提供同一动作；存在恢复记录时，列表头才渐进显示“恢复音量 N”。
- 成功反馈说明“其他应用降到 15%”或恢复数量，失败反馈直接说明目标未播放、能力不可用或没有可压低对象。
- 新增按钮全部至少 44px，并通过 `flex-wrap` / 响应式网格适应 375px 竖屏与短高度横屏；Remote / Desktop 保持 `rgb(11, 11, 12)` 纯黑背景和原蓝色状态色。

设计复核采用 `ui-ux-pro-max` 的渐进披露、明确状态文本、颜色不作为唯一信号、44px 触控目标、横屏可操作和异步反馈规则。功能不引入新的装饰、动画或首屏信息层级。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run '^TestMediaGroup' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

安装版动作：

```powershell
$body = @{ type = 'media_group'; action = 'duck_others'; targetId = 'Chrome' } | ConvertTo-Json
Invoke-RestMethod -Uri 'http://127.0.0.1:4545/api/host/action' -Method Post -ContentType 'application/json' -Body $body
Invoke-RestMethod -Uri 'http://127.0.0.1:4545/api/host'

$body = @{ type = 'media_group'; action = 'restore_ducked'; targetId = '' } | ConvertTo-Json
Invoke-RestMethod -Uri 'http://127.0.0.1:4545/api/host/action' -Method Post -ContentType 'application/json' -Body $body
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 单元测试 | 6 组媒体编组测试通过；包含应用去重、焦点切换、手动覆盖、外部覆盖和瞬时枚举失败 |
| 全量回归 | Go 全绿；22 组前端 / 移动端契约和三份主 JavaScript 语法通过 |
| 真实压低 | Chrome 与 PlayBridge 同时播放；突出 Chrome 后 PlayBridge 100% → 15%，Chrome 保持 100%，两者画面均未被 CAATV 暂停 |
| 真实恢复 | “恢复音量 1”后 PlayBridge 回到 100%，共享恢复计数归零 |
| 真实手动覆盖 | PlayBridge 被压低后手动设为 42%，恢复记录自动移除；旧原音量没有覆盖用户新选择 |
| 三端布局 | 375×812 Remote、812×375 Remote、1280×720 Desktop、375×812 Host 均无横向溢出；相关按钮均为 44px |
| 安装态 | v57 覆盖安装成功，Remote / Desktop / Host / Service Worker 版本一致，TCP 4545 / 46899 监听正常 |

## 后续可用功能候选

- **命名声音场景**：保存“电视 + HDMI”“夜间耳机”“会议 + 音乐”等目标扬声器、各应用音量与聚焦偏好，一键切换但始终可撤销。
- **可选自动聚焦规则**：仅在用户主动开启后，当某站点或应用开始播放时自动压低其他来源；UI 显示触发来源、规则名称、时间和撤销入口。
- **最近自动动作记录**：把自动移屏、自动全屏、自动字幕、音量聚焦聚合成简短时间线，用来回答“为什么刚才变了”。
- **设备热插拔回退**：耳机或 HDMI 断开时按用户指定优先级选择替代输出，并在三端显示回退原因，不静默改道。
- **临时播放组**：三个以上来源时可命名“比赛多画面”“学习资料”等组；默认界面只显示当前活跃组，避免长期配置占满首屏。
- **标签页级声音焦点**：由浏览器助手按 `pageId` 调整单个网页媒体元素；这条路径可区分同一 Chrome 中的 Bilibili 与抖音，Core Audio 应用级聚焦则继续作为通用降级。
- **统一归一化而非固定百分比**：根据当前来源响度或用户保存的相对比例调整各应用；需要明确上限、撤销和本地隐私边界后再实现。
