# CAATV 开源文档与社区规范审查

日期：2026-10-05（Asia/Shanghai）。本次审查针对仓库中的实际实现与文档，未执行远端发布、托管平台设置变更或新增维护时限承诺。

## 发现与修复

| 问题 | 依据 | 修复 |
| --- | --- | --- |
| README 图片缺少统一可重复生成入口 | 旧图片仅有静态 PNG 与文字说明 | 改为当前页面渲染，使用共享固定数据、截图脚本及尺寸/校验元数据 |
| README 未集中说明开发状态与证据入口 | 独立包、Windows 控制、移动工程验证范围不同 | 增加项目状态、平台边界、当前 TODO/result 导航和截图来源 |
| 社区协作缺少行为准则与问题模板 | `.github/` 原先只有 CI | 新增行为准则、缺陷与功能 issue 表单、PR 模板 |
| `Local` 易被误解为完全不开放网络 | 启动脚本仅修改 HTTP 监听地址 | 在 README、贡献和使用文档说明独立监听器；给出完整回环 HTTP 开发命令 |
| 安全文档未覆盖传输和撤销边界 | HTTP 默认无 TLS；关闭免码不删除令牌 | 明确明文传输、解绑方式及 IP 分类信任条件 |
| 媒体流免配对例外未说明 | `requireFileMediaAccess` 允许局域网请求 | 说明 `/api/files/media` 与文件管理权限不同，关闭免码不使媒体私密 |
| 移动文档仍要求深色网页、强制输码和手表模式 | 当前 Web 暖白，默认可信 LAN，专用手表模式已移除 | 同步 `mobile/README.md` 与两份移动设计文档 |
| iOS “跟随系统外观”与实现不一致 | `CAATVMobileApp.swift` 使用 `.preferredColorScheme(.dark)` | 明确当前原生深色与共享网页的边界，未改造原生主题 |
| Android 构建示例含作者本机路径 | `mobile/README.md` 中绝对 Windows 路径 | 改为从仓库根目录进入 `mobile/android` |
| 设计规范禁止提交全部截图，与 README 冲突 | `DESIGN.md` 仅允许 artifacts | 区分临时回归产物与提交到 docs/images 的正式截图 |
| 架构只有线性文字和模块列表 | 不利于新贡献者理解多协议及执行器边界 | 增加数据流图、领域锁、权限例外、修改路径与渐进拆分约束 |
| 发布流程缺少截图/品牌更新与证据字段 | 旧流程主要为构建命令 | 增加可追溯素材、解压后链接、工具链、SHA-256 与未执行检查要求 |

## 轻量验证

环境：Windows PowerShell；Node 与 Python 工具可用。文档检查由实际仓库工具执行，不代替应用、原生或硬件测试。

| 检查 | 命令 / 方法 | 结果 |
| --- | --- | --- |
| 文档相对链接 | `npm run check:docs` | 修复完成后通过；首次检查发现仍在生成的 `host-console.png` 缺失，生成后通过 |
| diff 空白 | `git diff --check` | 通过；Git 提示 CRLF 转换，不影响通过结果 |
| GitHub issue YAML | Python + `yaml.safe_load` 读取三个 `.github/ISSUE_TEMPLATE/*.yml`，检查名称、描述、body 与唯一字段 ID | 三个文件通过；未声称 GitHub 页面已部署或表单在线验证 |
| 截图人工查看 | 打开 5 张输出 PNG | 手机首页、触控板、配对、大屏接收器与 Host 均已查看；图片使用示例配对码和保留地址 |
| 实现对照 | 检查 access.go、routes.go、主程序参数、sidecar 数据目录和移动原生入口 | 文档中的启动、权限、数据和视觉边界与本次读取代码一致 |

本子任务未重复运行 Go、竞态、浏览器全量回归或原生编译；整体验证由主任务记录在 `result.md`。历史验证记录保留原日期，不改写为本次通过。

诊断过程中曾临时对单次命令设置 `core.autocrlf=false`，导致已有 CRLF 被当作行尾空白；取消该诊断覆盖并按仓库正常 Git 配置重跑后通过，未修改用户 Git 配置。截图首轮发现触控板说明被固定导航遮挡，主任务修正实际 CSS 布局并增加三种视口回归后重新生成；文档没有以裁切图片隐藏问题。

## 官方资料依据

社区文件位置参考 [GitHub 社区健康文件](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file)；issue 表单结构参考 [GitHub issue forms 语法](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms)。这些资料用于核对文件组织与 YAML 结构，不表示项目获得某种认证或满足所有开源项目质量标准。

仓库默认远端是 Gitee。未假设 GitHub 镜像存在、私密漏洞报告已开启、CI 已在线通过或存在专用安全邮箱。

## 移动图标构建与资源核验追加

同日按主任务追加执行 Android 原生构建。已有 Microsoft JDK 17.0.20.1、Gradle 8.9 缓存、Android SDK Platform 35 目录与 Build Tools 34.0.0；未安装新工具链，未修改用户环境变量或 SDK 配置。

在 `mobile/android` 执行：

```powershell
.\gradlew.bat --offline --no-daemon :app:assembleDebug --console=plain
```

结果：**失败，exit 1，耗时 6.74 秒**。完整输出保存在同目录的 `android-build.log`。首个异常是 SDK `platforms/android-35/package.xml` 被其他进程占用而无法打开，随后 Gradle 报无法找到 `android-35`；PowerShell 直接读取该文件及 `source.properties` 也报同样的占用错误。因此本次未进入应用编译，不能据此判断 Kotlin 或新图标是否能成功构建，亦未生成可验收的新 APK。未终止占用者、覆盖 SDK 文件或重复重试；需在 SDK 文件恢复可读后运行相同命令。

静态资源核验使用 Python、PyYAML 和 Pillow，逐项读取实际配置及 PNG：

| 核验项 | 结果 |
| --- | --- |
| iOS `project.yml` YAML 可解析 | 通过 |
| iOS target 的 sources 包含 Resources，AppIcon 编译属性指向 `AppIcon` | 通过 |
| 两层 `Contents.json` 可解析，AppIcon 引用存在的 `icon-1024.png` | 通过 |
| iOS 图标为 1024 × 1024、RGB，无 alpha 通道 | 通过 |
| Android 五种密度图标为 48 / 72 / 96 / 144 / 192 像素，均为 RGB | 通过 |

iOS 未执行 Xcode / `actool` 编译或签名；Windows 上的配置解析不代替 Apple 工具链验证。Android 的资源尺寸检查同样不代替失败的 Gradle 构建。
