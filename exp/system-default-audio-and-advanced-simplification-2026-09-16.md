# 系统默认扬声器与高级工具简化（2026-09-16）

## 实现与行为

- Windows Core Audio `IPolicyConfig.SetDefaultEndpoint` 对控制台、多媒体、通信三个渲染角色写入同一活动输出端点。它改变系统默认输出；此前的 `audio_route` 仍单独覆盖某个应用，未固定的应用跟随系统默认。
- Remote“更多”和 Desktop“设置”显示当前系统默认扬声器。Host 也提供相同选择器，按应用路由收进折叠区。
- Remote 低频的启动器、TV 模式和宏改由高级工具访问；定时/立即关机、应用管理、按应用声音单独设置均折叠。Host 默认只展示连接、电源、系统媒体、电脑声音和显示；高级工具按扩展控制、文件与网络、诊断记录切换，每次显示一组；文件批量操作单独折叠。
- 音频快照缓存增加修订号，旧枚举在切换后完成时不能覆盖新设备；全局动作返回前主动刷新一次快照。任何角色写入失败时，C# helper 尝试恢复三个角色原值。

## 可复现命令

```powershell
npm run build:css
node scripts/verify-mobile.mjs
node scripts/verify-desktop-shell.mjs
$env:GOCACHE=(Join-Path (Resolve-Path .) '.tmp\go-build-audio')
go test -p 1 ./internal/app ./internal/control
$env:CAATV_AUDIO_DEFAULT_ROUTE_INTEGRATION='1'
go test -p 1 ./internal/control -run TestSetDefaultAudioDeviceLiveAndRestore -count=1 -v
Remove-Item Env:CAATV_AUDIO_DEFAULT_ROUTE_INTEGRATION
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\exp\test_system_default_audio.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\exp\test_system_default_audio_http.ps1 -BaseUrl http://127.0.0.1:4551
```

HTTP 脚本需要先运行本次构建的本地 sidecar，监听 `127.0.0.1:4551`。两个脚本和 Go 集成测试都会在结束时恢复原来的默认输出。PowerShell 脚本会分别恢复原来的控制台、多媒体和通信角色；Go / HTTP 测试在三个角色原本不同的机器上跳过。

## 本机实验

| 项目 | 结果 | 时间 / 指标 |
| --- | --- | --- |
| 直接调用最终 C# helper | JBL Go 3 → UGREEN CM379 USB Audio → 恢复；三个角色在目标端点均为默认 | 598 ms 切换与确认（不含恢复） |
| Go 真实设备集成 | 同样切换并恢复，三个角色断言通过 | 1.75 s 测试总耗时 |
| Remote / Desktop / Host 契约 | 50 组全部通过；三个 JS 文件语法通过 | 2026-09-16 |
| 原生桌面契约 | 17/17 通过 | 2026-09-16 |
| 临时 sidecar 实页 | `/host`、`/desktop`、配对后的 `/remote` 均正常渲染；两只输出设备可见；高级工具分类与折叠行为已在浏览器验证 | `127.0.0.1:4551`，HTTP 200 |
| 第一次 HTTP 动作回归 | 切换动作返回成功，但紧接的 Host 快照仍可能显示旧设备；测试在 `finally` 恢复了 JBL | 已定位为 8 秒快照缓存中的旧枚举竞态 |
| 修复后的最终二进制 HTTP 回归 | JBL Go 3 → UGREEN CM379 USB Audio → 恢复；动作返回后的首个 Host 快照立刻确认三种角色 | 1,372 ms 切换与确认（不含恢复） |
| 安装版 0.1.32 HTTP 回归 | 同样切换并恢复；三个默认角色立刻一致，原始 JBL Go 3 继续为默认 | 1,272 ms 切换与确认（不含恢复） |
| NSIS 安装包 | 构建成功并静默覆盖安装，安装文件产品版本 0.1.32 | 9,253,890 bytes；SHA-256 `C492275D5BC9F83D69D38D1F10CFEC74766B6AFCE2C30155E4510EF6B1388E1E`；安装 3.45 s |
| 安装态接口 | `/remote`、`/desktop`、`/host` 均为 200，引用 static v109；4545 / 46899 保持监听 | 2 个可用输出设备，原默认扬声器恢复为 JBL Go 3 |
| 安装态资源一致性 | 已安装 sidecar 与构建产物 SHA-256 完全一致；Remote 全局选择器和电源折叠、Desktop 全局选择器、Host 高级分类 JS/CSS 均在正式 4545 资源中 | sidecar SHA-256 `90FB1C90A34127BA0341017776D3A9378C73F37DEE49B3AF87FF7946DA3EB83F` |
| Rust 桌面壳测试 | 2/2 通过 | 10.74 s 增量编译 |

Go 全量测试在这台机器上反复停在测试链接或编译子进程、无新增输出；缓存竞态修复前的定向测试与真实设备测试已分别完成。修复后新增的并发回归已写入 `internal/app/audio_routing_test.go`，但本机测试可执行文件的链接没有完成，不能声称它已运行通过。生产版 `go build` 使用系统 Go 缓存成功，修复后的接口又经最终二进制及安装版实机 HTTP 验证。
