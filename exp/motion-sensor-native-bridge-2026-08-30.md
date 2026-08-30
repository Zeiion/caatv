# 动作传感器原生兼容桥实验（2026-08-30）

## 问题

手机端“摇晃找鼠标”原先只检查 `window.DeviceMotionEvent` 并监听 `devicemotion`。局域网 IP 通常使用 HTTP，而浏览器动作权限在部分实现中要求 HTTPS 安全上下文；接口缺失、权限拒绝和监听后始终没有数据都会被混成“这台手机不支持动作传感器”。

参考约束：

- [MDN DeviceMotionEvent.requestPermission](https://developer.mozilla.org/en-US/docs/Web/API/DeviceMotionEvent/requestPermission_static)：部分浏览器只在 HTTPS 安全上下文提供，并要求由按钮点击等瞬时用户激活发起。
- [Android SensorManager](https://developer.android.com/reference/android/hardware/SensorManager)：通过 `getDefaultSensor(TYPE_ACCELEROMETER)` 与 `registerListener` 读取三轴数据，并在不需要时注销 listener。
- [Apple CMMotionManager](https://developer.apple.com/documentation/coremotion/cmmotionmanager)：用单个 manager 检查硬件可用性、配置更新间隔、启动与停止加速度计更新。

## 实现

```text
Android SensorManager / iOS Core Motion
                 │  x/y/z，约 30 Hz，统一 m/s²
                 ▼
CAATVNative.setMotionSensorEnabled(true/false)
                 │  仅已连接电脑的同源主页面可启用
                 ▼
window.CAATVNativeMotion(sample)
                 │
                 ├─ 1.8 秒内无有效数据：关闭并解释 HTTP / 权限限制
                 └─ 有效数据：复用现有左右摇晃阈值与 pointer.locate 动作
```

Android 将加速度计声明为 `required=false`，无传感器设备仍能安装并使用全部基础遥控。App 暂停、切换接收器、返回发现页或用户关闭开关时停止采样。外部主 frame 导航交给系统浏览器，避免不受信任页面接触 JavaScript bridge。

iOS 只接受主 frame 且 security origin 与当前 receiver URL 相同的消息。Core Motion 的 g 值乘以 9.80665，与 Android / Web `accelerationIncludingGravity` 的 m/s² 语义对齐。

## 验证结果

| 项目 | 结果 |
| --- | --- |
| `node scripts/verify-mobile.mjs` | 45 组通过，1.617s |
| `node --check ui/static/assets/remote-v2.js` | 通过 |
| `go test -count=1 -p 1 ./...` | 全部通过，7.201s |
| Android `clean assembleDebug --offline` | 通过，最终 clean build 34 task，3.107s |
| APK | Mobile 0.2.1，857,706 bytes，SHA-256 `BC6C64D4A395240BA3CE73B9FF4348DCEFD77499B64D2DA656221EBCD63DCD8E` |
| 连接设备 | `adb devices -l` 为空，真机传感器波形未在本机伪造 |

## 真机验收

1. 安装 `mobile/android/app/build/outputs/apk/debug/app-debug.apk`，连接同一 Wi-Fi 下的 CAATV Desktop。
2. 打开“更多 → 摇晃找鼠标”，确认显示“已开启”，左右摇手机三次，电脑光标应来回摆动。
3. 关闭开关后继续摇动，电脑不应再响应；切后台 5 秒再返回，功能应按页面状态恢复且后台不采样。
4. 用手机浏览器通过 `http://电脑IP:4545/remote` 重试：浏览器不开放事件时应提示局域网 HTTP / HTTPS 限制，而不是声称手机硬件不存在。
5. iOS 在 macOS 运行 `xcodegen generate` 后选择真机验证相同步骤，并检查用途说明与停止采样行为。

## 运行包复查

第一次反馈“仍不行”后，对 4545 端口做了运行态而非源码检查：旧 Desktop 返回 static v95，脚本不包含 `setMotionSensorEnabled`。重新构建并安装 Desktop 0.1.22 后，同一端点返回 static v97，传感器 bridge 与 HTTP 诊断字符串都已存在。手机端重新加载页面后才会真正消费 Mobile 0.2.1 提供的三轴数据。
