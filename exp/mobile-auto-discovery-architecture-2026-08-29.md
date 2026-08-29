# CAATV Mobile 自动发现架构（2026-08-29）

## 用户意图

用户不应先理解 IP、端口或 DLNA：打开手机 App 后看到同一 Wi-Fi 下的电脑，点一次、首次配对，后续自动回来。顶部接收器 chip 是切换电脑的稳定入口；用户主动进入选择器后，自动重连不能把他抢回上次设备。

## 方案

| 层 | Android | iOS / iPadOS | 共同约束 |
| --- | --- | --- | --- |
| 发现 | `NsdManager` DNS-SD + `MulticastLock` | `NetServiceBrowser` Bonjour | `_caatv._tcp.local` |
| 身份 | TXT `id` | TXT `id` | receiver ID 稳定，不以 IP 作为身份 |
| 入口 | 系统 WebView | `WKWebView` | 加载接收器 `/remote`，复用 V2 遥控业务 |
| 切换 | `CAATVNative.openDevicePicker()` | 同名 JavaScript bridge | 浏览器无 bridge 时保持原“更多”行为 |
| 恢复 | 先探测 `/api/bootstrap`，再等待 DNS-SD | 同左 | 只在冷启动自动恢复；用户主动选设备时禁用自动抢回 |
| 降级 | 手动 IP / URL | 手动 IP / URL | 访客网络、AP isolation、组播被禁时仍可用 |

桌面 TXT contract 为 `id`、`device`、`proto=caatv`、`path=/remote`、`api=/api/bootstrap`、`url`、`ver=2`。移动端应使用 DNS-SD 当前响应解析出的地址；TXT `url` 只用于展示或兼容，避免多网卡电脑把 VPN 地址带给 Wi-Fi 手机。

## 验证边界

当前 Windows 主机完成 Go mDNS 回归、Android/iOS 工程与权限 contract 静态校验、XML/JavaScript 解析和桌面安装版验证。Android APK 需要 JDK 17 + Android SDK 35；iOS 工程与签名只能在 macOS/Xcode 上生成和真机运行，因此真机网络权限与发现成功率保留为后续现场验收项。
