# 系统媒体精确进度实验（2026-08-29）

## 目标

让 Remote、Desktop V2 和 Host Console 不只发送全局媒体键，而是对 Chrome、PlayBridge 等 Windows 系统媒体来源分别读取和设置绝对播放位置。浏览器助手原有的 Bilibili / 抖音标签页级快进、全屏、倍速、字幕、清晰度和音量仍保留。

## 接口依据

- Windows GSMTC `IsPlaybackPositionEnabled` 仅在来源支持改变播放位置时为真：<https://learn.microsoft.com/en-us/uwp/api/windows.media.control.globalsystemmediatransportcontrolssessionplaybackcontrols.isplaybackpositionenabled>
- `TryChangePlaybackPositionAsync(Int64)` 接收 100ns tick 表示的新位置并返回来源是否接受：<https://learn.microsoft.com/en-us/uwp/api/windows.media.control.globalsystemmediatransportcontrolssession.trychangeplaybackpositionasync>

CAATV 先读取能力位，再把 UI 的 0..duration 相对秒数加上会话 `StartTime`，转换为 ticks 调用定位接口。这样可以处理时间线起点不为 0 的来源；负值归零，超过时长的值钳制到结束点，NaN / Infinity 在进入 PowerShell 前拒绝。

## 交互设计

- 不增加一级导航。进度条紧跟在当前媒体会话的播放按钮下方；有应用音量时，音量继续位于进度之后。
- 拖动时实时更新 `当前位置 / 总时长`，提交期间禁用控件；来源拒绝或请求失败时恢复上一次位置。
- range 输入和动作按钮至少 44px，沿用原来的纯黑背景、蓝色主色和紧凑圆角，不引入紫色。
- 同一个电脑可同时列出多个来源，各进度条使用会话 ID 定向控制，不会抢占其他手机或其他播放来源。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./...
$env:CAATV_MEDIA_SESSION_POSITION_INTEGRATION='1'
go test ./internal/control -run TestMediaSessionPositionLiveNoOp -v -count=1
Remove-Item Env:CAATV_MEDIA_SESSION_POSITION_INTEGRATION
npm run tauri:build
& '.\desktop\tauri-shell\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.0_x64-setup.exe' /S
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 能力与边界单测 | 通过；覆盖 capability 字段、PowerShell action / env 合约、空会话 ID 与非有限数值拒绝 |
| App 动作路由 | 通过；`media_session / set_position / Chrome / 125.50s` 被定向到独立位置执行器 |
| PlayBridge 真实会话 | 通过；把 `com.playbridge.playbridgeDesktop` 无感定位到自身当前 3.023s，总时长 2115.079s，0.67s |
| 安装版真实 API | 通过；发现 2 个可定位会话；PlayBridge `3 / 2115.079s` 定位返回 `ok=true` |
| 前端契约 | 19 组通过；Remote 49 项、Desktop 29 项、Host 21 项，三份 JavaScript 均通过语法检查 |
| 375×812 Remote | 通过；Chrome 进度 12:09 / 45:33，range 44px，无横向溢出；同值提交显示“已跳到 12:09” |
| 812×375 Remote | 通过；进度条可见且 44px，底部导航在视口内，无横向溢出 |
| 1280×800 Desktop | 通过；PlayBridge 与 Chrome 两条进度均可见且 44px，纯黑 + 蓝色主色，无横向溢出 |
| 375×812 Host | 通过；两个会话进度均为 44px，无横向溢出、无 console error |
| Tauri / NSIS | 33.80s；安装包 8,123,288 bytes，SHA-256 `DC0BF596A0BB875970E098C907EF25203F0B299174B6AEAE09A649DFC05A1BB6` |
| 已安装 sidecar | 13,831,168 bytes，SHA-256 `105173EFF848349517B7144AF42AF4C6A1ADBCE26933F05AA6DDD216E067E184`；TCP 4545 / 46899 正常监听 |

## 边界

- 来源必须通过 Windows GSMTC 暴露时间线并启用位置控制。只报告时长但不接受定位的应用不会显示进度条。
- DRM、直播或应用自身策略仍可能在提交时拒绝定位；CAATV 会显示错误并回滚，不伪造成功。
- 浏览器助手仍是 Bilibili / 抖音网页播放器全屏、倍速、字幕和标签页独立音量的精确路径；系统媒体进度用于补齐 PlayBridge、原生播放器和未接入助手的浏览器媒体会话。
