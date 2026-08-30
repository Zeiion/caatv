# 播放控制内应用声音去向验证

日期：2026-08-30

## 目标

验证系统媒体的完整播放控制卡能够就近呈现应用扬声器路由，并在路由条件暂不满足时保留可发现、可解释的控件位置。

## 语义

- 播放卡代表一个 Windows GSMTC 媒体来源。
- 扬声器路由仍由 Windows Core Audio 按应用进程执行；播放卡通过 `audioProcess` 匹配活动音频应用的 PID。
- 同一进程中的多个媒体会话共享声音去向，例如同一 Chrome 进程的多个标签页不能在此被拆成独立物理输出。
- 媒体尚未发声时可能没有 Core Audio 会话和 PID，控件显示“开始播放后检测应用输出”；检测成功后随 Host 轮询原地启用。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go run ./cmd/caatv-server -addr 127.0.0.1:4552 -assets-dir ui -data-dir .tmp/audio-entry-qa -name "CAATV Audio Entry QA"
```

## 实页结果

| 场景 | 结果 |
| --- | --- |
| 375×812、单输出设备 | PlayBridge 完整播放卡中的“声音去向”可见，294.4×62px；下拉框禁用并显示“连接第二个扬声器后可切换” |
| 812×375、单输出设备 | 控件可见，610.4×62px；页面 `clientWidth=scrollWidth=797`，无横向溢出 |
| 可访问名称 | 下拉框暴露“PlayBridge 声音去向”，禁用使用原生 `disabled` 语义，不只依赖颜色 |
| 缓存 | 页面加载 `/assets/remote-v2.js?v=96`；Service Worker 缓存名为 `caatv-shell-v96` |
| 浏览器日志 | 无 warning / error |

双输出设备下的真实路由写入与恢复已由 `TestAudioRoutingLiveEnumeration` 的既有集成测试覆盖；本轮没有为了视觉验证修改用户当前应用的声音去向。
