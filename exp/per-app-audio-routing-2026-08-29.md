# 按应用 / 按内容选择声音去向实验（2026-08-29）

## 目标

让同一台电脑上的不同播放来源选择不同扬声器，同时保证界面不会把“当前恰好从默认设备播放”误解成“已固定到该设备”。直链媒体和本地媒体还需要在启动 mpv 前选择输出，并能在播放中切换。

## 实现边界

- Windows 活动端点和跨端点音频会话通过 MMDevice / WASAPI 枚举。
- 按进程固定输出使用 Windows 音量混合器同类的 Audio Policy 接口，隔离在短生命周期 PowerShell + C# 辅助进程中；Windows 10 / 11 使用不同接口 IID。
- `deviceId` 表示会话当前实际所在端点；`routeDeviceId` 表示持久固定端点。后者为空即“跟随系统默认”。
- mpv 启动使用 `--audio-device=wasapi/{GUID}`，运行中使用 JSON IPC 更新 `audio-device`。
- 浏览器标签页不能可靠绑定独立的物理端点，因此标签页保留页面级音量，物理输出按 Chrome / Edge / Firefox 应用进程选择。

参考实现和平台资料：

- EarTrumpet AudioPolicy 接口布局：<https://github.com/File-New-Project/EarTrumpet/blob/master/EarTrumpet/Interop/MMDeviceAPI/IAudioPolicyConfigFactory.cs>
- Microsoft stream routing：<https://learn.microsoft.com/en-us/windows/win32/coreaudio/getting-the-default-device-endpoint-for-stream-routing>
- Microsoft `IAudioSessionControl2`：<https://learn.microsoft.com/en-us/windows/win32/api/audiopolicy/nn-audiopolicy-iaudiosessioncontrol2>

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
npm run mobile:verify
go test ./... -count=1
$env:CAATV_AUDIO_ROUTING_INTEGRATION='1'
$env:CAATV_AUDIO_ROUTING_ROUTE_INTEGRATION='1'
go test -count=1 -run TestAudioRoutingLiveEnumeration -v ./internal/control
npm run tauri:build
```

## 真机结果

| 项目 | 结果 |
| --- | --- |
| 操作系统策略 | Windows 11，`windows-11` Audio Policy 接口 |
| 输出设备 | 2 个：JBL Go 3 默认扬声器；NVIDIA HDMI 通信设备 |
| 活动应用 | 4 个：游戏、Chrome、PlayBridge、Steam，跨两个真实端点枚举成功 |
| 持久路由写入 | 隔离 `SoundPlayer` 进程固定到目标设备后，快照返回目标 `routeDeviceId` |
| 恢复系统默认 | 清空持久端点后，快照中的 `routeDeviceId` 恢复为空 |
| 路由集成测试 | 4.14s，通过 |
| Go 全量回归 | 全部通过；`internal/app` 1.958s，`internal/control` 0.325s |
| 前端契约 | 18 组全部通过；Remote 36、Desktop 23、Host 16、SW 7 |
| 手机 375px | 无横向溢出；应用选择器 44px；投屏表单选择器 48px |
| 手机 812×375 | 无横向溢出 |
| Desktop 1280px | 无横向溢出；纯黑背景，无渐变；选择器 44px |
| 正式安装 | v50 静默覆盖安装成功，4545 / 46899 监听正常 |

## 缓存实验记录

首个 v49 安装包构建后，已有 PWA 会继续命中同 URL 的较早 v49 JavaScript，因此仍显示 `package:media_kit`，并把实际端点错误选成固定端点。将 Service Worker cache 名与所有 Remote / Desktop / Host 静态资源 URL 同步升级为 v50 后重新安装，实机页面显示 Chrome / PlayBridge / Steam，三个未固定应用均正确选中“跟随系统默认”。

## 风险和后续实验

- Audio Policy 接口未正式公开。未来 Windows 版本变更时应明确报错并保留系统默认声音，不修改防火墙或全局默认端点。
- 当前开发机没有可直接验收的 mpv 可执行文件；参数生成、IPC、输入净化和失败不降级均有测试，正式环境仍需完成一次两台真实扬声器间的播放中热切换听感测试。
- 后续可增加命名声音场景，例如“观影：视频到 HDMI、聊天到耳机”“会议：浏览器与会议软件到耳机”，并提供一键恢复全部应用为系统默认。
- 后续应覆盖设备热插拔：固定端点离线时显示原因，允许一键改为跟随默认，避免静默无声。
