# 后端代码审查与回归记录

审查日期：2026-10-05（Asia/Shanghai）。环境：Windows amd64、Go 1.22.3、`CGO_ENABLED=0`。

## 审查范围与边界

检查了 `cmd/caatv-server` 的进程生命周期、`internal/app` 的路由和浏览器来源验证、配对与访问控制、文件上传/下载、FCast 和 DLNA 图标，以及 `internal/store` 的持久化提交方式。以下记录只对应本轮确认和修复的问题，不代表完整安全审计、Windows 硬件验证或所有协议发送端的兼容性认证。

保留现有 `app → control/store` 边界和按功能拆分的处理器。本轮没有为了文件行数而拆分架构，新增的注释解释权限和并发约束，并用回归测试覆盖实际行为。

## 已修复

| 问题 | 影响与修改 | 相关文件 |
| --- | --- | --- |
| FCast 内联内容直接使用发送端的 MIME 类型 | 内联 HTML/SVG 文档可能在控制台的同一来源被打开。只接受音视频、HLS、DASH 和二进制媒体类型，拒绝主动文档类型；响应同时使用 `sandbox; default-src 'none'` 和 `nosniff`，防御性处理已有未知类型时强制附件下载。外部 URL 播放路径保持原协议语义。 | `internal/app/fcast.go`、`internal/app/fcast_security_test.go` |
| FCast 版本协商和状态广播共享 `version`，未同步读写 | 版本变化可能与报文过滤、字段编码同时发生。将版本更新与编码/发送纳入同一 `writeMu`，注释明确锁的责任；新增同时协商和广播的回归测试，供支持 race 的 CI 执行。 | `internal/app/fcast.go`、`internal/app/fcast_security_test.go` |
| Windows 上传失败时先删除仍打开的文件 | 原代码拒绝空文件后留下孤儿 `.data`；单个上传与批量中途失败均已在本机复现。现在所有错误路径先关闭再删除，成功路径检查 `Close` 错误，数据关闭成功后才发布元数据。 | `internal/app/files.go`、`internal/app/file_upload_cleanup_test.go` |
| DLNA 图标仍包含旧 base64 图片和单独的 Go 像素绘图 | DLNA 设备列表与 Web/原生品牌资产不一致。统一读取 `assets/icon-48.png`、`assets/icon-120.png`；资源缺失返回明确错误。测试同时检查真实 PNG 尺寸、响应字节、Content-Length、GET 和 HEAD。 | `internal/app/dlna.go`、`internal/app/dlna_icon_test.go` |

## 可复现命令

在仓库根目录的 PowerShell 中执行；环境变量只影响当前进程及其子进程：

```powershell
$env:GOMAXPROCS = '4'
$env:GOFLAGS = '-ldflags=-linkmode=internal'
go test ./internal/app -run 'Test(FCast|DLNAIcon|FileUploadFailure|FileUploadList|FileBatchUpload)' -count=1 -v -timeout 90s
```

在具备 C 编译器且启用 CGO 的环境中，补充执行：

```sh
go test -race ./internal/app -run '^TestFCastConcurrentVersionNegotiationAndBroadcast$' -count=1
```

| 检查 | 结果 | 时间/指标 |
| --- | --- | --- |
| 修复前上传回滚回归 | 如预期失败 | 两个子场景各残留 1 个 `.data`；包测试 0.332s，命令墙钟约 2.95s |
| 修复后定向后端回归 | 通过 | 11 个顶层测试、13 个子测试；包测试 0.474s、命令墙钟 2.666s |
| `git diff --check -- internal/app` | 通过 | 无空白错误；Git 仅提示工作区的 LF/CRLF 转换 |
| 定向 race | 未执行 | Go 返回 `-race requires cgo`；本机 `CGO_ENABLED=0`，PATH 未发现 gcc/clang |
| 最初两次默认 Go 检查 | 中止，不计通过 | 停留于编译/vet 阶段，终止本轮进程后按项目既有 Windows 工具链参数重试成功 |

回滚测试本身位于 `internal/app/file_upload_cleanup_test.go`。修复前失败只用于验证缺陷，不将其混入修复后的通过统计。完整仓库检查、截图与品牌资产生成由本轮总体验证单独记录。

## 后续验证边界

- 并发测试在本机正常通过，但没有运行 race 插桩；应由已配置 race 的 CI 补充验证。
- HLS/DASH 的 HTTP 类型、正文和响应隔离已经验证；未宣称本轮对真实 FCast 手机发送端做过全格式播放验收。
- 上传回滚修复覆盖错误返回后的资源释放；没有将文件传输声明为可抵抗断电的事务系统。
- 当前可信局域网和配对模型仍沿用 `SECURITY.md` 的部署边界。本轮没有增加公网或多租户使用承诺。
