# 开源质量工具审查 · 2026-10-05

检查环境：Windows amd64，Node.js 24.19.0，Go 1.22.3。系统 PATH 的 Node.js 为 20.13.1，低于项目要求；本次 Node 验证使用 Codex 提供的 24.19.0 运行时。记录时间采用 Asia/Shanghai。

## 已修复

| 问题 | 修改与验证依据 |
| --- | --- |
| 本地 `.tmp/` 未被忽略，含旧运行状态和构建日志 | 加入 `.gitignore`，同时忽略环境变量文件与常见签名私钥；不修改或删除已有本地文件 |
| 文档图片或链接失效没有自动检查 | 新增零依赖 `scripts/check-docs.mjs`，检查 Markdown/HTML 本地目标、便携路径与仓库边界；加入 `npm test` |
| 静态资源检查未覆盖 PWA 安装图标 | 检查 Manifest 图标存在性、PNG 文件头及其实际宽高与 `sizes` 一致 |
| 维护脚本没有纳入语法检查 | 递归检查页面、根 scripts、Tauri scripts，并检查 Tailwind 配置 |
| 品牌契约仍要求 SVG 和 v115 | 更新为带宽高的 PNG 品牌图、v116 页面与 Service Worker 契约；17 组桌面及 49 组移动契约通过 |
| 自动安装依赖可能改写锁文件 | PowerShell/Bash 的根项目和桌面依赖安装统一使用 `npm ci` |
| 自定义打包目录会被直接递归清空 | 拒绝仓库或上级目录、无关文件、含运行数据的旧包；PowerShell 同时拒绝目录路径中的符号链接/目录联接；新增临时仓库行为测试 |
| 新 README 所链接的治理与任务文档未进入独立包 | 两个平台的打包清单增加 CODE_OF_CONDUCT、TODO 和 result |
| CI 仅 Linux 执行核心检查，缺乏超时和并发控制 | macOS/Windows 也执行 `npm test`；任务超时、同分支过期运行取消、手动触发、14 天浏览器产物保留；Rust 使用 `--locked` |
| npm 根项目缺少许可及源码位置元数据 | 添加 MIT、仓库地址与简述，同步锁文件根许可字段 |

Service Worker 行为检查由主任务实现，已经并入 `npm test`。文档截图命令 `npm run docs:screenshots` 已加入 package scripts，截图和品牌导出无需成为 Python 测试前置依赖。

## 定向检查结果

| 命令 | 结果 |
| --- | --- |
| `node scripts/test-tooling.mjs` | 2026-10-05 01:49 +08:00，9 项通过，2.763 秒；含有效链接、代码示例、缺失 Markdown/HTML/引用目标、不可移植/越界路径，以及保护源目录、无关文件和已有配对数据 |
| `node scripts/check-docs.mjs` | 68 个本地目标、88 份 Markdown 通过（其他代理继续补充文档后数量可增加） |
| `node scripts/check-assets.mjs` | 14 个资源、4 页、2 个 Manifest PNG 图标通过 |
| `node scripts/verify-mobile.mjs` | 49 组通过 |
| `node scripts/verify-desktop-shell.mjs` | 17/17 通过 |
| PowerShell Parser、`bash -n scripts/caatv.sh` | 通过；Bash 检查使用本机 Git Bash，仅语法验证，未冒充 macOS/Linux 完整打包运行 |
| `git diff --check`（本子任务改动） | 通过；Git 提示本机换行符转换，无 whitespace 错误 |
| `npm audit --json` | 5 high，均来自同一未修复的 braces 开发依赖告警链；保留非零退出状态作为真实问题 |
| `npm audit --omit=dev --json` | 0 已知 npm 生产依赖告警 |
| `npm audit --prefix desktop/tauri-shell --json` | 0 已知 npm 告警；此命令不检查 Rust 依赖 |

工具行为测试原始结果：`tooling-checks.log`。npm 审计完整输出：`npm-audit-root.json`、`npm-audit-production.json`、`npm-audit-desktop.json`。全量 Go、浏览器与构建结果由主任务写入根目录 result.md。没有执行远端 GitHub CI、签名或发布。

## 尚未消除的上游告警

`braces@3.0.3` 深层嵌套 pattern 可耗尽递归调用栈，公告影响 `<=3.0.3`，截至本次查询没有已发布修复版本。npm 将影响沿 `chokidar` / `micromatch` / `fast-glob` 传播到 Tailwind 3，因而报告五个依赖节点。依据：[GitHub Reviewed GHSA-vfj7-8cjw-p6xm](https://github.com/advisories/GHSA-vfj7-8cjw-p6xm)。同时用 `npm view braces version versions --json` 确认最新版本仍为 3.0.3。

本项目通过 Tailwind 构建或监听仓库源码；`tailwind.config.js` 的 content glob 为项目维护者写入的固定路径。服务运行不执行 Node/Tailwind，也不把 HTTP 用户输入传给此依赖。因此当前暴露面是开发和构建工具链，不能把 `npm audit --omit=dev` 的零告警解释为整个依赖树已经没有问题。

`npm audit` 建议强制迁移到 Tailwind 4.3.3；这会改变现有 CSS 构建与兼容性，应在完成样式迁移和完整视觉回归后实施，不能以强制升级或隐藏审计输出取代验证。本轮保留可复现的构建、告警原文和适用边界；后续继续检查上游修复版本或单独完成 Tailwind 4 迁移。

## 独立包正向验收（01:52–01:57 +08:00）

两平台复制清单与已有产物白名单均补入 `design-system/`，修复文档链接在独立包内缺失目标的问题。开始前验证 `dist/caatv-quality-2026-10-05` 不存在，所有构建只针对这个本轮创建的目录；未清理原有 `dist/caatv-windows-amd64` 或任何用户数据。

首次运行保留 Node.js 24.19.0 PATH 与 `GOMAXPROCS=4`，Go 1.22.3 编译器在 `caatv/internal/app` 的 `-c=4` 路径停滞，线程均等待且 CPU 无增长。214.424 秒后仅终止本次构建所属的编译器；原失败输出保留。增加 `GOFLAGS=-gcflags=caatv/internal/app=-c=1` 后成功，未修改产品源码或更换工具链。该现象在本机观察到，不能据此推断所有 Windows/Go 版本均有同一问题。

```powershell
$env:GOMAXPROCS = '4'
$env:GOFLAGS = '-gcflags=caatv/internal/app=-c=1'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/caatv.ps1 build -DistDir dist/caatv-quality-2026-10-05
node exp/open-source-quality-2026-10-05/verify-package.mjs dist/caatv-quality-2026-10-05
node scripts/smoke-server.mjs dist/caatv-quality-2026-10-05/caatv.exe
```

| 检查 | 结果与耗时 |
| --- | --- |
| 串行包编译重试 | 成功，5.920 秒（Go 编译 2.6 秒） |
| 同一新产物目录再次构建 | 成功，4.168 秒；安全白名单允许正常重建，含 design-system |
| 分发目录内容 | README 37 个本地链接全部存在；design-system 的 2 个文件与源文件 SHA-256 一致；治理文档存在，无 `.caatv`、`.tmp`、`.git`、`node_modules` 或 `artifacts` |
| ZIP 内容 | 46 项，14 个关键二进制/文档/图片/设计文件均存在 |
| 实际二进制冒烟 | 成功，2.154 秒；启动、内嵌资源、配对、状态落盘、跨站拒绝与限权助手；使用临时数据并清理服务进程 |

完整日志：`package-build.log`。内容复核脚本：`verify-package.mjs`。最终 ZIP 为 `dist/caatv-quality-2026-10-05.zip`，SHA-256：`052B8786E0ED42C28D7D2A53B50311226E954D22AFCA1FC79DDCB92E46E329F0`。独立包不是签名安装器，本轮未执行公开发布。
