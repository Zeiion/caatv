# Bilibili 临时播放地址换新与来源感知恢复实验

日期：2026-08-30

版本：static v81 / CAATV Desktop 0.1.11

目标：当 Bilibili 下发的短时签名播放地址失效时，不再反复请求同一个坏 URL；先用 NVA 内容上下文取得新地址，再从原进度恢复。对于只有临时 URL、没有刷新上下文的 DLNA / 抖音，向用户说明真实恢复路径。

## 1. 开源实现与协议依据

本轮复核了 [Macast Nirvana 插件](https://raw.githubusercontent.com/xfangfang/Macast-plugins/main/nirvana/nirvana.py)。其实现表明：

- `PlayUrl` 的 URL 查询参数 `nva_ext` 内含 `content`，可携带 `accessKey`、`cid`、`oid / aid / epId / roomId`、清晰度、进度和倍速。
- 刷新使用 `https://api.bilibili.com/x/tv/playurl`，按普通视频、番剧或直播选择 `object_id` 与 `playurl_type`。
- 播放 URL 是临时资源，应重新请求，而不是把相同 URL 当作永久地址无限重试。旧版 [Bilibili API 取流说明](https://github.com/yi-zhu/bilibili-API/blob/master/docs/video/videostream_url.md) 也记录了播放 URL 的时效性；具体有效期由服务端决定，CAATV 不硬编码两小时假设。

实现边界：原生 NVA 带有刷新所需内容标识与授权参数，因此可换新；普通 DLNA `SetAVTransportURI` 通常只有最终媒体 URL，CAATV 无法从抖音 CDN 地址可靠还原作品 ID、登录态或签名算法，因此只做诚实的重投引导。

## 2. 状态与刷新流程

```text
receiver / mpv error
  └─ waiting_retry（所有设备看到倒计时和“Bilibili 地址可更新”）
      └─ refreshing_source（异步请求 TV playurl；禁止重复重试 / 跳过）
          ├─ success → 更新当前 URL 与内存 prepared source
          │            └─ retrying → reload，同一 Cast ID + 当前 position
          │                           └─ playing / loaded → recovered
          └─ failure → 保留旧 URL → retrying
                       └─ 再失败时提示回手机 Bilibili 重新投屏
```

关键语义：

- 刷新期间当前内容、Cast ID、播放位置、上一条栈和待播队列均不变化；其他设备仍可显式切换到另一条内容，新会话会使旧刷新结果失效。
- 自动恢复和“立即重试”共用同一换新函数；UI 请求立即返回共享忙碌状态，10 秒刷新超时不阻塞控制接口。
- 新 URL 成功后才替换旧 URL；网络、HTTP、API 或解码失败均安全回退原 URL，再沿用既有两次重试 / 可解释跳过流程。
- `Play` / `PlayUrl` 首次启动读取 `seekTs` 和 `userDesireSpeed`；`SwitchSpeed` 映射到共享 `set_speed`。
- Bilibili 刷新参数采用允许列表，仅存在于未导出的内存字段。测试确认新增 refresh spec 不出现在 Cast JSON；网络错误被归一化为“超时 / 网络错误”，不会把带 `accessKey` 的请求 URL拼进日志。原始媒体 URL 仍按既有投屏协议提供给实际 receiver。

## 3. 三端交互取舍

- Remote、Desktop、Host 不新增页面或常驻按钮，继续复用当前播放内的恢复卡。
- 等待自动重试时显示“Bilibili 地址可更新，N 秒后换新并重试”；请求中显示“正在向 Bilibili 获取新的播放地址”。
- `refreshing_source` 和 `retrying` 都视为忙碌：隐藏重复恢复动作，主播放按钮为原生 disabled 并带 `aria-busy="true"`。
- DLNA 抖音 / Bilibili 临时地址失败时，在原因后补充“若仍失败，请回到手机 App 重新投屏”。
- 状态依靠文字和语义色共同表达；保持 `#0B0B0C` 黑底、`#32D583` 绿色主动作、错误红色边界、44px 以上操作目标。

设计复核使用 `ui-ux-pro-max` 的错误恢复、加载按钮、disabled 语义、live status、长文本换行与黑暗模式规则。浏览器实页确认长建议能够自然换行，刷新中不会出现可重复点击的主动作。

## 4. 自动化测试

可复现命令：

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node scripts/verify-mobile.mjs
go test -count=1 ./...
go test -count=1 ./internal/app -run 'TestNVAPlayURLExtractsRefreshContextAndPlaybackPreferences|TestBilibiliNVAPlaybackFailureRefreshesURLBeforeRetry|TestBilibiliNVARefreshNetworkErrorDoesNotLeakAccessKey|TestDLNATemporaryURLAddsReprojectAdvice' -v
cargo test --locked --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
git diff --check
```

新增覆盖：

1. 从 URL 编码的 `nva_ext.content` 提取番剧身份、清晰度、初始进度和倍速。
2. 403 后进入共享 `refreshing_source`，正确请求 `access_key / cid / object_id / playurl_type / qn / sign`。
3. 请求阻塞期间 `retry_failed` 返回 HTTP 400，三个恢复按钮均不可用，私有 refresh spec 不出现在 Cast JSON。
4. 换新成功后保持同一 ID，以错误上报时的 87 秒执行 `reload`；`playing` 后显示“播放地址已更新，播放已恢复”。
5. 网络错误不泄漏 access key；DLNA 抖音临时 URL 给出手机重投建议。

| 检查 | 结果 |
| --- | --- |
| Tailwind | 通过，1.664s；仅有现存 `caniuse-lite` 数据过期提醒。 |
| 前端契约 | 30 组通过，0.271s；Remote JS 129、Remote CSS 44、Desktop JS 96、Desktop CSS 30、Host JS 52；三份主 JS 语法通过。 |
| Go 全仓 | 通过，3.915s；`cmd/caatv-server` 0.320s、`internal/app` 2.496s、`internal/control` 0.276s、`internal/store` 0.275s。 |
| Rust | Desktop 0.1.11 的 1 项测试通过；编译 4.26s。 |
| race 尝试 | 未执行：当前 Go 环境 `CGO_ENABLED=0`，本机也没有 gcc / clang，`-race` 在启动前退出；功能与并发语义由阻塞 transport 和共享状态测试覆盖。 |
| go vet | 本轮新增代码未报问题；全仓仍命中 2026-05-31 已存在的 Windows monitor callback `unsafe.Pointer` 提示（`internal/control/windows.go:1313`），与本轮刷新链路无关，未在本次投屏改动中扩大范围。 |

失败与修复记录：

- 两次全量 `internal/app` 尝试在 Windows 上以 access violation 崩溃，堆栈落在 `applicationManagerExecutorStub.ForegroundWindow`。根因不是刷新逻辑，而是 App 创建后后台观察器已运行，测试再无锁替换两字宽接口值导致并发撕裂。改为 `newCastTestAppWithExecutor` 在 `New` 前注入执行器后，`internal/app` 和 `./...` 全量测试均通过。
- 初次手机实页访问 `/remote` 因无配对 token 只显示配对页；未把本机配对码写入自动化浏览器。改用完全相同 CSS / 恢复卡 DOM 的临时只读夹具检查手机尺寸，验收后删除夹具和 QA 数据。

## 5. 浏览器验收

| 页面 / 状态 | 结果 |
| --- | --- |
| Desktop 1280×800，真实 DLNA 403 | 原当前播放卡完整显示原因与“回到手机 App 重新投屏”；主播放键为 disabled；只保留“立即重试”；无横向溢出。 |
| 手机宽度 390×844，Bilibili refreshing | 黑绿恢复卡完整显示换新中和队列不变说明；无重复动作；中央播放键 disabled；上一集、±10 秒、下一集保持可达。 |
| 手机宽度 390×844，DLNA failed | 长建议自然换行；“立即重试”为 44px 以上绿色主动作；错误不只依赖红色。 |
| 无障碍 DOM | 恢复区为命名 region，主按钮读作“正在恢复播放”，disabled 状态真实存在，错误建议进入 live status 文本。 |

## 6. 构建、安装与正式运行

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv\desktop\tauri-shell
npm run tauri:build
& '.\src-tauri\target\release\bundle\nsis\CAATV Desktop_0.1.11_x64-setup.exe' /S
Start-Process 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Invoke-RestMethod http://127.0.0.1:4545/api/bootstrap
```

| 项目 | 结果 |
| --- | --- |
| Release / NSIS | release 编译 20.13s；完整构建 29.169s。 |
| 安装包 | 8,280,793 bytes；SHA-256 `E55DCE12F5A9B4EDA586166297BD2AD62594E12231E9964AFD903AF14531F8BA`。 |
| 静默覆盖安装 | exit 0，3.557s。 |
| 已安装桌面壳 | FileVersion / ProductVersion 0.1.11；23,376,896 bytes；PID 214080。 |
| 已安装 sidecar | 14,373,376 bytes；PID 206940；SHA-256 `2D2C2950C57A2A27A7D2C91BF08F19A06617E4FDD3A723BD2678533E3EBB4858`，与打包输入一致。 |
| 正式服务 | TCP 4545 / 46899；Bonjour、DLNA / DIAL SSDP、Bilibili NVA、FCast v3 与 mpv 均可用。 |
| 正式资源 | Remote、Desktop、Host 和 Service Worker 均加载 v81；三端 JS 均包含来源刷新状态。 |

## 7. 下一步候选

1. 真实手机 Bilibili 长时间播放回归：保留一次超过 URL 有效期的投屏，验证服务端实际换新和账号清晰度权限。
2. 对 FCast 发送端定义可选的稳定内容 ID / refresh callback 扩展；只有发送端明确支持时才启用，不在接收端猜签名。
3. Host 增加最近若干次刷新耗时与结果的本机诊断视图，继续避免记录媒体 URL、access key 和授权参数。
