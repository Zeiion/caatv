# Android 构建环境与 Debug APK（2026-08-30）

## 实现结构

CAATV Android 端不是另一套独立遥控业务，而是一个原生发现与系统集成壳：

1. `ReceiverDiscovery.kt` 使用 Android `NsdManager` 浏览 `_caatv._tcp.local`，解析电脑发布的稳定 ID、名称与 `/remote` 地址。
2. `MainActivity.kt` 负责附近电脑列表、上次设备自动重连、手动 IP 兜底和受信任同源 WebView；WebView 加载桌面端提供的共享手机 UI，因此网页端控制能力与 Android App 不会分叉。
3. 原生 bridge 提供设备选择、文件上传与加速度计采样；“摇晃找鼠标”不依赖局域网 HTTP 页面的安全上下文。
4. `MediaControlService.kt` 用前台 `MediaSession` 把电脑当前播放映射到通知栏、锁屏和耳机按键，并直接调用配对保护的 `/api/mobile/media`。

## 已安装环境

| 组件 | 版本 / 位置 | 校验或用途 |
| --- | --- | --- |
| Microsoft OpenJDK | 17.0.20.1 LTS，`C:\Program Files\Microsoft\jdk-17.0.20.101-hotspot` | AGP 8.7 要求 JDK 17 |
| Android Command-line Tools | Windows `15859902`，`%LOCALAPPDATA%\Android\Sdk\cmdline-tools\latest` | Google 官方包 SHA-256 `90ae805d20434428bffcb699c290860f19bb5f66a67e6b330067e3de801fb04a` |
| Android SDK Platform | API 35 revision 2 | 对应项目 `compileSdk = 35` |
| Android Build Tools | 34.0.0 | AGP 8.7 的默认 / 最低兼容版本 |
| Android Platform Tools | 37.0.1，ADB 1.0.41 | 真机发现、安装和日志 |
| Gradle | 8.9 | 官方二进制 SHA-256 `d725d707bfabd4dfdc958c624003b3c80accc03f7037b5122c4b1d0ef15cecab` |
| Gradle Wrapper JAR | 仓库 `mobile/android/gradle/wrapper/gradle-wrapper.jar` | 官方 SHA-256 `498495120a03b9a6ab5d155f5de3c8f0d986a449153702fb80fc80e134484f17` |

用户环境变量已配置为：

- `JAVA_HOME=C:\Program Files\Microsoft\jdk-17.0.20.101-hotspot\`（机器级，由 JDK 安装器设置）
- `ANDROID_HOME=C:\Users\Zeiion\AppData\Local\Android\Sdk`
- `ANDROID_SDK_ROOT=C:\Users\Zeiion\AppData\Local\Android\Sdk`
- `GRADLE_HOME=C:\Users\Zeiion\AppData\Local\Programs\Gradle\gradle-8.9`
- 用户 `Path` 已加入 ADB、SDK Manager 与 Gradle；安装后新开的终端会自动读取。

Android Studio 和模拟器未安装。二者不是命令行构建或 USB 真机调试的必要条件，后续需要布局预览、Profiler 或虚拟设备时再补即可。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run mobile:verify

cd mobile\android
.\gradlew.bat :app:lintDebug --no-daemon
.\gradlew.bat :app:assembleDebug --no-daemon

adb devices -l
adb install -r app\build\outputs\apk\debug\app-debug.apk
adb shell am start -n com.zeiion.caatv.mobile/.MainActivity
```

若在尚未重开的旧终端中运行，可为当前进程临时补充：

```powershell
$env:JAVA_HOME='C:\Program Files\Microsoft\jdk-17.0.20.101-hotspot'
$env:ANDROID_HOME='C:\Users\Zeiion\AppData\Local\Android\Sdk'
$env:ANDROID_SDK_ROOT=$env:ANDROID_HOME
```

## 结果

| 检查 | 结果 |
| --- | --- |
| Gradle Wrapper | 8.9；发行包和 Wrapper JAR 均与官方 SHA-256 一致 |
| `:app:lintDebug` | 通过；首次并行运行产生的临时 Lint 模型错误经单进程强制重建消失；随后发现并修复 Android 14+ 特权 `MEDIA_CONTENT_CONTROL` 调用风险 |
| `:app:assembleDebug` | 通过；33 个任务，最终增量构建 6 秒 |
| 移动端契约 | `npm run mobile:verify` 通过，45 组检查 |
| APK | `mobile/android/app/build/outputs/apk/debug/app-debug.apk`，857,706 bytes，versionCode 3 / versionName 0.2.1 / minSdk 26 / targetSdk 35 |
| APK SHA-256 | `bc6c64d4a395240ba3ce73b9ff4348dcefd77499b64d2da656221ebcd63dcd8e` |
| APK 签名 | `apksigner verify` 通过；Debug RSA 2048 证书，APK Signature Scheme v2 |
| 真机 | `adb devices -l` 无连接设备，因此未伪造安装、自动发现、摇晃传感器与系统媒体按键的真机结论 |

当前构建会打印 SDK XML v4 / v3 兼容提示，这是最新 Command-line Tools 与较早 AGP 解析器之间的非阻断警告；APK、Lint 和契约校验均通过。Kotlin 还有若干 Android 平台弃用 API 警告，后续升级 Media3 / Activity API 时统一清理，不影响本次 Debug APK。

## 官方依据

- Android Gradle Plugin 8.7 兼容矩阵：<https://developer.android.com/build/releases/agp-8-7-0-release-notes>
- Android `sdkmanager`：<https://developer.android.com/tools/sdkmanager>
- Gradle Wrapper：<https://docs.gradle.org/current/userguide/gradle_wrapper.html>
- Gradle 发布校验值：<https://gradle.org/release-checksums/>
