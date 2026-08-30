# 移动原生系统媒体控制实验（2026-08-30）

## 目标

让 Android / iOS 原生 App 在通知栏、锁屏、控制中心和耳机按键中控制电脑“当前播放”，不再要求手机 WebView 保持前台。界面继续精简：不新增手机页面或首页常驻按钮，只把现有当前播放能力映射到操作系统已有入口。

## 数据与安全契约

- `GET /api/mobile/media` 从 Cast、浏览器助手、Windows 系统媒体会话中选择一个当前来源，返回标题、来源、状态、进度和 `canPlay / canPause / canNext / canPrevious / canSeek`。
- 优先级为正在 Cast、正在播放的浏览器助手、正在播放的 Windows 媒体会话，再回退到仍可控制的暂停来源；普通前台视频不进入原生系统卡，因为其状态与精确能力无法可靠确认。
- `POST /api/mobile/media` 只接受 `play / pause / next / previous / seek`。原生端必须回传上次看到的 `kind + targetId`，服务端执行前重新解析当前来源，来源或内容变化时以 409 拒绝。
- 浏览器动作精确定向 `pageId`；Windows 媒体动作精确定向 session ID；Cast 复用现有播放会话和队列。多台设备不持有独占租约，最后一个仍然有效的用户意图生效。
- 进度被钳制到 `[0, duration]`，NaN、Infinity、负数和异常长 duration 会在服务端清理，避免污染系统时间轴。

## 平台实现

| 平台 | 实现 | 失效策略 |
| --- | --- | --- |
| Android | 前台 `MediaControlService` + framework `MediaSession` + MediaStyle；通知、锁屏、耳机键映射真实能力，Android 14+ 标记“CAATV Desktop”远程播放。 | 没有当前内容或配对失效时撤销会话；短暂网络失败保留最后有效状态并继续 3.5 秒轮询；缓冲态不生成无效播放按钮。 |
| iOS | `MPNowPlayingInfoCenter` + `MPRemoteCommandCenter`；播放暂停、上下项、10 / 30 秒跳转与精确位置直接请求电脑。 | 没有内容或配对失效时清空 Now Playing；短暂网络失败保留最后状态；不声明虚假后台音频、不播放静音保活。 |
| WebView bridge | Remote 仅在已配对且存在当前播放时传入 `{origin, token}`；双端原生层再次验证主框架同源。 | token 只在内存和请求头使用；返回设备选择、断开或无当前播放时立即清除原生会话。 |

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
gofmt -w internal/app/mobile_media.go internal/app/mobile_media_test.go
go test -count=1 ./internal/app -run TestMobileMedia -v
node scripts/verify-mobile.mjs
go test -count=1 ./...
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
```

## 自动化结果

| 检查 | 结果 |
| --- | --- |
| Go 定向控制 | 通过；覆盖未配对拒绝、浏览器当前来源、播放会话优先、暂停定向、陈旧目标拒绝且命令序号不增长、999 秒钳制到 300 秒，以及下一项精确映射。 |
| 移动契约 | 39 组通过；包含 Android 权限 / 前台服务 / MediaSession / MediaStyle、iOS Now Playing / Remote Command、同源 WebView bridge、v86 静态资源，以及既有长按和选集行为回归。 |
| Go 全量 | 最终通过；`cmd/caatv-server` 0.334s、`internal/app` 2.862s、`internal/control` 0.271s、`internal/store` 0.268s。 |
| Rust | Desktop 0.1.16 的 1 项测试通过，最终测试编译 1.80s。 |
| 平台工具链 | 当前 Windows 主机缺少 `java / gradle / adb / xcodegen / swift`，因此不能声称 Android APK 或 iOS 工程已真机构建；本次以源代码契约、服务端真实 handler 测试和桌面安装态回归覆盖可验证部分。 |
| CSS | Tailwind 构建通过，自身 986ms、完整命令 1.610s；保持既有黑色 + 绿色输出。 |
| Release / 安装 | release 编译 19.57s，完整 NSIS 构建 28.404s；安装包 8,319,282 bytes、SHA-256 `601CA8B44D7AC8F75C9BB51C1270F2F98D910E917D2BEB4A9C31029D10A1CAED`；静默安装 exit 0，3.379s。 |
| 安装态 | 桌面壳 0.1.16、23,486,464 bytes、SHA-256 `32BDA0A43F4CCEF838DA94E59AFD65493FE26E94A839E1970782D90BFF9BE291`、PID 236404；sidecar 14,482,944 bytes、SHA-256 `9337DD15292972F0D80CD964E1307406318BC4FDE855A1BF203AEE306AF248F4`、PID 220552，与打包输入一致。 |
| 正式运行态 | TCP 4545 / 46899 正常监听；Remote、Desktop、Host 均引用 `?v=86`，Service Worker 为 `caatv-shell-v86`；未配对访问 `/api/mobile/media` 返回 401。 |

## 后续候选

1. 在 macOS / Xcode 和 Android Studio 主机执行真实编译、真机锁屏、蓝牙耳机与车载媒体键矩阵，记录不同系统版本实际展示差异。
2. 如果播放器能报告稳定封面 URL，再给系统媒体卡增加经过尺寸与缓存限制的封面；不从任意网页抓取图片，也不让封面阻塞基础播控。
3. 只有在用户明确需要时增加系统媒体来源选择；默认仍自动选择唯一“当前播放”，避免把系统卡变成另一个任务管理器。
