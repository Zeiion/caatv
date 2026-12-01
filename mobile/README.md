# CAATV Mobile

CAATV Mobile 是 Android / iOS 原生发现壳。它使用系统 Bonjour / DNS-SD API 查找桌面端发布的 `_caatv._tcp`，选择电脑后加载该电脑提供的手机界面。配对 token、Cookie 和 Web Storage 由系统 WebView 持久保存。它是电脑遥控客户端，不负责在手机上播放投屏媒体。

共享遥控网页使用 [项目设计规范](../DESIGN.md) 的暖白界面。原生设备发现页当前仍为深色：Android 使用 `MainActivity.kt` 中的配色，iOS 在 `CAATVMobileApp.swift` 显式设置 `.dark`，不是跟随系统外观。移动设计文档见 [MASTER.md](../design-system/caatv-mobile/MASTER.md)，原生与网页验收应分别记录。

## 用户流程

1. 手机和电脑连接同一个 Wi-Fi。
2. App 自动列出附近 CAATV 电脑。
3. 第一次选择电脑后按服务端配对策略连接：默认可信局域网模式允许免码配对，关闭后需要输入电脑显示的 6 位码。
4. App 保存持久化 receiver ID 与 URL；冷启动先核对上次地址的 hostId，地址变化时按同一 ID 重新发现并连接。连接失败后按 2、4、8、16、30 秒的间隔重试，随后每 30 秒重试一次。手动选机或切后台会暂停重试，返回前台时按当前选择恢复。
5. 原生发现每 10 秒重新解析已知电脑；桌面端每 15 秒发布当前地址，重启或 DHCP 更新后仍沿用同一 ID。手动输入地址后也会学习真实 ID；旧地址被其他电脑占用时不会自动连错。
6. 点手机界面顶部的接收器名称，会通过 `CAATVNative.openDevicePicker()` 回到原生设备选择器。
7. Bonjour 被访客网络、AP isolation 或路由器组播设置阻断时，可以输入电脑页面显示的 IP 地址。
8. 电脑有可控内容时，App 把标题、状态、进度和真实可用动作同步到系统媒体控件；通知栏、锁屏、控制中心和耳机按键直接请求当前电脑，不依赖后台 WebView 执行 JavaScript。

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
- Manifest 声明 Internet、Wi-Fi multicast 和 `ACCESS_LOCAL_NETWORK`；具体系统版本的运行时授权仍需实机验证。
- WebView 支持多文件选择，因此 V2 “上传并播放”在 App 中可用。
- 原生壳通过 `SensorManager` 读取加速度计，并经 `CAATVNative.setMotionSensorEnabled()` 桥接给共享遥控页；因此“摇晃找鼠标”不受局域网 HTTP 的浏览器安全上下文限制，App 进入后台或关闭开关后会停止采样。
- 播放期间以前台 `MediaControlService` 承载 Android `MediaSession`；通知和锁屏动作只包含当前来源真实支持的播放、暂停、上下项与进度能力，没有内容时立即退出服务。
- Android 14+ 仅在系统实际授予签名级 `MEDIA_CONTENT_CONTROL` 权限时补充远程设备标记；普通安装包使用标准 MediaStyle，播放控制不受影响。系统媒体按键通过已配对 token 调用 `/api/mobile/media`，每次都校验当前来源和目标 ID。

运行 CAATV Desktop 后，同一局域网的 Android 手机可直接打开 `http://<电脑IP>:4545/remote`，在“更多 → 连接与偏好”下载 0.2.3 Debug 测试包。固定直链为 `http://<电脑IP>:4545/downloads/caatv-android.apk`；服务端会以 APK MIME 类型和附件文件名返回。测试包是 Debug 签名，Android 可能要求授权当前浏览器安装未知应用。

Windows 开发机需要 JDK 17、Android SDK Platform 35、Build Tools 34.0.0 和 Platform Tools。仓库已提交 Gradle 8.9 Wrapper，因此构建不依赖全局 Gradle，也不强制安装 Android Studio：

```powershell
cd mobile/android
.\gradlew.bat :app:lintDebug :app:assembleDebug
# APK: app\build\outputs\apk\debug\app-debug.apk
```

构建后如需刷新 Web / Desktop 内置的下载包，在仓库根目录执行：

```powershell
.\scripts\stage-mobile-download.ps1
```

脚本会把构建产物复制到 `ui/static/downloads/CAATV-Mobile-0.2.3-debug.apk` 并输出字节数和 SHA-256；同时将指定 Git 修订中的移动源码、构建脚本及许可打入配套 ZIP。默认使用 HEAD，构建和打包应使用同一修订。重建 Desktop 后，即可从同一台电脑下载两份文件。

连接已开启 USB 调试的手机后可直接覆盖安装并启动：

```powershell
adb devices -l
adb install -r app\build\outputs\apk\debug\app-debug.apk
adb shell am start -n com.zeiion.caatv.mobile/.MainActivity
```

历史命令行环境的安装版本、校验值和复现结果记录在 `exp/android-build-environment-2026-08-30.md`；该记录不等同于当前提交已经重新构建。Android Studio 也可直接打开 `mobile/android`；真机调试无需安装模拟器。

## iOS / iPadOS

位置：`mobile/ios`

- iOS 16+。
- 使用 `NetServiceBrowser` 持续浏览 Bonjour。
- Xcode 工程由 XcodeGen 配置生成，包含 `NSLocalNetworkUsageDescription`、`NSBonjourServices` 与本地 HTTP ATS 配置。
- WKWebView 在 document-start 注入与 Android 同名的设备选择 bridge。
- Core Motion 通过同名 `CAATVNative.setMotionSensorEnabled()` bridge 提供加速度计数据；共享遥控页不依赖 HTTP 页面中的 `DeviceMotionEvent`。
- `MPNowPlayingInfoCenter` 与 `MPRemoteCommandCenter` 提供播放、暂停、上下项、10/30 秒跳转和精确进度；能力不可用时对应系统命令被禁用。
- CAATV 不播放静音音频、不声明虚假的后台音频模式；iOS 挂起后的保活时间由系统决定，但系统命令本身直接访问电脑，不依赖 WebView 定时器。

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

该命令是源码契约检查，不证明 Gradle / Xcode 编译成功、运行时权限获批或后台媒体操作可用。发布前分别记录平台、设备、系统版本、构建命令和实际操作结果，参见 [测试说明](../docs/TESTING.md)。

## 数据与安全

移动端保存接收器地址和连接凭据。遗失设备或不再共享的浏览器应在电脑 Host 设备列表解绑；仅修改配对码不会撤销已有连接权限。应用允许连接局域网 HTTP 服务，传输不会因此自动加密；只连接自己信任的电脑与网络，参见 [安全说明](../SECURITY.md)。

## 动态地址恢复验证

Android 在 `mobile/android` 下运行 `./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug`，单元测试覆盖 DHCP 地址变化、错误 hostId、主动选择设备和过期异步探测。

macOS 在仓库根目录运行 `swiftc mobile/ios/Sources/ReceiverReconnectPolicy.swift scripts/test-mobile-reconnect.swift -o /tmp/caatv-mobile-reconnect-test`，再执行 `/tmp/caatv-mobile-reconnect-test`；iOS 完整编译仍按上文 Xcode 流程执行。

这些检查不替代手机与电脑在真实 Wi-Fi 下更换 DHCP 地址后的验收。
