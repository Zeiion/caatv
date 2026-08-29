# CAATV Mobile

CAATV Mobile 是 Android / iOS 原生发现壳。它使用系统 Bonjour / DNS-SD API直接查找桌面端发布的 `_caatv._tcp`，选择电脑后加载该电脑提供的 V2 手机界面。配对 token、Cookie 和 Web Storage 都由系统 WebView 持久保存。

移动端视觉规范位于 `design-system/caatv-mobile/MASTER.md`：使用系统字体、中性背景、单一蓝色动作色和原生列表模式，禁止渐变光斑、超大标题、悬浮胶囊导航以及把每个动作做成厚重卡片。iOS 发现页跟随系统 light/dark appearance；共享遥控页保持适合全屏媒体场景的深色界面。

## 用户流程

1. 手机和电脑连接同一个 Wi-Fi。
2. App 自动列出附近 CAATV 电脑。
3. 第一次选择电脑后，在 V2 配对页输入桌面显示的 6 位码。
4. App 保存 receiver ID 与 URL；下次冷启动先快速探测上次电脑，在线则自动进入，离线则继续展示发现列表。
5. 点手机界面顶部的接收器名称，会通过 `CAATVNative.openDevicePicker()` 回到原生设备选择器。
6. Bonjour 被访客网络、AP isolation 或路由器组播设置阻断时，可以输入电脑页面显示的 IP 地址。

## 发现协议

服务类型：`_caatv._tcp.local`

| TXT | 含义 |
| --- | --- |
| `id` | 稳定 receiver ID，用于自动重连 |
| `device` | 用户可见电脑名称 |
| `proto=caatv` | 协议身份 |
| `path=/remote` | 手机入口 |
| `api=/api/bootstrap` | 健康检查入口 |
| `url` | 可直接访问的手机 URL |
| `ver=2` | 当前移动发现 contract |

## Android

位置：`mobile/android`

- Android 8.0+（minSdk 26）。
- 使用 `NsdManager` 解析 DNS-SD；旧系统显式持有 `WifiManager.MulticastLock`。
- 声明 Internet、Wi-Fi multicast 与 Android 17+ `ACCESS_LOCAL_NETWORK` 权限。
- WebView 支持多文件选择，因此 V2 “上传并播放”在 App 中可用。

本机当前没有 JDK / Android SDK，无法在 Windows 环境生成真实 APK。安装 Android Studio（JDK 17、SDK 35）后：

```powershell
cd mobile\android
gradle :app:assembleDebug
# APK: app\build\outputs\apk\debug\app-debug.apk
```

也可以直接用 Android Studio 打开 `mobile/android`，选择真机后运行。

## iOS / iPadOS

位置：`mobile/ios`

- iOS 16+。
- 使用 `NetServiceBrowser` 持续浏览 Bonjour。
- Xcode 工程由 XcodeGen 配置生成，包含 `NSLocalNetworkUsageDescription`、`NSBonjourServices` 与本地 HTTP ATS 配置。
- WKWebView 在 document-start 注入与 Android 同名的设备选择 bridge。

需要 macOS、Xcode 和 XcodeGen：

```bash
cd mobile/ios
xcodegen generate
open CAATVMobile.xcodeproj
```

在 Xcode 中选择开发团队和真机后运行。首次发现会弹出 iOS 本地网络权限。

## 无工具链验证

```powershell
npm run mobile:verify
go test ./internal/app -run TestMDNSResponseAdvertisesCAATVService -count=1
```

`mobile:verify` 校验 Android/iOS 权限、系统发现 API、稳定 ID、原生 Web bridge、服务端 TXT contract 和 Web 端 JavaScript 语法。
