# Cast 关闭后的鼠标状态恢复 · Desktop 0.1.33 / static v111

日期：2026-09-17。

## 缺口与修复

关闭 Cast 本身没有禁用鼠标的逻辑。排查发现触控板在 lostpointercapture、切换页面、失焦、进入后台和连接断开时缺少完整取消逻辑；长按计时器、双击等待、指针集合和远端鼠标按下状态可能残留。旧 pointercancel 还复用了正常抬手分支，可能意外触发点击。Android 控制连接日志中确实出现过页面离开和连接强制关闭，但仅凭日志不能证明用户现场事件的唯一触发路径。

- cancelTouchpads 统一取消计时器/延迟点击、清空指针并释放已经按下的鼠标键；lostpointercapture、pointercancel、页面/模式切换、失焦、后台、pagehide、WebSocket 关闭均覆盖。
- 双指加入长按拖动时先抬起左键，再进入滚动，避免拖动和滚动混在一起。
- 服务端记录每条 WebSocket 成功按下的按键；断线时只释放该连接尚未抬起的键，不对每次断线无条件发送鼠标释放。
- localStorage 没有 token、但 HttpOnly/普通配对 cookie 仍有效的页面允许使用已有 Cookie 身份连接 WebSocket；仍由服务端验证配对权限。
- 上一轮界面优化一并纳入安装版，static 缓存统一到 v111。

## 可复现验证

```powershell
node scripts/test-touchpad-lifecycle.mjs
node scripts/verify-mobile.mjs
node scripts/test-ui-review.mjs
node scripts/verify-desktop-shell.mjs
$env:CGO_ENABLED='0'
$env:GOTOOLCHAIN='local'
go build -x -ldflags='-linkmode=internal' -o .tmp/cast-pointer-regression.test.exe ./exp/cast-pointer-regression
.tmp/cast-pointer-regression.test.exe
# 已安装并存在配对设备时：只发送零位移移动和心跳，不点击/拖动
node exp/cast-pointer-regression/installed-smoke.cjs
# 完整单元测试，本机编译阶段挂起，不计通过
go test -timeout 45s ./internal/app -run 'TestCastStopKeepsPointer|TestWSHeartbeatResponse|TestTwoPairedDevices' -count=1
# 构建正式安装包
cd desktop/tauri-shell
npm run tauri:build
```

`main.go` 使用真实 App、HTTP router、配对 Cookie 和 WebSocket，输入执行器用 Noop/记录器隔离，不移动用户鼠标。通过 HTTP 启动有效网页 Cast，再停止并检查移动、心跳和拖动断线释放。输出名称必须以 `.test.exe` 结尾，复用项目已有的测试环境 mpv 禁用逻辑。隔离状态由系统临时目录的 `caatv-pointer-regression-*` 保存，不使用正式用户状态。

## 结果

| 验证 | 结果 |
| --- | --- |
| 触控板生命周期 | 5/5，通过：丢失捕获、取消拖动后再移动、页面切换、双指加入、取消延迟点击 |
| 活跃 Cast → HTTP stop → 移动/心跳 → 按下并断线 | 通过，76 ms；鼠标移动未被停止操作阻断，断线收到 up:left |
| 手机/前端契约 | 50 组通过 |
| 界面浏览器回归 | 16 组通过，包含前一轮界面与输入保留 |
| 原生桌面契约 | 17/17 通过 |
| Go 测试包编译 | 两次尝试均挂起（第二次关闭 vet、降低并发仍无进展）；停止本轮进程，不计测试通过。新增测试保留于 internal/app/pointer_lifecycle_test.go；独立集成程序构建运行通过 |
| 生产 sidecar 构建 | CGO_ENABLED=0、GOTOOLCHAIN=local、internal linker，成功；无需更改系统安全设置 |
| Rust release / NSIS | 成功；Rust 增量 release 35.49 s |
| 静默覆盖安装 | ExitCode 0，3.67 s；已安装产品版本 0.1.33 |
| 正式服务 | /remote HTTP 200、static v111、cancelTouchpads 与 Cookie WebSocket 逻辑均来自正式 4545 |
| 安装态真实输入接口 | Cookie-only WebSocket → 零位移鼠标命令 → pong，通过；未改变用户鼠标位置 |
| 安装资源一致性 | 已安装 sidecar 与构建文件 SHA-256 相同 |

安装包：`desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.33_x64-setup.exe`，9,257,844 bytes，SHA-256 `0257806B2204EF1BBCE6D7FD388438FD98C8F61C0AFF80970AE42B3F3DCA0643`。

已安装 sidecar SHA-256：`BB0780FF4B4BBFB9EBA98F4778001BEDFFFC9417C01832DE8D3CBA1AC3695F41`。

安装后重启正式 CAATV，配对/配置继续使用原数据目录；旧 4562 预览服务已停止，避免继续暴露过期预览接收器。未对用户的实体鼠标做点击或拖动实验；现场手机上的复现路径仍需用户重试确认。首个安装态 smoke 脚本依赖缺失 ws 包，已换成现有 Playwright/浏览器原生 WebSocket 后通过。
