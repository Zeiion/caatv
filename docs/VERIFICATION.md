# 验证记录

## 2026-10-01 界面升级

基于 `5e7a1b4`，保留现有技术栈。本轮执行：

- `npm test` 通过：Go vet / 测试、JS 语法、资源引用、49 组移动契约、17 组桌面契约、5 项触控生命周期。
- 系统 Chrome 浏览器通过 25 个场景，无 JavaScript 错误。新增浅色正文对比度、设置展开状态、空文件状态恢复、投屏表单与桌面壳视图检查。
- `npm run build:css` 通过，Tauri 设计令牌副本同步。Host / Cast 编译 CSS 由 208,929 字节降至约 69 KB。
- macOS Tauri release 构建通过，生成 `CAATV Desktop.app`。
- macOS 独立服务包构建与启动冒烟通过，验证内嵌共享样式、配对、持久化及限权浏览器访问。
- 包内设计文档、截图与许可证齐全；PowerShell 脚本语法、文档相对链接和 `git diff --check` 通过。
- 已查看手机首页、遥控、设置、文件、Host、Web 桌面、Cast 待机及原生壳浏览器截图。

使用 macOS arm64、Node.js 22.22.3 与系统 Chrome。桌面壳浏览器测试使用模拟 IPC，测试图片使用固定示例数据；不代表 Windows 系统控制或移动真机验收。此轮没有修改 Go 并发逻辑，未重复上轮竞态测试。未执行远端 CI、签名、tag 或公开发布。

截图：`artifacts/design-after`（本地回归产物）；README 的两张预览保存在 `docs/images`。

---

## 2026-09-18 开源整理验证

基于 `839b96f`；按要求等待至少 30 分钟后，从 `cdbe4da` 快进同步。任务与需求记录见根目录 todo-list 和 PRD。

## 已执行

| 项目 | 结果 |
| --- | --- |
| `npm ci`（公共 npm registry） | 通过，根项目审计 0 漏洞 |
| 桌面壳 `npm ci` | 通过，审计 0 漏洞 |
| `npm test` | 通过：Go vet / 行为、JS 语法、资源、49 组移动契约、17 组桌面契约、5 项触控生命周期 |
| `go test -race ./...` | 276 项通过 |
| 浏览器回归 | 通过：小屏、手机、横屏、桌面、草稿、错误反馈、触控、播放来源和工具页 |
| 浏览器助手单测 | 通过：报告与轮询凭据、选集、章节和精确定位 |
| Windows amd64 服务交叉编译 | 通过 |
| Windows `go vet ./...` 与控制包测试编译 | 通过；未运行 Windows 实机动作 |
| `npm run build` | macOS arm64 独立包生成成功 |
| 分发包检查 | 资源、文档、许可及相对文档链接通过；未包含运行时配置 |
| 构建服务冒烟 | 启动、内嵌页面、配对、持久化、外站拒绝和限权助手均通过，临时数据与进程已清理 |
| Tauri macOS release 构建 | 通过，生成 `.app` |
| Rust sidecar 行为测试 | 3 项通过：稳定路径更新、失败清理、内嵌服务实际启动 |
| PowerShell 打包脚本 | 语法解析通过 |
| `git diff --check` | 通过 |

## 环境与边界

本机使用 macOS arm64、Go 1.22.0、Node.js 22.22.3 和系统 Chrome。CI 使用 stable Go，并配置 Linux 核心检查及 macOS / Windows 桌面测试，但尚未推送触发托管 CI，不能声称远端流水线已通过。

未在此环境执行 Windows 硬件控制、Windows 安装器、Android / iOS 原生编译与手机实机验收。当前 Java 为 11，移动工程要求 JDK 17；原生与硬件边界在 README 和发布流程中明确保留。签名、创建 tag 和公开发布不属于本次已执行操作。

macOS 桌面壳可释放并运行服务，但系统控制执行器仍为 noop。测试和交叉编译不构成所有硬件、网站或第三方投屏 App 的兼容承诺。
