# Web 内下载 Android App（static v98 / Desktop 0.1.23）

## 目标

让手机用户不再需要从开发目录、ADB 或聊天附件获取 CAATV Mobile。Desktop sidecar 直接携带已验证的 Android 0.2.1 Debug APK，同局域网 Web 页与固定 URL 都可下载。

## 实现

- `scripts/stage-mobile-download.ps1` 把 `mobile/android/app/build/outputs/apk/debug/app-debug.apk` 复制为 `ui/static/downloads/CAATV-Mobile-0.2.1-debug.apk`，同时输出字节数和 SHA-256。
- `ui/embed.go` 显式内嵌 `static/downloads/*`，因此 Go 单文件 sidecar 和 Desktop 安装包会携带同一份 APK。
- `GET|HEAD /downloads/caatv-android.apk` 返回 APK MIME、固定附件文件名、完整长度和 `no-cache`；其它 method 返回 405 与 `Allow: GET, HEAD`。
- 未配对 Web 在连接表单下方显示次级下载按钮；已配对 Web 在“更多 → 连接与偏好”显示设置行。存在 `CAATVNative.openDevicePicker` 的 Android / iOS 原生壳隐藏这两个入口。
- static cache 升级至 v98，Desktop 升级至 0.1.23。

UI 取舍依据 `ui-ux-pro-max`：下载是次级动作，不与“连接到电脑”竞争；保留明确文字和装饰性 SVG，按钮高度不低于 48px，不新增顶级导航或独立营销页。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
.\scripts\stage-mobile-download.ps1
node --check ui/static/assets/remote-v2.js
node scripts/verify-mobile.mjs
go test -count=1 -p 1 ./...
go vet ./...

cd desktop\tauri-shell
$env:CAATV_FORCE_SIDECAR_REBUILD='1'
npm run tauri:build
```

安装版运行后：

```powershell
$base='http://127.0.0.1:4545'
Invoke-WebRequest -UseBasicParsing -Method Head -Uri "$base/downloads/caatv-android.apk"
Invoke-WebRequest -UseBasicParsing -Uri "$base/downloads/caatv-android.apk" -OutFile .tmp\installed-download-v98.apk
Get-FileHash .tmp\installed-download-v98.apk -Algorithm SHA256
```

## 结果

| 项目 | 结果 |
| --- | --- |
| APK 产物 | 857,706 bytes；SHA-256 `BC6C64D4A395240BA3CE73B9FF4348DCEFD77499B64D2DA656221EBCD63DCD8E` |
| 下载 handler 单测 | GET / HEAD / method guard 全部通过；APK 内容以 ZIP `PK` 字节开头且大于 100 KiB |
| 移动契约 | 47 组全部通过；包含 endpoint、embed、staging script、Web 可见性与 static v98；1.663s |
| Go | `go test -count=1 -p 1 ./...` 通过，8.249s；`go vet ./...` 通过，1.377s |
| 未配对竖屏 | 375×812；下载按钮约 297.6×48px；文档 375 / 375，无横向溢出 |
| 未配对横屏 | 812×375；下载按钮约 240.1×48px；文档有垂直滚动但无横向溢出 |
| 已配对设置页 | 375×812；下载行 330.4×58px，可访问名为“下载 CAATV Android App 0.2.1 测试版”，无横向溢出 |
| Desktop build | 0.1.23 release + NSIS 成功，57.308s；安装包 9,234,736 bytes |
| Installer SHA-256 | `678975CADE0A58184AEE86DFA6DBD6B1735EF45E03F66A2DE935E8C69AE386E6` |
| 安装版运行态 | `:4545/remote` 引用 v98；HEAD 200；`Content-Type: application/vnd.android.package-archive`；附件名正确；长度 857,706 |
| 安装版实际下载 | GET 后仍为 857,706 bytes，SHA-256 与嵌入产物完全一致 |
| 局域网入口 | 当前 WLAN `192.168.1.9`；`http://192.168.1.9:4545/remote` 与 `/downloads/caatv-android.apk` 均返回 200，Remote 为 v98，APK 长度 857,706 |

## 过程中的非产品失败

首次安装后轮询误用了项目不存在的 `/health` 路由，因此测试命令报“sidecar did not become ready”。进程和 `:4545` 监听其实都正常；改用实际的 `/remote` 与下载端点后完整验证通过，不是部署故障。

## 边界

- 当前发布的是 Debug 测试包，不是 Play Store / 正式发布签名；Android 会对浏览器侧载显示系统确认。
- Web 入口已在真实 Desktop 运行态验证；安装后的动作传感器、自动发现和后台停采样仍需一台实际 Android 8+ 手机完成终端验收。
