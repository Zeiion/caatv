# 品牌与开源质量审计 · 2026-10-05

本轮针对 CAATV 仓库进行工程与产品维护；不是 NSDiff 模型实验，不产生或混用论文指标。时间使用 Asia/Shanghai。保留开始时已有的 TODO/result 修改与无关工作文件。

## 问题与落实

| 类别 | 发现 | 修复与证据 |
| --- | --- | --- |
| 品牌 | Web/桌面 SVG 与 DLNA 像素画分散，移动端缺启动图标 | 生成猫咪陶瓷材质原图；统一 17 个 Web/PWA/DLNA/Tauri/Android/iOS 导出；原图、提示词和哈希保留在 `docs/brand/` |
| 产品说明 | 截图没有独立复现命令，原生主题/手表模式/配对说明过期 | 更新 README 与文档导航；共享 fixture 渲染 5 张当前真实界面；[文档审查](docs-review.md) |
| 开源协作 | 缺治理文件、提问字段和自动链接验证 | 新行为准则、Issue/PR 模板、贡献与发布规范、文档/资源检查；[工具审查](tooling-review.md) |
| 后端安全 | FCast 发送端可提供同源 HTML/SVG 内容 | 媒体 MIME 白名单、CSP sandbox 与 nosniff；[后端审查](backend-review.md) |
| 后端并发 | FCast 协商版本读写未同步 | 编码与发送统一会话锁，增加并发回归 |
| 文件可靠性 | Windows 上传失败删除仍打开的文件，留下孤儿数据 | 先关闭再回滚，成功后才发布元数据；单文件与批量失败先复现再修复 |
| 离线可靠性 | 缓存任意同源资源/错误响应、误清其他缓存，存储失败破坏联网响应 | 仅缓存公开应用外壳，导航使用固定键，清理自身缓存，缓存存取失败时继续联网；7 类策略测试 |
| 构建安全 | 自定义输出目录直接递归删除 | 拒绝源目录/上级/无关文件/运行数据；PowerShell 拒绝链接与目录联接；9 项工具行为测试 |
| 浏览器工具 | 路径判断只兼容 POSIX，异常退出清理不完整 | 抽取共享 fixture，按相对路径校验边界，嵌套 finally 释放资源 |
| 界面 | 手机触控板说明被固定底部导航遮挡 | 预留可用高度，360×640/375×812/390×844 检查；共享字体补充本地中文无衬线回退 |

## 验证汇总

环境：Windows amd64，Go 1.22.3，Node.js 24.19.0，Chrome 154.0.8037.93，Python 3.11.7，JDK 17.0.20.1。系统 PATH 原 Node 20.13.1 不满足仓库要求，本轮显式使用可用的 Node 24。Go 使用 `GOMAXPROCS=4` 和 `GOFLAGS=-ldflags=-linkmode=internal`。

| 检查 | 结果 | 时间 / 产物 |
| --- | --- | --- |
| 全量核心检查 | PASS | 最终 24.275 s，`core-checks-final.log`；Go vet/test、JS 语法、49 组移动、17 组桌面、5 项触控生命周期、SW/工具/文档/资源 |
| 浏览器回归 | PASS | 27 项（26 个场景 + 无 JS 错误），40.145 s；`ui-results.json`、`ui-checks.log` |
| 后端定向回归 | PASS | 11 个顶层测试，2.666 s；见后端审查 |
| 品牌导出 | PASS | 17 个文件 SHA256 与 `docs/brand/exports.json` 一致；无需生成 API 即可再次导出 |
| 文档截图 | PASS | 5 张、无溢出/缺失图片/页面错误；精确耗时和浏览器信息见 `docs/images/screenshots.json` |
| Windows sidecar | PASS | 1.875 s，`sidecar-build.log` |
| Rust 桌面 release 测试 | PASS | 4 项；编译 3.80 s，墙钟 4.678 s；`desktop-build.log` |
| Windows NSIS 安装包构建 | PASS | 29.453 s；`desktop-package.log`，没有据此声称安装或实机验收通过 |
| Go 服务构建 + 冒烟 | PASS | 墙钟 3.747 s；启动、嵌入页面、配对、持久化、跨站拒绝和限权助手 |
| 独立服务包 | PASS after retry | 首次并行编译停滞214.424s；app单线程编译后5.920s、重复构建4.168s、成品冒烟2.154s；`package-build.log` 与 `verify-package.mjs` |
| Android assembleDebug | BLOCKED | SDK 元数据被其他进程占用，6.74 s，未进入应用编译；`android-build.log` |
| iOS 原生资源 | STATIC PASS | YAML/Assets JSON、1024 RGB 图片与引用通过；Windows 无 Xcode，未执行原生构建 |
| npm 依赖审计 | OPEN | 开发依赖 5 high；生产 omit-dev 与桌面 npm 为 0。原始 3 份 JSON 和上游依据见工具审查 |
| Go race | NOT RUN | 本机 CGO 关闭且没有所需 C 编译器；CI 已配置，不把普通测试替代 race 结果 |

## 可复现入口

在满足 README 工具链要求的仓库根目录执行：

```powershell
npm ci
$env:GOMAXPROCS = '4'
$env:GOFLAGS = '-ldflags=-linkmode=internal'
npm test
npm run test:ui
npm run docs:screenshots
python scripts/export-brand-icons.py
go build -o artifacts/caatv-quality.exe ./cmd/caatv-server
node scripts/smoke-server.mjs artifacts/caatv-quality.exe
Push-Location desktop/tauri-shell
npm ci
npm run prepare:sidecar
cargo test --locked --release --manifest-path src-tauri/Cargo.toml
npm run tauri:build
Pop-Location
```

图像来源与脚本映射：`docs/brand/icon-master.png` + `scripts/export-brand-icons.py` → 平台图标；`scripts/lib/ui-fixture.mjs` + 当前 `ui/static` + `scripts/capture-doc-screenshots.mjs` → `docs/images/*.png`。截图保留真实界面文字，图标原图没有文字；本轮无科研曲线或网格图需要输出双版本。生成模型的请求名称与可核验元数据边界见 `docs/brand/README.md`。

## 失败处理与剩余边界

首次截图因本地未安装锁定的 Playwright 依赖失败；`npm ci` 后恢复。Host 有无 src 的按需屏幕预览占位，截图检查调整为核验有来源的图片，不将未请求的预览当作断图。截图进一步暴露触控板遮挡，修复页面后重新生成并复核，未通过裁剪掩盖。

独立包 `dist/caatv-quality-2026-10-05.zip` 的SHA256为 `052b8786e0ed42c28d7d2a53b50311226e954d22afca1fc79ddcb92e46e329f0`；仅在本轮新建目录验证首次和重复构建。Go1.22.3并行编译停滞时，只结束本轮构建进程并设置 `GOFLAGS=-gcflags=caatv/internal/app=-c=1` 重试。37个README相对链接、2个设计文档哈希、ZIP46项/14个关键文件均验证通过。Windows NSIS SHA256为 `1980710c96f15db56fa033ba4e5e02e0bdeb643eafb9efeabfb589ae99ddd682`。

没有下载/替换 Android SDK、终止占用它的其他程序，也未进行远端 CI、签名、发布、安装器升级、FCast 全格式手机播放或真实硬件控制验收。`braces` 告警没有可用补丁；没有强制执行会改变样式体系的 Tailwind 4 迁移。上述未完成事项写入根 TODO.md，不能把本轮通过项解释为无漏洞或全平台认证。
